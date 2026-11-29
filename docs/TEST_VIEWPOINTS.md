# Test viewpoints

A list of what go-polipo's tests should look at, and where each viewpoint is
tested today. It is meant to make test design less dependent on who does it:
the viewpoints come from fixed sources rather than from imagination, so two
people walking the list find the same things.

## How to use it

- **Adding or changing behaviour:** find the viewpoints it touches, check
  that each value class listed is tested, and add the new test's name to
  the row. A new setting, header, status or error message gets a row.
- **Fixing a bug:** add the case that was missed to its row; if no row
  covers it, the list had a gap, so add one.
- **Reviewing:** walk the rows a change touches, especially the
  "Gaps" column.

Each row lists the **value classes** to try (equivalence partitions, with
the boundaries in them), the **tests** that cover them (test function
names; `TestScenario*` are the step-by-step scenarios in
`scenario_test.go` and `scenario_parent_test.go`), and known **gaps**.
"Covered" means a test checks the behaviour, not just that the name appears.

## Where the viewpoints come from

| Source | What to take from it |
|---|---|
| RFC 9110 / 9111 / 9112 | Every MUST and SHOULD go-polipo is subject to as a proxy and a cache |
| `config.sample`, `config.go` | Each setting: default, changed value, invalid value |
| `docs/PARITY_AUDIT.md` | Each row: the v1.1.x behaviour kept, or the difference chosen |
| `CHANGES` | Each fixed bug: the case that was missed |
| Error replies and log messages | Each failure path: something must trigger it |
| ISO/IEC 25010 quality characteristics | Non-functional viewpoints (section 9) |

## 1. Client and access control

| # | Viewpoint | Value classes | Tests | Gaps |
|---|---|---|---|---|
| C1 | Client address vs `allowedClients` | default (loopback), listed IP, CIDR, not listed, invalid entry | TestProxyAllowedClients, TestProxyAllowedClientsCIDR, TestProxyAllowAll | |
| C2 | `authCredentials` | unset, correct, wrong, malformed header, for forwarded / CONNECT / local pages | TestProxyAuthCredentials, TestProxyAuthCredentialsUnsetByDefault, TestScenarioRestrictedProxy | |
| C3 | Open proxy warning | listening beyond loopback with/without auth | TestIsOpenProxy, TestWarnIfOpenProxy | |
| C4 | Client goes away | while waiting for a slot, mid-body | TestSemaphoreWaitEndsWhenClientLeaves, TestStoreDiscardsIncompleteBody | |
| C5 | Slow client | headers slower than `clientTimeout`, idle keep-alive | TestClientTimeout | |
| C6 | Concurrency | below / at `maxConcurrentRequests`, 0 (unlimited), CONNECT excluded | TestSemaphoreWaitEndsWhenClientLeaves, semaphore_test.go | |

## 2. Request

