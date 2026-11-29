# ARCHITECTURE & FILE MAPPING

(日本語版は ARCHITECTURE.ja.md を参照してください / A Japanese version is available in ARCHITECTURE.ja.md)

This maps each source file of the original C Polipo (1.1.1) to its Go (v2.x)
counterpart, and summarizes how the corresponding functionality moved over.
The Go rewrite leans on goroutines and the standard library to achieve a
large simplification and improved memory safety compared to the C version.

The original C sources were removed in v2.0.0. This document remains as a
record of the migration and the design decisions behind it.

## File mapping

| C source file | Go source file | Role and migration notes |
| :--- | :--- | :--- |
| `auth.c` | `proxy.go` / *(Go standard `encoding/base64`)* | **Authentication**<br>Parsing and generating Basic auth / proxy credentials is handled by the Go standard library (`encoding/base64`, `http.Header`) and `proxy.go`, so a dedicated file is unnecessary. |
| `atom.c`<br>`chunk.c`<br>`object.c` | *(memory management / garbage collection)* | **Memory management**<br>Managing in-memory objects, chunks, and the string atom table with reference counting is left to Go's standard maps, string type, and garbage collector, so these are unnecessary. |
| `client.c`<br>`http.c`<br>`http_parse.c`<br>`server.c`<br>`tunnel.c` | `proxy.go`<br>`parent_tunnel.go`<br>`headers.go`<br>`conditional.go`<br>`flight.go` | **Proxy server core**<br>HTTP forwarding and `CONNECT`-based HTTPS tunnelling are consolidated and redesigned around Go's `http.Handler` and `http.Transport`. Connection reuse, multiplexing, and pipelining (previously the `serverSlots*`/`smallRequestTime`/`replyUnpipeline*`/`maxPipelineTrain`/`maxSideBuffering`/`serverExpireTime` knobs) are `http.Transport`'s responsibility now, with a fixed `MaxIdleConns: 100`; only the timeouts are configurable (`clientTimeout`, `serverTimeout`, `serverIdleTimeout`, as in Polipo, plus go-polipo's own `tunnelIdleTimeout` for CONNECT tunnels, off by default). Poor Man's Multiplexing (splitting one large fetch across several upstream connections) has no equivalent; `net/http` fetches a resource over a single connection. With an HTTP parent proxy, a CONNECT tunnel is opened by sending the parent `CONNECT host:port`, as in `tunnel.c` (`parent_tunnel.go`). The header field names go-polipo uses are constants in `headers.go`, each with the RFC section that defines it, much as `http_parse.c` interned them as atoms in `initHttpParser`. A client's own conditional request is answered from the cache with a `304` as `httpCondition` in `http.c` did (`conditional.go`). Simultaneous requests for a URL share one request to the origin when its response is small and will be fresh (`flight.go`): the others wait for it and then look the URL up in the cache, where Polipo's requests shared one in-memory object (`OBJECT_INPROGRESS`) and read its body as it arrived. |
| `config.c` | `config.go` | **Configuration file parsing**<br>Reads Polipo-format configuration files (`key = value`) and parses them into the `Config` struct. |
| `diskcache.c` | `cache.go`<br>`cache_memory.go`<br>`cache_disk.go`<br>`cache_policy.go` | **Cache management**<br>Reads and writes an on-disk cache fully compatible with Polipo's directory layout and file naming (URL MD5 hash, custom base64-encoded). `CacheManager.Expire` (the `-x` option) walks the cache tree and removes corrupt and long-untouched (`diskCacheUnlinkTime`) entries, pruning empty directories; as in Polipo, an entry that is only stale is kept for revalidation. The write policy is stricter than Polipo's: responses with `Set-Cookie` are skipped by default (`dontCacheCookies`), responses to `Authorization` requests are skipped unless explicitly shareable (RFC 9111 §3.5; `Proxy-Authorization` only authenticates the client to go-polipo, is not forwarded, and does not prevent caching), and the disk cache can be turned off entirely (`noDiskCache`, or an empty `diskCacheRoot`). The code is split by role: `cache.go` holds `CacheManager`, which looks a request up in memory and then on disk and stores a response in both (`Lookup`, `Store`); `cache_memory.go` the in-memory LRU; `cache_disk.go` the on-disk format, reading and writing entries, and `-x`; `cache_policy.go` the RFC 9111 rules (`Cache-Control`, age, freshness, staleness). |
| `dns.c` | *(Go standard `net.Resolver`)* | **DNS resolution**<br>Delegated to the Go standard library's `net.Resolver`, so asynchronous DNS handling and a custom DNS cache are unnecessary. |
| `event.c` | *(goroutines / standard library)* | **Event loop**<br>The C version's single-threaded, non-blocking event loop is replaced by goroutines and the concurrent connection handling `net/http` provides, so it is unnecessary. |
| `dirent_compat.c`<br>`fts_compat.c`<br>`ftsimport.c`<br>`mingw.c` | *(Go standard `os` / `path/filepath`)* | **OS compatibility layer / directory traversal**<br>Windows/POSIX compatibility and directory-traversal code are unnecessary because Go abstracts cross-platform concerns at the language level. |
| `forbidden.c` | `forbidden.go`<br>`destination.go` | **Access restriction filter**<br>Loads the forbidden-URL list and decides access based on domain suffix matching and regular expressions. A blocked request gets a 403, or a redirect to `forbiddenUrl` when one is set (`denyForbidden` in `proxy.go`). `destination.go` has no Polipo counterpart: it refuses connections to addresses on this machine or its link, and optionally to private addresses (`forbidLocalDestinations`, `forbidPrivateDestinations`). The check is a `net.Dialer` `Control` function, so it sees the address actually dialled after DNS resolution. |
| `io.c` | *(Go standard `net` / `bufio`)* | **Socket I/O control**<br>Socket buffering and timeout handling are done automatically by the Go standard library (`net.Conn`, `bufio`, etc.) and goroutines, so a custom I/O layer is unnecessary. |
| `local.c` | `proxy.go`<br>`localdoc.go`<br>`cache_index.go`<br>`cache_remove.go`<br>`config_edit.go` | **Local web interface**<br>The configuration-variable display and dynamic configuration served by `local.c` (`/polipo/`, `/polipo/config`) are reimplemented in a simplified, consolidated form in the `handleLocal` method of `proxy.go`. The status report (`/polipo/status`) is rendered by `stats.go`, which keeps the traffic counters the proxy updates as it handles requests. Unlike Polipo, a request addressed to go-polipo itself must name this machine in its Host (`isLocalHostAllowed`), and a cross-site POST is refused (`http.CrossOriginProtection`). Other requests addressed to go-polipo itself are answered from `localDocumentRoot` by `localdoc.go`, which ports Polipo's `localFilename` and MIME table from `diskcache.c`. The disk cache index pages (`/polipo/index`, `/polipo/recursive-index`, `disableIndexing`) are in `cache_index.go`, after Polipo's `indexDiskObjects`; removing one URL from the cache from those pages (`/polipo/remove`), which Polipo did not have, is in `cache_remove.go`. Changing variables from `/polipo/config` (`disableConfiguration`) is in `config_edit.go`. |
| `log.c` | *(Go standard `log`)* / `logging.go` | **Logging**<br>Simplified by using the Go standard `log` package. `logLevel` is a bitmask of independent message categories, matching Polipo's own (errors, warnings, informational messages, policy denials) rather than an ordered severity threshold; `logging.go`'s `logf` gates each call site on its category bit, hand-rolled since the standard `log` package has no built-in notion of levels to map that onto. `logSyslog`/`logFacility` still have no equivalent; there is no syslog sink. The access log (`accessLogFile`, one JSON line per request) is new and lives in `accesslog.go`: it wraps the `ResponseWriter` to see the status and bytes, and the request handling code records what the cache did on a record carried in the request's context. |
| `main.c` | `main.go` | **Entry point**<br>Parses command-line arguments (`-c`, `-v`, `-x`, etc.) and initializes and starts the HTTP proxy server. Backgrounding itself (`daemonise`, `pidFile`) is not reimplemented; running go-polipo as a background service is left to the OS's own tooling (a service manager on Unix, the Windows installer's Task Scheduler entry on Windows). |
| `md5.c`<br>`md5import.c` | *(Go standard `crypto/md5`)* | **Hash computation**<br>The C-specific MD5 import files are unnecessary since the standard library's `crypto/md5` is used directly. |
| `parse_time.c` | *(Go standard `time` / `net/http`)* | **Date/time parsing**<br>HTTP date-string parsing is replaced by the Go standard library's `time.Parse` and `http.ParseTime`. |
| `socks.c` | `proxy.go` | **SOCKS parent proxy**<br>Connecting through a parent SOCKS proxy, previously in `socks.c`, is implemented and consolidated in `dialContext` in `proxy.go` using `golang.org/x/net/proxy`. |
| `util.c` | `cache_disk.go` (partially consolidated) | **Utilities**<br>The C version's custom base64 encoding logic (e.g. `b64cpy`) is consolidated into the `b64fss`-based handling in `cache_disk.go`. |

