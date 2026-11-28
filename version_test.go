package main

import (
	"net/http"
	"runtime/debug"
	"strings"
	"testing"
	"time"
)

func TestFormatBuildVersion(t *testing.T) {
	vcs := func(kv ...string) []debug.BuildSetting {
		var s []debug.BuildSetting
		for i := 0; i+1 < len(kv); i += 2 {
			s = append(s, debug.BuildSetting{Key: kv[i], Value: kv[i+1]})
		}
		return s
	}
	const rev = "59a5f98c0ffee0123456789abcdef0123456789a"
	jst := time.FixedZone("JST", 9*3600)
	for _, tc := range []struct {
		name     string
		settings []debug.BuildSetting
		want     string
	}{
		{"clean", vcs("vcs", "git", "vcs.revision", rev, "vcs.time", "2026-11-28T17:31:33Z", "vcs.modified", "false"), "2.0.1 (59a5f98, 2026-11-29 02:31 JST)"},
		{"modified", vcs("vcs.revision", rev, "vcs.time", "2026-11-28T17:31:33Z", "vcs.modified", "true"), "2.0.1 (59a5f98, 2026-11-29 02:31 JST, modified)"},
		{"other zone in vcs.time", vcs("vcs.revision", rev, "vcs.time", "2026-11-28T12:31:33-05:00"), "2.0.1 (59a5f98, 2026-11-29 02:31 JST)"},
		{"no time", vcs("vcs.revision", rev), "2.0.1 (59a5f98)"},
		{"bad time", vcs("vcs.revision", rev, "vcs.time", "yesterday"), "2.0.1 (59a5f98)"},
		{"short revision", vcs("vcs.revision", "abc"), "2.0.1 (abc)"},
		{"no revision", vcs("vcs.time", "2026-11-29T05:44:38Z", "vcs.modified", "true", "GOOS", "linux"), "2.0.1"},
		{"no build info", nil, "2.0.1"},
	} {
		if got := formatBuildVersion("2.0.1", tc.settings, jst); got != tc.want {
			t.Errorf("%s: %q, want %q", tc.name, got, tc.want)
		}
	}
	if got := formatBuildVersion("2.0.1", vcs("vcs.revision", rev, "vcs.time", "2026-11-28T17:31:33Z"), time.UTC); got != "2.0.1 (59a5f98, 2026-11-28 17:31 UTC)" {
		t.Errorf("in UTC: %q", got)
	}
	// A zone without an abbreviation shows its offset.
	if got := formatBuildVersion("2.0.1", vcs("vcs.revision", rev, "vcs.time", "2026-11-28T17:31:33Z"), time.FixedZone("", 5*3600+1800)); got != "2.0.1 (59a5f98, 2026-11-28 23:01 +0530)" {
		t.Errorf("zone with no name: %q", got)
	}
}

// TestBuildVersionShown: every place that names the version shows
// buildVersion. A test binary carries no vcs settings, so it is Version
// there; formatBuildVersion is tested above.
func TestBuildVersionShown(t *testing.T) {
	if !strings.HasPrefix(buildVersion(), Version) {
		t.Errorf("buildVersion() = %q, want it to start with %q", buildVersion(), Version)
	}
	ph := newTestHandler(newTestConfig())
	for path, want := range map[string]string{
		"/polipo/":       "Welcome to go-polipo version " + buildVersion() + ".",
		"/polipo/config": "<p>go-polipo version " + buildVersion() + "</p>",
		"/polipo/status": buildVersion(),
	} {
		if body := serveOnce(ph, http.MethodGet, path).Body.String(); !strings.Contains(body, want) {
			t.Errorf("%s lacks %q:\n%s", path, want, body)
		}
	}
}