| # | Viewpoint | Value classes | Tests | Gaps |
|---|---|---|---|---|
| R1 | Method | GET, HEAD, POST/PUT/DELETE (unsafe), OPTIONS, TRACE, CONNECT | TestProxyHandleForward, TestUnsafeRequestInvalidatesCache, TestMaxForwards, TestRangeIgnoredForHead | |
| R2 | Request-target form | absolute, absolute with no path (`OPTIONS` goes on as `*`, not through a parent), origin (local pages), authority (CONNECT), asterisk (`OPTIONS *`) | TestProxyLocalInterface, TestProxyOtherLocalFormIsNotFound, TestProxyConnectTunnel, TestOptionsWithEmptyPath, TestOptionsWithEmptyPathThroughParent, TestOptionsAsteriskToProxy | |
| R3 | Destination port | in / out of `allowedPorts`; in / out of `tunnelAllowedPorts`; invalid | TestProxyForwardPortNotAllowed, TestProxyHandleConnectInvalidPort, TestDefaultAllowedPorts, TestDefaultTunnelAllowedPorts, TestScenarioRestrictedProxy | |
| R4 | Destination address | public, loopback, link-local, private; name resolving to a mix | TestAddressClasses, TestCheckDestination, TestForbidLocalDestinationsForward, TestForbidLocalDestinationsConnect | |
| R5 | Forbidden lists | domain, subdomain, regex, directory of files, reload; host with a trailing dot (domain, regex, with a port, CONNECT); blocked request with / without `forbiddenUrl` (GET, HEAD, POST, CONNECT stays 403), each accepted / refused `forbiddenUrl` and `forbiddenRedirectCode` value, `forbiddenUrl` itself on the list (by domain, regex, requested directly; warning at start and on reload) | TestForbiddenMatch, TestForbiddenMatchTunnel, TestForbiddenLoadDirectory, TestProxyForbiddenFiltering, TestProxyForbiddenTunnelsFile, TestProxyReload, TestForbiddenMatchTrailingDot, TestForbiddenRedirectSettings, TestForbiddenRedirect, TestForbiddenURLBlockedWarning | |
| R6 | Request Cache-Control | none, no-cache, no-store, max-age (0 / n / invalid), max-stale (absent / empty / n / invalid), min-fresh, only-if-cached; several lines | TestRequestCacheControlBoundsFreshness, TestLookupReadsEveryRequestCacheControlLine, TestStoreSkipsRequestNoStore, TestOnlyIfCached, TestReloadRevalidatesFreshEntry | |
| R7 | Pragma | `no-cache` with / without Cache-Control | TestPragmaNoCache | |
| R8 | Client's conditional headers | If-None-Match (match, no match, weak, list, `*`, comma inside an entity-tag, malformed), If-Modified-Since (after / equal / before Last-Modified, no Last-Modified so Date, invalid), both (If-None-Match decides), GET / HEAD / POST, with Range; entry fresh (304 from the cache), stale under relaxTransparency / proxyOffline / origin failure, stale with a validator (revalidated with the entry's own, then 304 or the stored 200; entry refreshed), stale and changed (new 200), no entry / no validator / Vary'd / request no-cache (passed on); 304 header fields; If-Match and If-Unmodified-Since not evaluated | TestETagListMatches, TestClientValidatorsNotModified, TestConditionalRequestAnsweredFromCache, TestConditionalStaleFallback, TestConditionalOffline, TestClientConditionalOnStaleEntry, TestClientConditionalRevalidatesStoredEntry, TestClientConditionalPassedOn, TestClientConditionalStaleEntryChanged, TestClient304PassesThroughWithoutCachedEntry | |
| R9 | Range | single, open-ended, suffix, multiple, unsatisfiable, invalid; If-Range match / mismatch; the cached body is still closed afterwards; a disk entry read by range (Content-Length) or whole (chunked, size mismatch) | TestParseByteRange, TestWriteRangeKeepsOriginalCloser, TestRangeServedFromDisk, TestRangeServedFromCache, TestRangeUnsatisfiableFromCache, TestRangeIgnoredWhenNotApplicable, TestRangeIfRangeMatchServesPartial, TestRangeIfRangeMismatchServesWhole | |
| R10 | Hop-by-hop and forwarding headers | Connection naming end-to-end headers, X-Forwarded-*, Forwarded, `censoredHeaders`, Referer (`censorReferer`) | TestForwardedRequestHeaders, TestConditionalHeadersSurviveConnection, TestCensoredHeadersStrippedFromRequest, TestCensorReferer* | |
| R11 | Via, Max-Forwards | Via loop, `disableVia`, Max-Forwards 0 / n / invalid | TestVia, TestViaLoopDetected, TestMaxForwards | |
| R12 | Authenticated request | Authorization present | TestStoreSkipsAuthenticated | |
| R13 | Expect | 100-continue on a request with a body, on a request go-polipo refuses, an unknown expectation (417); the client accepts more than one 1xx before the final status (RFC 9110 section 15.2), since net/http may send two 100 Continue | TestScenarioExpectContinue | |

## 3. Origin response

| # | Viewpoint | Value classes | Tests | Gaps |
|---|---|---|---|---|
| O1 | Status | 200, 206, 304, 3xx, 4xx, 5xx, 407 (with / without a parent) | TestCacheInvalidAndNonGetCases, TestConditionalRevalidation304ServesCachedBodyAndRefreshes, TestParentProxyRefusesCredentials | |
| O2 | Response Cache-Control | max-age, s-maxage, no-store, no-cache, private, must-revalidate, proxy-revalidate; several lines | TestFreshnessLifetime, TestStoreReadsEveryCacheControlLine, TestStoreCachesNoCacheButAlwaysStale, TestStaleForbiddenEntryNotServedStale | |
| O3 | Freshness without Cache-Control | Expires, Last-Modified heuristic, none; missing Date | TestHeuristicFreshnessLifetime, TestFreshnessLifetime, TestMissingDateIsAppended | |
| O4 | Validators | strong / weak ETag, Last-Modified, none | TestConditionalRevalidationSendsIfModifiedSince, TestNoConditionalHeadersWithoutValidators | |
| O5 | Vary | none, Vary with ETag, Vary without ETag, `dontTrustVaryETag` | TestStoreCachesVaryButAlwaysStale, TestAddConditionalHeadersVary*, TestAddConditionalHeadersDontTrustVaryETagTrue | |
| O6 | Set-Cookie | present, `dontCacheCookies` | TestStoreSkipsSetCookie | |
| O7 | Body length | Content-Length, chunked, close-delimited; over `maxDiskCacheEntrySize` / `memoryCacheMaxEntrySize`; grows past the limit | TestStoreSkipsOversizedEntries, TestStoreDropsBodyThatGrowsPastLimit, TestMemoryCacheMaxEntrySize | |
| O8 | Content-Encoding | gzip from origin, no transparent compression | TestNoTransparentCompression | |

