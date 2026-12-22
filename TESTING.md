# Testing

How iec61850ctl is tested, and which test covers which part of the lifecycle of its long-running modes. The commands are in the [Makefile](Makefile). CI (`.github/workflows/ci.yml`, the organisation's `go-ci.yml`) runs the tests on Linux and on Windows.

## Running the tests

| Command | What it runs |
|---|---|
| `make test` | every unit and in-process CLI test, with the race detector |
| `make coverage-pkg-check` | the coverage gate: each package, `cmd` included, at 90 % or more |
| `make fuzz` | every fuzz target for `FUZZTIME` (default 10s) |
| `make e2e-self` | the black-box CLI suite against `server start` (`IEC61850CTL_E2E_STACKS=self`) |
| `make e2e` | the same suite against the interop stacks of iec61850-interop |
| `make check` | format, lint, vet, govulncheck, tests, coverage gate and docsync |

The CLI tests in `cmd` run the command tree in-process (`runCLI` in `cmd/harness_test.go`) against a server started from `e2e/testdata/interop.icd` on a loopback port, a fake connection (`withFakeConn`) or an in-memory GOOSE/SV hub (`withHub`, `withSVHub`). No unit or CLI test needs a network beyond loopback or a raw-socket permission.

## Rules the tests follow

- No sleep as synchronisation. A test waits for a condition: a channel, a probe that receives the first frame of a publisher (`cmd/docs_capture_test.go`), a poll with a growing pause and a deadline (`waitFor` in `pkg/stack/server/max_connections_test.go`, `waitGoroutines` in `cmd/chaos_test.go`), or `testing/synctest` for timers (`TestRetryDoContext`).
- Goroutine leaks are found by stack, not by count: `goroutineStacks` records the goroutines before a test, and `waitGoroutines` fails with the stack of each goroutine the test started that still runs after 5 s.
- A bound on an input has an allocation or work budget test next to it: the test reads `runtime.MemStats.TotalAlloc` around the call and fails when the call allocates more than a small multiple of the bound, for an input at the bound and for one far beyond it (see [Budgets](#budgets)).
- A test that reads a document or fixture of the repository as text normalises `"\r\n"` to `"\n"` first (the Windows checkout converts line endings), and a test of a measured duration accepts zero (the Windows monotonic clock can report it).
- A fix of a behaviour comes with a test that fails without the fix.

## Budgets

| Bound (SECURITY.md) | Test |
|---|---|
| SCL document size, type reference depth, expanded nodes | `pkg/scl`: `TestParseSizeLimit`, `TestTypeDepthLimit`, `TestExpansionBudget`, `TestExpansionBudgetAllocation`; `FuzzParse` runs with a lowered node budget |
| `scl parse` / `scl convert` exit code at a bound | `cmd`: `TestSCLExpansionBoundExit` |
| HTTP request body, `ln_pattern` length, bulk mappings | `internal/transport/http`: `TestFindBodyLimit`, `TestFindPatternLimit`, `TestBulkMappingsLimit` |
| `get file` buffered file size | `cmd`: `TestGetFileMemoryBound` |
| Per-request timeout inside a download and a subscription | `cmd`: `TestChaosSilentPeerEachRequest`; `pkg/stack/client`: `TestNewConnectionBoundsEachMMSRequest`; `cmd`: `TestRequestTimeoutPrecedence` |
| `server start --max-connections` | `pkg/stack/server`: `TestMaxConnections`, `TestStartMaxConnectionsLimit`; `cmd`: `TestServerStartMaxConnections`, `TestServerStartMaxConnectionsRange` |
| Cleanup after a failed select or operate | `pkg/service`: `TestControllerCleanupAfterContextEnd`, `TestControllerCleanupBounded` |

## Lifecycle matrix

The connection lifecycle of MMS, GOOSE and SV is go-mms's and go-iec61850's, and is tested there. The rows below cover the long-running types iec61850ctl owns: `pkg/stack/server.Running` (`server start`), `internal/transport/http.Server` (`http`), `pkg/service.Reporter` (`subscribe report`), Subscribe and Publish of `pkg/gooseops` and `pkg/svops` (`goose`, `sv`), and `pkg/stack/client.timeoutConn` (`--timeout` on every client command).

| Row | Covered by | Not covered |
|---|---|---|
| L1 Close twice | `Running`: `TestStartServesAndCloses`; `http.Server`: `TestClose` | `Reporter` (its stop is once-guarded) |
| L2 Concurrent Close | — | `Running` (`sync.Once`), `http.Server` |
| L3 Close during a request | `timeoutConn`: `TestTimeoutConnBaseCancellation` (Read, DownloadFile and SubscribeReport end with the base context) | — |
| L4 Handshake, L5 write, L7 late response | go-mms and go-iec61850 | — |
| L6 Cancel during a request | `TestTimeoutConnBaseCancellation`; `cmd`: `TestExitInterrupted`; control cleanup after Ctrl-C: `TestControllerCleanupAfterContextEnd` | — |
| L8 Reconnect | n/a: no reconnect; the dial retry and its cancel: `TestRetryDoContext` | — |
| L9 Callback calls back into the type | — | `Reporter`'s per-report hook |
| L10 Slow callback | — | `Reporter`'s per-report hook |
| L11 Queue full, L12 overflow reported | go-iec61850 (report queue of 64) | no CLI test of a full queue |
| L13 Concurrent requests | — | concurrent HTTP requests on one association |
| L14 Startup failure | `Running`: `TestStartErrors`, `TestStartBadValuesJSON`, `TestStartRefusesValueOutOfRange`; `http.Server`: `TestServeListenerError`, `TestStartListenError`, `TestNewServerConnectionRefused`; `cmd`: `TestSCLInvalidExit` | the release of listener and files on a failed start is not asserted |
| L15 Shutdown | `Running`: `TestStartContextCancelStops`, `cmd` `TestServerStartCommand`; `http.Server`: `TestServeGracefulShutdown`; `Reporter`: `TestReporterRun_KeepAliveCancelled`; GOOSE/SV: `TestSubscribeWaitsForReceiver`, `TestGooseSubscribeAndSniff`, `TestSVSubscribeAndSniff`; no goroutine left: `TestChaos`, `TestChaosSubscribeConnectionLoss`, `TestChaosSilentPeerEachRequest` | `Running` under load |
| L16 Peer gone | `timeoutConn`: `TestTimeoutConnBoundsSilentPeer`, `cmd` `TestChaosSilentPeerEachRequest`; `Reporter`: `TestReporterRun_StreamClosedByPeer`, `TestReporterRun_KeepAliveDetectsLoss`, `cmd` `TestChaosSubscribeConnectionLoss` | — |

## Callback isolation matrix

CONC-R01 and CONC-R02 as policy 1.8 strengthened them (otfabric/engineering `standards/concurrency.md`, "Application code execution"; CONC-R01 is SHOULD and CONC-R02 MAY for the `cli` profile). The rows C1 to C12 extend L9 to L12 above.

The binary runs no application code: it loads no plugin, hook or script, never sets `Reporter.OnReport`, and its writers are its own stdout and stderr. Application code reaches iec61850ctl only through the exported `pkg/` packages, when another module imports them. Those sites, at the time of policy 1.9 adoption:

| Site | Goroutine | Lock held | What waits for it |
|---|---|---|---|
| `Reporter.OnReport` hook and `ReporterConfig.Writer`/`ErrWriter` (`pkg/service/reporter.go:160-163`, `:462-464`) | the reader goroutine of `Reporter.Run` (`:254-258`); calls do not overlap | none | `Reporter.Run`, without a bound (`:272`), also after its context ends |
| `Transport` and `Output` writers of `gooseops.Subscribe` and `svops.Subscribe`; their `OnDecodeError` writes `Output.Err` on go-iec61850's receive goroutine (`pkg/gooseops/run.go:211-215`, `pkg/svops/run.go:180-182`) | the receive goroutine that `Subscribe` starts (`pkg/gooseops/run.go:234`, `pkg/svops/run.go:202`), and the caller's | none | `Subscribe`, without a bound (`pkg/gooseops/run.go:240-247`, `pkg/svops/run.go:208-215`); `TestSubscribeWaitsForReceiver` pins the wait |
| `Transport` and `Output` of `gooseops.Sniff`, `svops.Sniff` | the caller's (`pkg/gooseops/run.go:84`, `pkg/svops/run.go:75`) | none | only the caller |
| `Transport` of `gooseops.Publish` | the publisher goroutine it starts (`pkg/gooseops/run.go:369-370`) | none | nothing: `Publish` cancels it and returns without joining it |
| `RunConfig.Logger`, `GOOSE`, `SV` of `pkg/stack/server`; the client `Logger` of `pkg/stack/client` | go-iec61850 and go-mms goroutines | the libraries' | the libraries' `Close` and `Shutdown` |

iec61850ctl holds no lock of its own across any of these: its only locks are the `sync.Once` of `Running.Close` and of the reporter's stop, and the results mutex of `discover` (`cmd/discover.go:82`), which guards the result list and the progress lines written to the command's own stdout.

| Row | Covered by | Not covered |
|---|---|---|
| C1 A callback blocks indefinitely | — | a hook, writer or `Transport` that blocks keeps `Reporter.Run` and `Subscribe` from returning (see the table) |
| C2 A callback re-enters its API | — | a hook that calls `Reporter.Run` again |
| C3 A callback calls another API | n/a: no lock of iec61850ctl is held while application code runs, so there is no lock order to invert | — |
| C4 A callback calls `Close` | n/a: the types that run application code (`Reporter`, `Subscribe`, `Sniff`, `Publish`) have no `Close`; they end with their context. `Running` runs no application code of its own | — |
| C5 Every execution reservation is occupied | n/a: iec61850ctl keeps no execution reservation or budget for application code; each run uses one goroutine | — |
| C6 Timeouts repeat under load | n/a: iec61850ctl puts no timeout on application code and abandons none (see C1), so nothing accumulates | — |
| C7 A late result | n/a: no callback result is applied: `OnReport` returns nothing and writer errors are ignored | — |
| C8 An observer blocks or fails during a state change | — | `OnReport` is observational; that a hook that blocks or panics leaves the report count and the subscription consistent is not tested |
| C9 A store fails | n/a: no persistence callback | — |
| C10 Panic or `runtime.Goexit` during a mutation | — | a panic in `OnReport` ends the process; a `runtime.Goexit` there is not tested |
| C11 Shutdown while a callback is abandoned | — | `Reporter.Run` and `Subscribe` wait for the callback instead of abandoning it within a bound; `Publish` returns without accounting for the publisher goroutine |
| C12 No callback configured | — | no allocation test of the report path with `OnReport` unset |

The open rows are the CONC-R01 gap recorded at the policy 1.9 adoption. Policy 1.11 changes none of them: its new rule OBS-R03 (security-event capacity) applies to libraries, and iec61850ctl has no observation queue of its own. What iec61850ctl passes into go-iec61850 and go-mms (the slog logger, the control handlers and file provider of `server start`, the GOOSE/SV transports and `OnDecodeError`) is covered by those libraries' own reviews.

## Output

- Output that comes from a device, a frame or a file reaches stdout and stderr escaped: `cmd`: `TestPrintableWriter`, `TestDeviceTextEscaped`, `TestGooseSniffTextEscaped`. The bytes of `get file` and the completion scripts pass unchanged: `TestGetFileBytesUnchanged`, `TestCompletionScriptsUnchanged`.
- Golden files under `cmd/testdata/golden` pin the text and JSON of the commands; `go test ./cmd -run <Test> -update` rewrites them.
- The exit-code table of the root help is compared with `docs/exitcodes.md` and `pkg/errs`: `TestRootHelpExitCodes`.
