package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func postRemove(ph *ProxyHandler, form url.Values, header ...string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/polipo/remove", strings.NewReader(form.Encode()))
	req.Host = "127.0.0.1:8123" // see newLocalRequest
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for i := 0; i+1 < len(header); i += 2 {
		req.Header.Set(header[i], header[i+1])
	}
	req.RemoteAddr = "127.0.0.1:12345"
	rr := httptest.NewRecorder()
	ph.ServeHTTP(rr, req)
	return rr
}

// newRemoveTestHandler returns the index test handler with removal allowed
// and a memory cache, so that removal is seen to empty both.
func newRemoveTestHandler(t *testing.T) *ProxyHandler {
	t.Helper()
	cfg := newTestConfig()
	cfg.DiskCacheRoot = t.TempDir()
	cfg.MemoryCacheEntries = 16
	cfg.DisableIndexing = false
	cfg.DisableConfiguration = false
	ph := newTestHandler(cfg)
	for _, u := range []string{"http://example.com/a", "http://example.com/b"} {
		seedCacheEntry(t, ph.cacheManager, u, "body", true)
	}
	return ph
}

func isCached(cm *CacheManager, target string) bool {
	resp, _ := cm.LookupStale(httptest.NewRequest(http.MethodGet, target, nil))
	if resp == nil {
		return false
	}
	_ = resp.Body.Close()
	return true
}

func TestRemoveCachedURL(t *testing.T) {
	ph := newRemoveTestHandler(t)
	cm := ph.cacheManager
	sizeBefore := cm.diskSize.Load()

	ret := "/polipo/index?http://example.com/"
	rr := postRemove(ph, url.Values{"url": {"http://example.com/a"}, "return": {ret}})
	if rr.Code != http.StatusSeeOther || rr.Header().Get("Location") != ret {
		t.Fatalf("remove: %d, Location %q; want 303 to %s", rr.Code, rr.Header().Get("Location"), ret)
	}
	if isCached(cm, "http://example.com/a") {
		t.Error("http://example.com/a still cached")
	}
	if cm.memCache.Contains("http://example.com/a") {
		t.Error("http://example.com/a still in the memory cache")
	}
	if !isCached(cm, "http://example.com/b") {
		t.Error("http://example.com/b was removed too")
	}
	if got := cm.diskSize.Load(); got >= sizeBefore || got <= 0 {
		t.Errorf("disk size %d after removing one of two entries (was %d)", got, sizeBefore)
	}

	// Again, and a URL never cached: nothing to do, not an error.
	for _, u := range []string{"http://example.com/a", "http://example.com/never"} {
		if rr := postRemove(ph, url.Values{"url": {u}}); rr.Code != http.StatusSeeOther || rr.Header().Get("Location") != "/polipo/" {
			t.Errorf("remove %s: %d, Location %q; want 303 to /polipo/", u, rr.Code, rr.Header().Get("Location"))
		}
	}
}

func TestRemoveRefused(t *testing.T) {
	ph := newRemoveTestHandler(t)
	form := url.Values{"url": {"http://example.com/a"}}

	if rr := serveOnce(ph, http.MethodGet, "/polipo/remove?url=http://example.com/a"); rr.Code != http.StatusMethodNotAllowed || rr.Header().Get("Allow") != http.MethodPost {
		t.Errorf("GET: %d, Allow %q; want 405, POST", rr.Code, rr.Header().Get("Allow"))
	}
	if rr := postRemove(ph, form, "Sec-Fetch-Site", "cross-site"); rr.Code != http.StatusForbidden {
		t.Errorf("cross-site POST: %d, want 403", rr.Code)
	}
	for _, bad := range []string{"", "example.com/a", "https://example.com/a", "http:///a", "http://exa mple.com/"} {
		if rr := postRemove(ph, url.Values{"url": {bad}}); rr.Code != http.StatusBadRequest {
			t.Errorf("url %q: %d, want 400", bad, rr.Code)
		}
	}
	for _, off := range []func(*Config){
		func(c *Config) { c.DisableIndexing = true },
		func(c *Config) { c.DisableConfiguration = true },
	} {
		next := *ph.config()
		off(&next)
		ph.cfg.Store(&next)
		if rr := postRemove(ph, form); rr.Code != http.StatusForbidden {
			t.Errorf("indexing off %v, configuration off %v: %d, want 403", next.DisableIndexing, next.DisableConfiguration, rr.Code)
		}
		next.DisableIndexing, next.DisableConfiguration = false, false
		ph.cfg.Store(&next)
	}
	if !isCached(ph.cacheManager, "http://example.com/a") {
		t.Error("a refused removal removed the entry")
	}
}

func TestRemoveReturnPath(t *testing.T) {
	for ret, want := range map[string]string{
		"/polipo/index?http://example.com/":            "/polipo/index?http://example.com/",
		"/polipo/recursive-index?":                     "/polipo/recursive-index?",
		"/polipo/index":                                "/polipo/index",
		"":                                             "/polipo/",
		"/polipo/config":                               "/polipo/",
		"//example.net/polipo/index?":                  "/polipo/",
		"http://example.net/polipo/index?":             "/polipo/",
		"/polipo/index/../../elsewhere":                "/polipo/",
		"/polipo/indexes?http://example.com/":          "/polipo/",
		"/polipo/recursive-index-x?http://example.com": "/polipo/",
	} {
		if got := removeReturnPath(ret); got != want {
			t.Errorf("removeReturnPath(%q) = %q, want %q", ret, got, want)
		}
	}
}

func TestIndexRemoveButtons(t *testing.T) {
	ph := newIndexTestHandler(t) // disableConfiguration is true
	if body := serveOnce(ph, http.MethodGet, "/polipo/index?http://example.com/").Body.String(); strings.Contains(body, "/polipo/remove") {
		t.Errorf("Remove buttons while disableConfiguration is true:\n%s", body)
	}

	next := *ph.config()
	next.DisableConfiguration = false
	ph.cfg.Store(&next)
	body := serveOnce(ph, http.MethodGet, "/polipo/recursive-index?http://example.com/").Body.String()
	for _, want := range []string{
		`<form method="post" action="/polipo/remove"><input type="hidden" name="url" value="http://example.com/a"><input type="hidden" name="return" value="/polipo/recursive-index?http://example.com/">`,
		`value="http://example.com/q?v=&lt;b&gt;&amp;w=1"`, // the URL is escaped
	} {
		if !strings.Contains(body, want) {
			t.Errorf("index page lacks %q:\n%s", want, body)
		}
	}
	if body := serveOnce(ph, http.MethodGet, "/polipo/index?").Body.String(); strings.Contains(body, "/polipo/remove") || !strings.Contains(body, `colspan="6"`) {
		t.Errorf("directory rows: no button, and the row spans the extra column:\n%s", body)
	}
}

func TestInvalidateReportsRemoval(t *testing.T) {
	cfg := newTestConfig()
	cfg.NoDiskCache = true
	cfg.MemoryCacheEntries = 16
	cm := NewCacheManager(cfg)
	seedCacheEntry(t, cm, "http://example.com/a", "body", true)
	if !cm.Invalidate("http://example.com/a") {
		t.Error("first Invalidate (memory only) = false, want true")
	}
	if cm.Invalidate("http://example.com/a") {
		t.Error("second Invalidate = true, want false")
	}

	ph := newRemoveTestHandler(t)
	cm = ph.cacheManager
	cm.memCache.Purge() // on disk only
	if !cm.Invalidate("http://example.com/a") || cm.Invalidate("http://example.com/a") {
		t.Error("Invalidate of an entry on disk only: want true, then false")
	}
}