## 4. Origin and network state

| # | Viewpoint | Value classes | Tests | Gaps |
|---|---|---|---|---|
| N1 | Origin reachable | up, refused, unknown host, timeout (`serverTimeout`), stalls mid-body, closes mid-body | TestProxyForwardRoundTripError, TestUpstreamErrorReply, TestServerTimeoutAwaitingHeaders, TestServerTimeoutMidBody, TestStoreDiscardsIncompleteBody | |
| N2 | Reused connection | reuse within `serverIdleTimeout`, closed after it | TestServerTimeoutOnReusedConnection, TestServerIdleTimeout | |
| N3 | Error reply body | reveals nothing of the network | TestUpstreamErrorBodyRevealsNothing | |

## 5. Cache state

| # | Viewpoint | Value classes | Tests | Gaps |
|---|---|---|---|---|
| S1 | Entry | miss, fresh memory hit, fresh disk hit, stale, stale but forbidden to serve stale, Vary / no-cache entry | TestCacheStoreAndLookup, TestDiskHitPromotedToMemory, TestMemoryCacheRespectsFreshnessAndVary, TestVaryEntryNeverServedWithoutRevalidation, TestScenarioCacheLifecycle | |
| S2 | Revalidation | 304 merges headers, 200 replaces, 304 without entry | TestConditionalRevalidation200ReplacesCache, TestRevalidation304UpdatesStoredHeaders, TestRevalidation304WithoutCachedEntryIsAnError | |
| S3 | Tiers | disk off, memory off, both off, eviction | TestDiskCacheDisabled, TestMemoryCacheDisabled, TestMemoryCacheEntriesEviction, TestMemoryCacheIndependentOfNoDiskCache | |
| S4 | Files on disk | corrupt, temporary (being written / abandoned), unused past `diskCacheUnlinkTime`, stored long ago but used recently (disk hit, memory hit; not rewritten within the hour), large and unused (`diskCacheTruncate*`), stale by HTTP freshness but used recently: kept (with ETag, with Last-Modified, without a validator) | TestExpire, TestExpireTemporaryFiles, TestExpireRemovesLargeStaleEntries, TestCacheHitRefreshesAccess, TestExpireKeepsStaleEntries | |
| S5 | Disk errors | cache directory unwritable, entry unreadable, disk full | TestScenarioDiskErrors | disk full (no portable way to cause it in a test) |
| S6 | Invalidation | unsafe method invalidates the URL | TestUnsafeRequestInvalidatesCache | |
| S7 | Simultaneous requests for a URL (collapsed forwarding) | which requests may share (GET; not HEAD, POST, Authorization, Range, no-cache, no-store, Pragma); small fresh response (followers wait, answered from the cache, conditional follower too, one origin request); followers let go at the headers (private, no-store, Set-Cookie, Vary, no-cache, no lifetime, unknown length, over memoryCacheMaxEntrySize, not 200); follower leaves; leader fails; revalidation shared; Range request not waiting; leader's client leaving (fetch cancelled, followers fetch themselves) | TestCanCollapse, TestCollapsedForwarding* | |
| S8 | Disk cache size (`diskCacheMaxSize`) | setting (default -1, bytes, invalid), effective per-entry limit; size counted at start and kept through store, replace, invalidate, expire; trim removes least recently used down to 90%, leaves an entry used meanwhile; store over the limit starts a trim; entry larger than the limit not stored (declared and chunked); `-x` trims (`RemovedForLimit`); status page (counting, size and limit, off) | TestEffectiveMaxDiskEntrySize, TestDiskCacheMaxSizeSetting, TestDiskSizeAccounting, TestTrimDisk*, TestStoreTriggersTrim, TestStoreRefusesEntryOverLimit, TestExpireTrimsToLimit, TestStatusPageDiskSize, TestFormatSize | Windows: a file being read cannot be removed and is left for the next trim (not tested) |