---

## Lifecycle and threading model comparison

### C Polipo (single-threaded)

```mermaid
graph TD
    A1[Startup] --> A2[Load configuration]
    A2 --> A3[Create non-blocking sockets]
    A3 --> A4[Main select/poll event loop]
    A4 --> A5[Detect I/O events]
    A5 --> A6[Callback handling / state machine transitions]
    A6 --> A4
```

### Go go-polipo (multi-threaded / goroutines)

```mermaid
graph TD
    B1[Startup] --> B2[Load configuration]
    B2 --> B3[http.ListenAndServe]
    B3 --> B4[Goroutine spawned automatically per request]
    B4 --> B5[ProxyHandler.ServeHTTP]
    B5 --> B6[Cache / filter / forward]
    B6 --> B7[Respond to client]
```

All these goroutines read the configuration through an `atomic.Pointer[Config]`
that `ProxyHandler` and `CacheManager` share (`config()`). `/polipo/config`
can change a few variables at run time; it swaps in a modified copy whole, so
a reader never sees a `Config` being written.

### Goroutines started by go-polipo itself

Besides the per-request goroutines that `net/http` starts, go-polipo starts
these goroutines with its own `go` statements:

| Started in | What it does | Ends when | How a failure is reported |
|---|---|---|---|
| `CacheManager.startDiskWrite` (cache_disk.go) | Writes a response body to its disk-cache file while the body is served | The body has been written, or the write stopped | Sends the `error` on the `diskWrite.done` channel |
| `serve` (main.go) | Waits for `SIGINT`/`SIGTERM`/`SIGHUP` and closes the server | One of those signals arrives | Not needed (logs the shutdown) |
| `CacheManager.StartDiskAccounting` (cache_size.go) | Counts the disk cache's total size at start, then trims it if it is over `diskCacheMaxSize` | The count (and trim) is done | Not needed; a file that cannot be read is left out of the count |
| `CacheManager.maybeTrim` (cache_size.go), at most one at a time | Removes the entries unused the longest until the disk cache is down to 90% of `diskCacheMaxSize` | The cache is down to that size, or there is nothing left it can remove | Logs what it removed; a file it cannot remove is left for the next trim |
| `setupReloadSignals` (signal_unix.go; none on Windows) | On `SIGUSR1`/`SIGUSR2`, reopens the log files and reloads the forbidden/uncachable/forbiddenTunnels lists (`SIGUSR2` also discards the memory cache) | Never; runs for the life of the process | Logs each failure and keeps waiting |
| `tunnel` (proxy.go), two of them | Copies one direction of a CONNECT tunnel each | That direction reaches EOF or an error | Not needed; `tunnel` waits for both with a `sync.WaitGroup` |
| `tunnelWithIdleTimeout` (proxy.go) | Watches a tunnel for `tunnelIdleTimeout` and closes both connections when it expires | The tunnel ends, or the timeout fires | Sets a flag the function returns |

