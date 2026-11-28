package main

import (
	"net/http"
	"net/url"
	"strings"
)

// /polipo/remove takes one URL out of the cache, from memory and disk: a
// POST whose form field "url" is the URL exactly as the index shows it.
// Polipo had no such page; the closest was the status page's "Discard
// in-memory cache", allowed only when disableConfiguration was false. The
// index's Remove buttons POST here, so removal needs both the index
// (disableIndexing false), where the URL is found, and Polipo's rule for
// changing what go-polipo holds (disableConfiguration false).

// canRemove reports whether /polipo/remove is allowed.
func (cfg *Config) canRemove() bool {
	return !cfg.DisableIndexing && !cfg.DisableConfiguration
}

// serveRemove answers /polipo/remove.
func (ph *ProxyHandler) serveRemove(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		w.Header().Set(headerAllow, http.MethodPost)
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	cfg := ph.config()
	if !cfg.canRemove() {
		ph.stats.denied.Add(1)
		logf(cfg.LogLevel, LogForbidden, "Denied: %s tried to remove a URL from the cache, but disableIndexing or disableConfiguration is true", req.RemoteAddr)
		http.Error(w, "Forbidden: removal needs disableIndexing and disableConfiguration to be false", http.StatusForbidden)
		return
	}
	req.Body = http.MaxBytesReader(w, req.Body, maxConfigFormSize)
	if err := req.ParseForm(); err != nil {
		http.Error(w, "Bad Request: "+err.Error(), http.StatusBadRequest)
		return
	}
	target := req.PostFormValue("url")
	if u, err := url.Parse(target); err != nil || u.Scheme != "http" || u.Host == "" {
		http.Error(w, "Bad Request: url must be an http:// URL", http.StatusBadRequest)
		return
	}
	// A URL that is not cached is not an error: removing it again, from a
	// page loaded before, leaves the cache as the first removal did.
	if ph.cacheManager.Invalidate(target) {
		logf(cfg.LogLevel, LogInfo, "Removed %s from the cache (requested by %s)", target, req.RemoteAddr)
	}
	http.Redirect(w, req, removeReturnPath(req.PostFormValue("return")), http.StatusSeeOther)
}

// removeReturnPath is where a removal sends the browser back to: the index
// page the button was on, given in the form's "return" field, or the top
// page when that is missing or anything other than an index page, so that
// the form cannot redirect elsewhere.
func removeReturnPath(ret string) string {
	path, _, _ := strings.Cut(ret, "?")
	if path == "/polipo/index" || path == "/polipo/recursive-index" {
		return ret
	}
	return "/polipo/"
}