## 6. Decision tables

Combinations worth checking as a whole; each cell is a test case.

**Origin unreachable, by `relaxTransparency` and entry**

| Entry | false | maybe | true |
|---|---|---|---|
| fresh | served (no contact) | served | served |
| stale, servable | 502 | stale + Warning 111 | stale + Warning 110, no contact |
| stale, must-revalidate | 502 | 502 | 502 |
| none | 502 | 502 | 502 |

Tests: TestRelaxTransparency*, TestStaleForbiddenEntryNotServedStale, TestScenarioCacheLifecycle.

**`proxyOffline`, by entry**: fresh → served; stale servable → Warning 112;
stale must-revalidate → 504; none → 502. Tests: TestProxyOffline*,
TestScenarioOffline.

**Storing, by method × status × request/response directives × auth × cookie ×
size**: TestCacheInvalidAndNonGetCases, TestStoreSkips*.

## 7. Upstream path

| # | Viewpoint | Value classes | Tests | Gaps |
|---|---|---|---|---|
| U1 | Direct | HTTP, CONNECT | TestProxyHandleForward, TestProxyConnectTunnel, TestScenarioHTTPS | |
| U2 | HTTP parent | forwarded, CONNECT, credentials correct / wrong / in the URL, parent refuses, `https://` parent (trusted / untrusted certificate), scheme in upper case | TestNormalizeProxyURL, TestParentProxyAuthCredentials, TestParentProxyRefusesCredentials, TestConnectThroughParentProxy*, TestScenarioHTTPParentProxy, TestScenarioHTTPSParentProxy | |
| U3 | SOCKS5 parent | forwarded, CONNECT, credentials correct / wrong | TestDialContextSocks, TestSocksAuthCredentials, TestScenarioSocksParentProxy | |
| U4 | HTTP parent through SOCKS | both set: forwarded and CONNECT reach the parent through the SOCKS server | TestScenarioHTTPParentThroughSocks | |
| U5 | Tunnel lifetime | busy, idle past `tunnelIdleTimeout`, half-close with and without `tunnelIdleTimeout` | TestTunnelIdleTimeout*, TestTunnelOutlivesTimeouts, TestConnectForwardsBytesSentWithTheRequest, TestTunnelHalfClose | |

## 8. Operation

