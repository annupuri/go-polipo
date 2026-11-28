package main

import (
	"runtime/debug"
	"sync"
	"time"
)

const Version = "2.0.1"

// buildVersion is Version followed by the commit the binary was built
// from, as -v, the startup log and the local pages show it: for example
// "2.0.1 (59a5f98, 2026-11-29 02:31 JST)". While unreleased changes are
// deployed, Version stays the same across many builds, so the commit is
// what tells them apart.
var buildVersion = sync.OnceValue(func() string {
	var settings []debug.BuildSetting
	if info, ok := debug.ReadBuildInfo(); ok {
		settings = info.Settings
	}
	return formatBuildVersion(Version, settings, time.Local)
})

// formatBuildVersion adds to version the commit recorded in settings,
// which go build fills from git when it builds in a checkout: the
// revision's first 7 characters, the commit's time in loc with the
// zone's name (as /polipo/status shows when it started), and
// "modified" when the working tree had changes not committed (including
// files git does not ignore and does not track). Without a revision, as
// for a build from a source archive or a test binary, it is version alone.
func formatBuildVersion(version string, settings []debug.BuildSetting, loc *time.Location) string {
	var revision, when string
	modified := false
	for _, s := range settings {
		switch s.Key {
		case "vcs.revision":
			revision = s.Value
		case "vcs.time":
			if t, err := time.Parse(time.RFC3339, s.Value); err == nil {
				when = t.In(loc).Format("2006-01-02 15:04 MST")
			}
		case "vcs.modified":
			modified = s.Value == "true"
		}
	}
	if revision == "" {
		return version
	}
	if len(revision) > 7 {
		revision = revision[:7]
	}
	extra := revision
	if when != "" {
		extra += ", " + when
	}
	if modified {
		extra += ", modified"
	}
	return version + " (" + extra + ")"
}