None of them calls `recover`. Expected failures are returned as `error`s; a
panic means a bug, and an unrecovered panic in any goroutine stops the whole
process, with the panic and stack trace written to standard error (not to
`logFile`). That is deliberate: carrying on after a bug could leave the cache
in a bad state, whereas the bundled `systemd/go-polipo.service` restarts the
process (`Restart=on-failure`). A panic in a request handler itself is different:
`net/http` recovers it per connection and logs `http: panic serving ...`
through the standard logger, which goes to `logFile` when one is set. It
closes the client connection too, except after a CONNECT handler has hijacked
it; there the handler's own deferred `Close` calls, which run while the panic
unwinds, close both connections. This covers only the handler's goroutine,
not the two copy goroutines that `tunnel` starts.

## How a response is stored in the cache

`ProxyHandler.cacheResponse` passes each response to `CacheManager.Store`.
When the response may be cached, `Store` replaces its body with a
`cacheBody`, which copies the body to the cache while the client receives
it; the body is never read ahead of the client. Each chunk that
`httputil.ReverseProxy` reads for the client also goes to the disk entry,
the memory entry, or both.

Despite its name, `httputil.ReverseProxy` is only the standard library's
generic forwarder: it takes a request, sends it on and relays the response.
go-polipo is a forward proxy and uses it as such. A client's request to a
proxy already carries the absolute target URL, so its `Rewrite` hook
(`ProxyHandler.rewrite`) leaves the destination unchanged rather than
pointing it at a backend server.