| # | Viewpoint | Value classes | Tests | Gaps |
|---|---|---|---|---|
| P1 | Startup | no config file, valid, invalid line, unknown variable, command-line `var=val` | TestRunBadConfigFile, TestRunBadCommandLineVar, TestLoadConfig, TestParseLine* | |
| P2 | Value syntax | each type: bool, int (hex / octal), duration (incl. overflow), size (commas, SI and IEC units, -1, bare k/m/g, fraction, bad grouping, overflow; shown with commas and read back; on the config page), count (commas, sign, bad grouping; shown with commas, ports, codes and bit masks not), everything `-v` shows reads back, tristate, port set, list, quoted | TestSetAllKeys, TestParseLevelFormats, TestParseDuration, TestParseSize, TestGroupDigits, TestParseCount, TestConfigChangeSize, TestParsePortSet, TestRelaxTransparencyTristate | |
| P3 | Commands | `-h`, `-v` (sorted by name, times as `32d`, as Polipo; the version with the build's commit: clean, modified, local time with the zone name or offset, missing or bad time, no revision, no build info), `-x` | TestRunHelp, TestRunVersion, TestFormatBuildVersion, TestEntriesSortedByName, TestFormatDuration, TestRunExpire, TestRunExpireMissingRoot | |
| P4 | Local pages | top, config, status, flush, reload; the version with the build's commit on top, config and status; method; foreign Host; cross-site POST; `disableLocalInterface` | TestProxyLocalInterface, TestStatusPage, TestProxyFlushEndpoint, TestProxyReloadEndpoint, TestLocalInterfaceRefuses*, TestScenarioLocalPages, TestBuildVersionShown | |
| P9 | Files under `localDocumentRoot` | unset (404), file by extension (`.pac`, `.html`, `.js`, unknown, upper case), directory with / without `index.html`, directory without its slash (301, not to another site), missing file, `..` and symbolic links out of the root vs a link inside it, GET / HEAD / other methods (405), `/polipo/` with and without `disableLocalInterface`, `authCredentials` (`.pac` GET and HEAD without, other files and methods with), foreign Host, client not allowed, If-Modified-Since, Range | TestLocalDocumentRootSetting, TestLocalDocumentServed, TestLocalDocumentStaysInRoot, TestLocalDocumentAccess, TestLocalDocumentConditional | |
| P10 | Disk cache index (`/polipo/index`, `/polipo/recursive-index`) | `disableIndexing` true (403, no link on the top page) / false; empty, short, host, path and partial prefixes; plain (deeper entries as directories) vs recursive; sorted by URL; more rows than the limit; size, dates, last use, fresh / stale; URL escaped in the page; links to the URL and to the directory's indexes; disk cache off; empty cache; `disableLocalInterface` | TestDisableIndexingSetting, TestIndexDiskEntries, TestIndexPage, TestIndexDisabledOrNoCache | |
| P11 | Changing variables from `/polipo/config` | `disableConfiguration` true (no form, POST 403) / false; form only for `runtimeSettableKeys`, choices for booleans and tristates; a valid change (every settable kind; the cache manager sees it; the old copy unchanged; the page shows it); a variable not settable, a file path, an unknown name, an invalid value of each kind (nothing changes); cross-site POST; takes effect on the next request; changes while requests are served (race detector) | TestDisableConfigurationSetting, TestConfigPageForm, TestConfigChange, TestConfigChangeRefused, TestConfigChangeTakesEffect, TestConfigChangeConcurrent | |
| P12 | Removing one URL from the cache (`/polipo/remove`) | removed from memory and disk, the disk size goes down, other entries kept; back to the index page it came from; `return` other than an index page (another path, `//host`, absolute URL, `..`) goes to `/polipo/`; removing again or a URL never cached (303, nothing done); `Invalidate` reports whether anything was removed (memory only, disk only); GET (405); cross-site POST (403); `disableIndexing` or `disableConfiguration` true (403, entry kept, no buttons); empty, relative, `https://`, host-less or unparsable URL (400); Remove button only on entry rows, URL escaped in it | TestRemoveCachedURL, TestRemoveRefused, TestRemoveReturnPath, TestIndexRemoveButtons, TestInvalidateReportsRemoval | |
| P5 | Signals | SIGUSR1/SIGUSR2, SIGTERM, SIGINT and SIGHUP (stop serving, exit 0) | TestSetupReloadSignals, TestRunStopsOnSignal | |
| P6 | Logging | levels, `logFile`, permissions, reopen | TestLogfGatesByCategory, TestLogFileWriterReopen*, TestLogFilePermissions, TestRunLogFileWritten | |
| P7 | Passwords shown | `-v`, `/polipo/config`, log | TestPasswordEntriesAreRedacted, TestParentProxyPasswordHidden, TestInvalidParentProxyWarningHidesPassword | |
| P8 | Access log (`accessLogFile`) | off by default; each `cache` value (`hit`, `stale` under `relaxTransparency` / `proxyOffline` / origin failure, `revalidated`, `miss` including the origin's 304 to the client's own validators and the 502/504 with nothing cached), no `cache` for refused requests and local pages; fields and start time; password in URL; CONNECT (tunnel bytes with early data, refused before / after the hijack); body cut short; streaming kept; write failure; file creation, permissions and reopen | TestAccessLog*, TestRunAccessLogFileError, TestRunAccessLogFileCreated, TestReopenAll, TestSetAllKeys | |

## 9. Non-functional (ISO/IEC 25010)

| Characteristic | Viewpoints for go-polipo | Tests |
|---|---|---|
| Security | open proxy, SSRF / DNS rebinding (R4), XST (TRACE), cross-site POST to local pages, error bodies, passwords (P7) | see the rows named |
| Reliability | origin failures (N1), offline (section 6), panics in goroutines | |
| Performance efficiency | streaming without buffering whole bodies, concurrency limit (C6) | TestStoreStreamsBodyWhileCaching |
| Compatibility | Polipo's on-disk cache format, config syntax | TestCachePathGeneration, TestLoadConfig |
| Portability | Linux, Windows (no SIGUSR, `polipo.exe`) | CI runs the tests on Linux (with `-race`) and on Windows; Unix-only tests are skipped there |

## Known gaps

Collected from the tables above, for whoever picks up test work next:
S5 a full disk.