```mermaid
graph LR
    U["Origin server"] --> CB["cacheBody.Read"]
    CB --> C["Client (via httputil.ReverseProxy)"]
    CB -->|"pw.Write: a copy of each chunk"| P["io.Pipe"]
    CB -->|"append"| M["memBuf (memory cache entry)"]
    P -->|"pr.Read"| G["goroutine: clone.Write"]
    G --> T["temporary file .tmp-*"]
    T -->|"EOF: commit, Rename"| F["cache file"]
    T -.->|"aborted or too large: dropDisk, Remove"| X["discarded"]
```

- **Why a pipe.** A disk entry is the response in HTTP form: status line,
  headers (with go-polipo's `X-Polipo-*` metadata) and body. `startDiskWrite`
  produces that with `http.Response.Write`, which pulls the body by reading
  it to EOF. The body, however, is pushed to the cache a chunk at a time as
  the client reads it. `io.Pipe` connects the two: what `cacheBody.Read`
  writes to `pw` comes out of `pr`, which `Response.Write` reads in its own
  goroutine (it does not return until the body ends). So the whole body
  never has to be held in memory.
- **The pipe has no buffer.** `pw.Write` returns only once the goroutine
  has taken the bytes. The disk write therefore keeps pace with the client:
  a very slow disk also slows the client, but memory use does not grow
  with the size of the response.
- **Commit.** When the body reaches EOF, `commit` closes `pw`, waits for
  the goroutine's result on `diskWrite.done`, and renames the temporary
  file to its final name. The finished memory entry is added to the LRU
  cache at the same time.
- **Abort.** If the body fails or is closed before EOF, or grows past
  `maxDiskCacheEntrySize`, `dropDisk` closes `pw` with an error, waits for
  the goroutine, and removes the temporary file. A partial entry therefore
  never appears under a cache file name. (Past `memoryCacheMaxEntrySize`,
  only the memory entry is dropped.) If the disk write itself fails, the
  goroutine closes `pr` with an error, so the next `pw.Write` fails instead
  of blocking.
