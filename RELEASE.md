# iec61850ctl Releases

## v0.20.2

**Date:** 2026-12-26
**Previous release:** v0.20.1

Built on go-iec61850 v1.39.1 (was v1.38.1) and go-mms v1.28.2 (was v1.28.1). A patch release: no command, flag or output format changes.

### Changed

- go-mms v1.28.2 fixes when `Close` of a client returns while a callback blocks. go-iec61850 v1.39 adds the second form of the APDU length of R-GOOSE and R-SV, which iec61850ctl does not use.
- `version` lists `go-iec61850 1.39.1` and `go-mms 1.28.2`.


---

## v0.20.1

**Date:** 2026-12-24
**Previous release:** v0.20.0

Built on go-iec61850 v1.38.1 (was v1.38.0). A patch release: no command, flag or output format changes.

### Fixed

- `server start` with an SCL file that has several wrong initial values of setting groups logs the same group as ignored every time.

### Changed

- `version` lists `go-iec61850 1.38.1`.

---

## v0.20.0

**Date:** 2026-12-22
**Previous release:** v0.19.0

Built on go-iec61850 v1.38.0 (was v1.37.0) and go-mms v1.28.1 (was v1.27.0). A minor release: `server start` closes a host's connection beyond its share instead of refusing the association (see Breaking). No command, flag or output format is added or changed.

### Breaking

- **`server start`: one host holds fewer connections than `--max-connections`.** Before: only its associations were bounded; with the default of 5 the fifth client of one host was refused with AARE rejected-transient, and connections that never associate could take every place. Now: with `--max-connections` above 1 a host holds at most one connection fewer, and at most 24; a further one is closed at once, before the association. Who notices: scripts that expect the AARE refusal, or that open more connections than that from one host. Migration: set `--max-connections` to one more than the clients of one host (up to 8 associate).

### Fixed

- A command whose connect timed out or was interrupted while it waited for the server's association response could exit with `4` (connection failed). It now always exits with `5` (timeout) or `130` (interrupted), as docs/exitcodes.md says (go-mms v1.28.1; since v0.19.0).

### Changed

- `version` lists `go-iec61850 1.38.0` and `go-mms 1.28.1`.

### Documentation

- docs/SERVER.md, SECURITY.md: the share of one host in `--max-connections`.

### Tests

- `TestMaxConnections` and `TestServerStartMaxConnections`: the connection of one host beyond its share is closed before its association and counted; another host takes the last place.

---

## v0.19.0

**Date:** 2026-12-22
**Previous release:** v0.18.1

Built on go-iec61850 v1.37.0 (was v1.36.0) and go-mms v1.27.0 (was v1.26.0). A minor release: `goose subscribe` reports the restart of a publisher differently (see Breaking). No command, flag or output format is added or changed.

### Breaking

- **`goose subscribe`: a stream of which only out-of-order frames arrive times out.** Before: such a frame, for example of a publisher that restarted with a T that is not after its last one, kept the stream's status `ok`, and every further frame was `out-of-order`. Now: the stream reports `timeout` once the timeAllowedToLive of the last accepted frame has passed, and its next frame is a `restart`. Who notices: scripts that read `timeout`, `restart` or `out-of-order` events or counts of such a publisher. Migration: none; a `timeout` followed by a `restart` is that publisher's restart.

### Changed

- `server start`: a control that is still being checked when the server stops does not operate any more, and a Cancel answered positively always ends the operate (go-iec61850 v1.37.0).
- `goose publish` and `sv publish` wait at the end for the frames already queued, at most 5 s when the network interface blocks (go-iec61850 v1.37.0).
- `version` lists `go-iec61850 1.37.0` and `go-mms 1.27.0`.
- The repository moves to otfabric/engineering policy 1.11.

### Documentation

- docs/GOOSE.md: the `timeout` and `restart` events. TESTING.md: policy 1.11.

---

## v0.18.1

**Date:** 2026-12-09
**Previous release:** v0.18.0

Built on go-iec61850 v1.36.0 (was v1.35.0) and go-mms v1.26.0 (was v1.25.0). No command, flag or output format changes.

### Changed

- go-mms v1.26.0 bounds the server's wait for a transport's `Close` and makes `Server.Shutdown` return by its bound. `server start` stops by cancelling its context and serves go-mms `iso` connections, whose `Close` returns at once, so what it does when stopped is unchanged.
- `version` lists `go-iec61850 1.36.0` and `go-mms 1.26.0`.

---

## v0.18.0

**Date:** 2026-12-06
**Previous release:** v0.17.0

Built on go-iec61850 v1.35.0 (was v1.34.1); go-mms stays at v1.25.0. A minor release: `server start` refuses a `--max-connections` above 65535 (see Breaking). No command, flag or output format is added.

### Breaking

- **`server start --max-connections` is at most 65535.** Before: any value was taken. Now: a value above 65535 is refused at start with exit `2`, and the message names the flag and its range (go-iec61850 v1.35.0 refuses an association bound above 65535). Who notices: scripts that pass a larger value. Migration: a value from 1 to 65535; `0` or less still means 5.

### Changed

- go-iec61850 v1.35.0 checks the MMS server options when the server is created, with `--max-connections` as the association bound. `server start` sets no other MMS server option, so it associates clients as in v0.17.0 (docs/SERVER.md, Limits).
- go-iec61850 v1.35.0 bounds an `Authorizer` decision by `MMS.AuthorizeTimeout` (5 s by default). iec61850ctl sets no `Authorizer`, so no command changes.

### Documentation

- docs/SERVER.md, SECURITY.md (bounds) and docs/commands.md: `--max-connections` is at most 65535. TESTING.md: the new tests. docs/api regenerated (`RunConfig.MaxConnections`).

### Testing

- `TestStartErrors` and `TestServerStartMaxConnectionsRange`: a `RunConfig.MaxConnections` or `--max-connections` of 65536 is refused with exit `2`, the flag's message naming its range; `TestStartMaxConnectionsLimit`: 65535 starts.
- The test suite passes against go-iec61850 v1.35.0 and go-mms v1.25.0.

---

## v0.17.0

**Date:** 2026-12-06
**Previous release:** v0.16.0

Built on go-mms v1.25.0 (was v1.24.0), which fixes [GHSA-h5f3-phw8-869q](https://github.com/otfabric/go-mms/security/advisories/GHSA-h5f3-phw8-869q); go-iec61850 stays at v1.34.1. A minor release: `server start` serves one host one association fewer than `--max-connections` (see Breaking). No command, flag or output format is added or changed.

### Security

- GHSA-h5f3-phw8-869q (go-mms v1.25.0): an MMS server did not count connections without a remote address against the per-source share, so one such peer could take every association. `server start` accepts over TCP, where every peer has an address, so it was not exposed; it now runs on the fixed go-mms.

### Breaking

- **`server start`: one host holds fewer associations than `--max-connections`.** Before: one client address could hold every one of the `--max-connections` associations (default 5) up to 8. Now: with `--max-connections` above 1 it holds at most one fewer (go-mms v1.25.0: the per-source share stays below the association bound), so with the default the fifth client from one host is refused with AARE rejected-transient while a client from another address is still served. Who notices: tests and tools that connect `--max-connections` clients from one host at once. Migration: set `--max-connections` to one more than the clients one host connects at once.

### Changed

- go-mms v1.25.0: an MMS `Authorizer` decision waits at most 5 s, a server write whose transport ignores cancellation is abandoned at its bound, and a client whose association ends on its own does not wait for its transport's close. iec61850ctl sets no `Authorizer` and uses go-mms's TCP transport, so no command changes otherwise.

### Documentation

- docs/SERVER.md: `--max-connections` and Limits, the per-source share below the connection bound.

### Testing

- `TestMaxConnections` and `TestServerStartMaxConnections` hold the last connection places with connections that do not associate (`iso.DialTCP`): one host associates `--max-connections` − 1 clients, its next association is refused while it holds no connection place, and a connection beyond `--max-connections` is closed before its association and counted.
- The test suite passes against go-iec61850 v1.34.1 and go-mms v1.25.0.

---

## v0.16.0

**Date:** 2026-12-05
**Previous release:** v0.15.0

Built on go-iec61850 v1.34.1 (was v1.33.0) and go-mms v1.24.0 (was v1.23.0). A minor release: `http` ends its device association when the device leaves a request unanswered (see Breaking). No command, flag or output format is added or changed.

### Security

- GHSA-m4g8-52pf-mmqp (go-iec61850 v1.34.1): a GOOSE subscriber delivered an earlier state as a new state after a later one, from late or held-back frames. `goose subscribe` now reports such a frame as `out-of-order` instead of a new `state` or a `restart`.

### Breaking

- **`http`: a device request left unanswered ends the association.** A device request that times out (`--timeout`, 10 s by default) still holds its place on the association until the device answers it. If the device has not answered it 30 s later, the association now ends (go-mms v1.24.0, through go-iec61850 v1.34.0), and every later API request fails with `504 timeout`, its message naming the request left unanswered. `http` keeps one association and does not reconnect: restart it. Before, the association stayed up with the request outstanding, and later requests could wait behind it. The other client commands make one association per run, which ends with the command; one that runs longer than 30 s after a timed-out request can see its later requests fail the same way.

### Changed

- `goose subscribe`: a frame whose stNum went back is a `restart` only when its T is after that of the last state; with an older or equal T it is `out-of-order` and not printed as a new state (go-iec61850 v1.34.1; docs/GOOSE.md).
- `goose publish` and `serve` with GOOSE: the T of each new state is after that of the state before, also when two state changes sample the time at once (go-iec61850 v1.34.1).
- go-iec61850 v1.34.0 refuses a negative MMS association, write or handshake timeout, and a negative abandoned-request timeout, before it serves or dials. iec61850ctl sets none of them, so no command is affected.

### Documentation

- docs/HTTP.md: the association ending after an unanswered request. docs/GOOSE.md: when a lower stNum is a `restart`.

### Testing

- The test suite passes against go-iec61850 v1.34.1 and go-mms v1.24.0.

---

## v0.15.0

**Date:** 2026-12-05
**Previous release:** v0.14.7

Built on go-iec61850 v1.33.0 (was v1.31.0) and go-mms v1.23.0 (was v1.18.0). `goose publish` reports the frames the interface rejected instead of failing on them.

### Security

The library releases between them fix these advisories in code that `iec61850ctl serve` runs:

- GHSA-f328-r55q-834q (go-iec61850 v1.32.0): GOOSE publication still held changes of a GoCB's data set while it called application code (`serve` with GOOSE enabled).
- GHSA-933x-v2w2-8wqf (go-mms v1.20.0): application logging and security events held handshake places and association slots that other peers need.
- GHSA-xw5f-m965-5xg8 (go-mms v1.22.0): by default one unauthenticated source could hold every association slot and keep other clients out. `serve` keeps go-mms's default of 8 associations per source (see Changed).

### Changed

- **`goose publish`: send errors are counted, not fatal.** go-iec61850 v1.32.0 queues the publisher's frames for a send goroutine of the publisher, so `Publish` no longer returns the interface's send error. The summary now shows `send-errors` (frames the interface rejected) and `send-dropped` (frames dropped because the publisher's send queue was full), in text and in JSON (`send_errors`, `send_dropped`), and a rejected frame no longer ends the run with an error. Before, a send error of the initial state or of a state change ended the run with exit code 1.
- `serve` (`server start`): go-mms v1.22.0 lets one client address (an IPv6 client: its /64) hold at most 8 associations at once; the next association from that address is refused with AARE rejected-transient. It matters only with `--max-connections` above 8 and more than 8 clients from one host; the server keeps go-mms's default (docs/SERVER.md, Limits).
- `serve`: the server's log lines are written by a log goroutine of the server (go-iec61850 v1.32.0); the server's `Close` waits for them (at most 5 seconds), so nothing is lost when the command ends. Its `SecurityEvents`, `OnConnect` and `OnDisconnect` are not set by the command.
- Client commands: a control (`control operate`, `select`, `cancel`) takes the LastApplError of a refused control and the CommandTermination from go-mms report watches (go-iec61850 v1.33.0); the results printed are unchanged.

### Testing

- `TestPublishErrors` (pkg/gooseops): with a closed transport, the run ends without an error and counts the rejected frames in `send_errors`; the text summary shows them.
- The test suite passes against go-iec61850 v1.33.0 and go-mms v1.23.0.

---

## v0.14.7

**Date:** 2026-12-04
**Previous release:** v0.14.6

Built on go-iec61850 v1.31.0 (was v1.25.2) and go-mms v1.18.0 (was v1.16.0). No command, flag or output format is added or changed.

### Security

The go-iec61850 releases between v1.25.2 and v1.31.0 fix these advisories in code that `iec61850ctl` runs (go-iec61850 RELEASE.md):

- GHSA-mxrf-8692-6crq (v1.26.0): `SettingGroupHandler` callbacks ran under the setting group control block's lock (`serve`).
- GHSA-vcjr-h4f7-2x9g (v1.29.0): the report engine ran an application report buffer and its logger under its locks (`serve`).
- GHSA-9j44-64v2-cc4g, GHSA-654q-h47r-q3mx (v1.29.1): the GOOSE publisher and engine, and the setting group engine, called the transport, `Metrics` and the logger under their locks (`serve`, `goose publish`).

### Changed

Behaviour that comes from the libraries (go-iec61850 RELEASE.md v1.26.0 to v1.31.0, go-mms RELEASE.md v1.17.0 and v1.18.0):

- `subscribe report`: go-iec61850 hands reports to the command through go-mms's bounded report queue (1024 reports) on a goroutine of its own, so reads and writes of the same association are no longer held by report delivery. A report lost in that queue or in the subscription's channel is counted by the library and announced on the next report (`ReportIndication.LostBefore`, `ClientLostBefore`); the command does not print the announcement yet.
- `goose subscribe`, `sv subscribe`: the library calls the warning for an undecodable frame on a goroutine of its own, through a queue of 64; when frames arrive faster than the warnings are written, the extra warnings are dropped. The command closes the subscriber before it returns, and the close waits for the queued warnings (at most 5 seconds), so, as before, nothing is written after the command's summary.
- Client commands: the log records the MMS client writes about the IED's PDUs (stderr, `--log-level`) are written by a goroutine of their own (go-mms `ObservationQueue`), so a slow stderr no longer holds the association. When they arrive faster than they are written (1024 queued), or when the connection closes while one is being written, the remaining ones are dropped; go-mms counts them (`ObservationStats.Dropped`).
- `serve`: `Server.Close` and `Shutdown` no longer wait without a bound for control callbacks or report buffers (go-iec61850 v1.26.0, v1.29.0), and go-mms bounds the wait of its `ListenAndServe` for connection goroutines (`ServeJoinTimeout`, 5 seconds).

### Testing

The test suite passes unchanged on the new versions, including `TestSubscribeWaitsForReceiver` (`pkg/gooseops`, `pkg/svops`): nothing is written after `Subscribe` returns.

---

## v0.14.6

**Date:** 2026-12-04
**Previous release:** v0.14.5

No command or flag is added or changed.

### Security

- **Built on go-mms v1.16.0 (was v1.14.0), which fixes GHSA-ch8g-43r6-prr8 in `iso.Listener`** (go-mms RELEASE.md, v1.15.0 and v1.16.0). `iec61850ctl serve` listens with `iso.Listen`. Before, 64 connections that sent nothing kept every other client from associating until their handshake deadline (10 s). Now:
  - a connection beyond the listener's 64 handshake places is closed at once;
  - one IPv4 address, or one IPv6 /64, holds at most 8 of the places;
  - a handshaken connection gives its place back while it waits to be served.

  Who notices: more than 8 clients handshaking at the same moment from one address (or one IPv6 /64) against `serve`; the ninth is closed at once instead of waiting. `serve` sets no connection authorizer, `tls.Config` callback or security event hook, so the other v1.16.0 changes to the handshake deadline and to `Close` do not change what it does.

### Changed

- go-mms v1.15.0 also bounds `Client.Close` and `Client.Abort` by their context and calls the send-side `RawHook` after the write. The client commands set no `RawHook`, metrics observer or report drop observer, so their behaviour and output are unchanged. go-iec61850 stays at v1.25.2.

---

## v0.14.5

**Date:** 2026-11-30
**Previous release:** v0.14.4

No command or flag is added or changed.

### Changed

- Built on go-iec61850 v1.25.2 (was v1.25.1) (go-iec61850 RELEASE.md, v1.25.2). go-iec61850 v1.25.2 only changes when `rsession.Transport.Stats` counts a frame (`Received` before `Recv` can return it, `Sent` before the write; final values unchanged) and requires go-mms v1.14.0, which iec61850ctl already uses. iec61850ctl does not use `rsession` (R-GOOSE/R-SV): its `goose` and `sv` commands work on Ethernet, so users see no difference in behaviour or output.

---

## v0.14.4

**Date:** 2026-11-30
**Previous release:** v0.14.3

No command or flag is added or changed.

### Changed

- Built on go-iec61850 v1.25.1 (was v1.25.0) and go-mms v1.14.0 (was v1.13.0) (go-iec61850 RELEASE.md, v1.25.1; go-mms RELEASE.md, v1.14.0). go-iec61850 v1.25.1 has no library code changes. go-mms v1.14.0 adds `ServerOptions.LegacyServiceUnknown`, which reports InitializeJournal and GetDomainAttributes under the `Unknown` metrics and log label as before go-mms v1.13.0; it is off by default and `iec61850ctl serve` neither sets it nor installs metrics, so the tool's behaviour and output are unchanged.

---

## v0.14.3

**Date:** 2026-11-30
**Previous release:** v0.14.2

No command or flag is added or changed.

### Changed

- Built on go-iec61850 v1.25.0 (was v1.24.0) and go-mms v1.13.0 (was v1.12.0) (go-iec61850 RELEASE.md, v1.25.0; go-mms RELEASE.md, v1.13.0). Those releases add server decision points (`Authorize`) and security events; `iec61850ctl serve` sets neither, so it answers every request as before and nothing changes on the wire. What reaches the tool:
  - `serve`: a control, report control block or lock is no longer left held when a callback ends its goroutine with `runtime.Goexit` (the tool's own control handlers do not); a panicking report buffer or clock on an engine goroutine is recovered instead of ending the process.
  - The client commands: when a report handler or hook ends its goroutine, the association ends with an error instead of being reported as an orderly close; go-mms's metrics count InitializeJournal and GetDomainAttributes under their own service names instead of `Unknown`. The tool installs no metrics, so its output is unchanged.
- CI: the release workflow uses the shared `go-binary-release.yml` at v3.9.0 (was v3.8.0), which refuses release notes marked as a draft.

---

## v0.14.2

**Date:** 2026-11-29
**Previous release:** v0.14.1

No command or flag is added or changed.

### Changed

- Built on go-iec61850 v1.24.0 (was v1.23.1) and go-mms v1.12.0 (was v1.11.1) (go-iec61850 RELEASE.md, v1.24.0; go-mms RELEASE.md, v1.12.0). For `subscribe-report` this means the segments of a report are reassembled per RptID, so interleaved segmented reports of several report control blocks under a glob match are no longer lost, and segments that do not form one report are dropped instead of the first segment being shown as the report.

---

## v0.14.1

**Date:** 2026-11-16
**Previous release:** v0.14.0

No command or flag is added or changed.

### Changed

- Built on go-iec61850 v1.23.1 (was v1.23.0), go-mms v1.11.1 (was v1.11.0), go-cotp v1.4.2 (was v1.4.1) and go-tpkt v1.2.2 (was v1.2.1) (go-iec61850 RELEASE.md, v1.23.1; go-mms RELEASE.md, v1.11.1; go-cotp RELEASE.md, v1.4.2; go-tpkt RELEASE.md, v1.2.2). For the tool this means fewer allocations per COTP data segment and TPKT packet (a segment of at most 8192 octets and a packet of at most 8196 octets reuse the buffer of the previous one, and a TSDU of one segment is returned without a copy); nothing changes on the wire or in the output.
- CI: the documentation check runs docsync v0.4.0 (was v0.3.x).

---

## v0.14.0

**Date:** 2026-11-15
**Previous release:** v0.13.8

### Breaking

Two script-facing changes; the exit codes are also in [docs/exitcodes.md](docs/exitcodes.md).

- `scl parse` and `scl convert` exit `3` (invalid reference, configuration or SCL) for a file that is not valid SCL, was `2`, as docs/exitcodes.md documents. A script that tells a wrong command line (`2`) from a bad input file (`3`) now sees the file as the cause. Nothing else is needed: `3` is the documented code, and no flag restores `2`.
- `server start --max-connections` is applied: the server serves 5 MMS connections at once by default, was up to 1024 (the go-iec61850 default) with the flag accepted and not applied. The connection of a further client is closed at once, before the association, and its dial fails. Give a larger `--max-connections` (for example `--max-connections 1024`) for the old number.

### Changed

- Each MMS request inside `get file`, `list files`, `get journal` and `subscribe report` (every file open, read and close, every RCB read and write of the subscription setup) is bounded by the request timeout; a server that does not answer ends the command with exit `5`. A given `--timeout` replaces the defaults of these commands, 60s for `get file` and 30s for the other three, which apply without the flag.
- `get file` holds at most 256 MiB of a file in memory; a larger file stops the download, nothing is written to stdout or `--output`, and the command exits `10`.
- `scl parse` and `scl convert` read at most 1 GiB of an SCL file, follow at most 64 nested type references on one path and expand at most 33,554,432 DO, SDO, DA and BDA instances (a path counting one more for each 256 bytes), the bounds go-iec61850 applies to `server start`, `goose` and `sv`. A file beyond them is refused with exit `3`.
- `http`: the body of `/api/find/path` and `/api/find/bulk` is at most 1 MiB (`413` beyond it), `ln_pattern` at most 256 bytes and a bulk request at most 10,000 mappings (`400` beyond them). The `baseLn` of a bulk mapping matches as before: every LN name that contains it.
- Text from a device, a GOOSE or SV frame or a file reaches stdout and stderr with its terminal controls escaped (`\u00XX`, and `\xNN` for a byte that is not UTF-8). JSON output decodes to the same strings, and `get file` writes the file's bytes unchanged ([SECURITY.md](SECURITY.md#text-from-devices-and-frames)).
- `subscribe report --resv-tms` takes -1..32767 (ResvTms is an INT16 of seconds); a value outside it exits `2` before the device is contacted, also on 32-bit platforms, where a value beyond 32 bits is no longer cut to its low bits.
- `server start --values` refuses a file in which the milliseconds (0..65535) or the time quality (0..255) of a UTC time, or the number of a bit string (0..65535), is outside its field, with exit `3`.
- SECURITY.md lists every bound and what the command does beyond it.

### Fixed

- `control operate --confirm-ref` and `set object --verify` compare a float read-back at the attribute's precision: a FLOAT32 read-back with the value rounded to float32, a FLOAT64 read-back exactly; NaN matches NaN and an infinity itself. A FLOAT32 setpoint such as 100.1 or 230.4 is confirmed (exit `0`, was `12`), and a value that reads back different, such as 1e-7 read back as 0, is a mismatch (exit `12`, was `0`).
- `control operate`: after a failed select or operate, the Cancel of a selected control and the read of LastApplError run for up to 2 s each on a context of their own, so they are also sent when the journey ended by `--timeout` or Ctrl-C.
- The exit-code table of `iec61850ctl --help` lists the current codes, those of docs/exitcodes.md.
- The help of `--max-connections`, the comment of `RunConfig.MaxConnections` and docs/api say what the flag does.

### Tests

- An allocation or work budget test for each bound, and `TESTING.md` with the lifecycle matrix of the long-running modes.
- The retry and docs-capture tests wait without sleeps (`testing/synctest`, a probe frame), and the goroutine leak check of the chaos tests compares stacks rather than counts.

---

## v0.13.8

**Date:** 2026-11-14
**Previous release:** v0.13.7

No command or flag is added or changed.

### Changed

- Built on go-iec61850 v1.23.0 (was v1.22.0) and go-mms v1.11.0 (was v1.10.0) (go-iec61850 RELEASE.md, v1.23.0; go-mms RELEASE.md, v1.11.0).
- `server start`: the server holds at most 1024 associations at once, as many as the connections it serves; go-mms's own default of 100 does not apply.
- Every MMS connection, of the client commands and of `server start`, carries TSDUs of up to the MMS PDU size and its framing (65,539 octets at the least); a longer one ends the connection, where up to 4 MiB were taken before. A peer that keeps to the negotiated PDU size is not affected.
- `server start` answers a request larger than the negotiated PDU size from its invokeID alone.

---

## v0.13.7

**Date:** 2026-11-14
**Previous release:** v0.13.6

No command or flag is added or changed. The libraries now refuse some input they accepted before; the defaults are above what a real substation uses, and no flag changes them.

### Changed

- Built on go-iec61850 v1.22.0 (was v1.20.2), go-mms v1.10.0 (was v1.9.3), go-cotp v1.4.1 (was v1.3.0) and go-tpkt v1.2.1 (was v1.1.0) (go-iec61850 RELEASE.md, v1.21.0 and v1.22.0; go-mms RELEASE.md, v1.10.0).
- `get file` stops with an error when the server sends more than 64 MiB beyond the size it announced, or more than 64 answers in a row without data.
- `subscribe report` drops a segmented report whose buffered segments grow beyond 64 MiB, or whose last segment has not arrived 60 seconds after its first.
- `goose subscribe` and `sv subscribe` supervise at most 4096 streams; a frame of a further stream is dropped.
- `sv publish`, `sv sniff` and `sv subscribe`: an svID or datSet longer than 129 octets (IEC 61850-9-2 Table 14) is refused; `sv publish` does not start, and the receiving commands count such a frame as undecodable.
- `server start`: at most 1024 connections at once; a client write of a non-zero IntgPd below 100 ms to a BRCB, URCB or LCB is answered with object-value-invalid; NumOfSG, LActTm and ResvTms of an SGCB are read-only; an SCL file is refused at start beyond 1 GiB, 1024 nested elements, 64 type references on one path or 33,554,432 expanded instances; each association holds at most 32 open files and 256 named variable lists, and a write to a client that stops reading ends its association after 10 s. `--max-connections` is still not passed to the server. docs/SERVER.md has a new Limits section.
- `get journal` reads one page per request and is not affected by the new journal read limits of go-iec61850.

---

## v0.13.6

**Date:** 2026-11-14
**Previous release:** v0.13.5

No change to commands or output.

### Changed

- Built on go-mms v1.9.3 (was v1.9.2) and go-iec61850 v1.20.2 (was v1.20.1). go-mms v1.9.3 bounds counts, indexes and REAL exponents that come from a server when they are decoded (go-mms RELEASE.md, v1.9.3); the go-iec61850 library code is unchanged.

---

## v0.13.5

**Date:** 2026-11-14
**Previous release:** v0.13.4

### Fixed

- `sv subscribe` and `goose subscribe` (`pkg/svops`, `pkg/gooseops`): `Subscribe` returned while the goroutine that receives frames was still running, so an `undecodable frame` warning could be printed after the summary, and the summary could miss the last frames counted. `Subscribe` now stops that goroutine and waits for it before the summary; it returns at most one receive poll interval (100 ms on raw sockets) after the stop.

### Tests

- `TestSubscribeUndecodableAndCancel` failed under load (iec61850ctl#41): it sent the frame after 50 ms and cancelled 100 ms later, so a subscriber that started late was cancelled before it saw the frame. It runs in a `testing/synctest` bubble and cancels once the subscriber has handled the frame. New `TestSubscribeWaitsForReceiver` in both packages checks that `Subscribe` does not return before its receive goroutine has stopped.

---

## v0.13.4

**Date:** 2026-11-14
**Previous release:** v0.13.3

No change to commands or output.

### Changed

- Built on go-iec61850 v1.20.1 (was v1.19.4). v1.20.0 added the sender address of R-GOOSE and R-SV frames to the library; the commands do not use it yet.
- CI: otfabric/engineering policy 1.6, the shared workflows v3.8.0, and one pull request workflow with a single required check.

---

## v0.13.3

**Date:** 2026-11-12
**Previous release:** v0.13.2

No change to commands or output.

### Changed

- The e2e lock (`e2e/testdata/interop.lock.json`) pins iec61850-interop v1.6.1 (was v1.4.0), the release go-iec61850 and go-mms pin: `source_commit` 4fcb6c1, and the five adapter images by the digests of the v1.6.1 release. The fixtures (IED `iec61850-v3`, GOOSE `goose-v1`, SV `sv-v1`) and their hashes are unchanged. docs/INTEROP.md and the generated docs/interop-examples.md name v1.6.1 and its digests.
- go-iec61850 v1.19.4 and go-mms v1.9.2 are still the latest releases.

### Verified

- e2e locally (Docker linux/arm64, `CI=1`, the pinned v1.6.1 images) with all 23 stacks of the e2e workflow (client journeys, reverse server, server reader, GOOSE, SV): 34 top-level tests, 155 subtests passed, 0 skipped, 0 failed.

---

## v0.13.2

**Date:** 2026-11-12
**Previous release:** v0.13.1

No change to commands or output.

### Changed

- go-iec61850 v1.19.4 and go-mms v1.9.2 (were v1.19.1 and v1.9.1): a custom dialer that returns neither a connection nor an error fails the dial instead of panicking.

---

## v0.13.1

**Date:** 2026-11-12
**Previous release:** v0.13.0

### Changed

- **Built on go-iec61850 v1.19.1 and go-mms v1.9.1** (were v1.19.0 and v1.9.0): bug fixes, no API change. The changes iec61850ctl users see:
- Server (`serve`): shutting down while journal or setting-group requests are in flight no longer races with them.
- R-GOOSE/R-SV: sending on a session that is being closed returns an error instead of racing with the close.
- Integer conversions in the MMS, GOOSE, SV and R-GOOSE/R-SV codecs are range-checked, so out-of-range values are refused instead of wrapping.
- `version` lists `go-iec61850 1.19.1` and `go-mms 1.9.1`.
- CI: the otfabric/.github reusable workflows are pinned at v3.6.0, the engineering policy at v1.5.0, and golangci-lint at v2.15.0.

---

## v0.13.0

**Date:** 2026-11-11
**Previous release:** v0.12.0

### Changed

- **Built on go-iec61850 v1.19.0 and go-mms v1.9.0** (were v1.17.1 and v1.8.0). The changes iec61850ctl users see:
- Controls: the client sends the control `T` with TimeQuality 0x2a (clock not synchronised; was 0x0a), and the `serve` server stamps the operate `t` and `LActTm` with the same quality. The host time is unchanged.
- Server (`serve`): reports leave as soon as a trigger fires, without the fixed delay of about 100 ms; members that change at the same moment go in one report, and an RCB's `BufTm` now holds a report for that time to collect further changes. A BRCB sends its buffered entries right after the RptEna response. `subscribe report` registers its handler before it enables the RCB, so no entries are lost.
- Client: requests beyond the negotiated number of outstanding requests wait for a free slot, and data deeper than the negotiated nesting level is refused (ISO 9506-2 clause 8.2).
- `version` lists `go-iec61850 1.19.0` and `go-mms 1.9.0`.

---

## v0.12.0

**Date:** 2026-11-11
**Previous release:** v0.11.3

### Changed

- **Built on go-iec61850 v1.17.1 and go-mms v1.8.0** (were v1.16.2 and v1.7.2): their IEC 61850 and ISO 9506 spec reviews. The changes iec61850ctl users see:
- Server (`serve`): SCL ReportControl instances follow IEC 61850-6 `indexed`, which defaults to true. `<ReportControl name="urcb">` is served as `urcb01`, and a control block already named `urcb01` becomes `urcb0101`; set `indexed="false"` to keep the name as written. The fixtures locked to iec61850-interop keep their SCL, so their RCBs are now `urcb0101` and `brcb0101`; the other test fixtures set `indexed="false"`.
- Server: journals are named after their `Log`, as IEC 61850-8-1 §17.3 specifies (`LLN0$EventLog`, was the LCB name); a model without logs answers `list journals` with an empty list instead of an error. A URCB reads `OptFlds` buffer-overflow and entryID back as false (8-1 Table 63). Control blocks are no longer counted as data objects in `list lns` (LLN0 of the fixture: 2, was 5).
- `list journals` suggests `--journal LLN0.EventLog`, and `get journal` accepts that dotted form as well as `LLN0$EventLog`; the old hint named only the log, which a standard server does not find.
- Controls: Select followed by Operate reuses one ctlNum, and a granted SBO read shows the server's `LD/LN$CO$DO` reference. Refusals carry the IEC 61850-8-1 codes.
- Disconnecting performs an orderly release (Conclude, then A-RELEASE) instead of only closing the connection.
- `version` lists `go-iec61850 1.17.1` and `go-mms 1.8.0`.

---

## v0.11.3

**Date:** 2026-11-10
**Previous release:** v0.11.2

### Changed

- **Built on go-iec61850 v1.16.2** (was v1.9.1). The changes iec61850ctl users see:
- Control errors: `add_cause` of a LastApplError names the IEC 61850-7-2 AddCause (values 8 to 17 followed no standard before; `blocked-by-interlocking` is 10, for example), and the LastApplError is decoded from all five members a server sends, so `add_cause` is no longer read from the control number (go-iec61850 v1.10.0).
- Controls: the two bits of the Check attribute (synchrocheck, interlock-check) are sent in IEC 61850-8-1 order; they were swapped (go-iec61850 v1.10.1).
- Server (`serve`): a refused control write is preceded by a LastApplError InformationReport, as libiec61850 does; a data set member that names a data object or constructed attribute is reported as the whole value, and an attribute without a value yet is reported with its type's default (go-iec61850 v1.9.4, v1.10.0).
- SCL: files that declare UTF-8 as `utf8` or US-ASCII are read; an address `<P type="IP" xsi:type="tP_IP">` keeps its type; an optional boolean whose schema default is true reads true when absent; an Edition 1 report control block allows general interrogation (go-iec61850 v1.12.0, v1.16.1).
- Report control blocks loaded from SCL (`serve`, and `get report` / `list reports` against such a server): an `OptFields` element without `bufOvfl` now has buffer overflow set, the IEC 61850-6 schema default (go-iec61850 v1.16.1). The golden outputs for the unbuffered `urcb01` of the test fixture change accordingly.
- `version` lists `go-iec61850 1.16.2`.

---

## v0.11.2

**Date:** 2026-11-10
**Previous release:** v0.11.1

### Changed

- **Built on go-mms v1.7.2** (was v1.4.0). A TimeOfDay (BinaryTime) whose millisecond field is one day or more now decodes instead of failing the whole PDU: ISO 9506-2:2003 §7.5.1 only requires bits 28–31 to be zero, so a 4-octet value keeps the field as is (up to 2^28−1 ms, a deadline past midnight) and a 6-octet value carries it into the following days. A field with bits 28–31 set is rejected (otfabric/go-mms#30).
- From go-mms v1.5.0 to v1.7.1: a GetVariableAccessAttributes response with the optional `address` encoded primitive, as some servers send it, no longer fails to decode; and closing a client connection is bounded by its context when a request write is stalled. `version` lists `go-mms 1.7.2`.

---

## v0.11.1

**Date:** 2026-11-08
**Previous release:** v0.11.0

### Changed

- Built on go-iec61850 v1.9.1 (was v1.7.0). v1.8.0 to v1.9.1 change only go-iec61850's bundled `sclparse` and `sclgen` tools (organisation exit codes, the one-line `version` and `version --json`, shell completion); the library code iec61850ctl uses is the same, so iec61850ctl behaves as before. `version` lists `go-iec61850 1.9.1`.
- Release binaries are built with the latest Go 1.26 patch release (otfabric/.github release workflow v3.6.0); they were built with the exact Go version in `go.mod` (1.26.0).

---

## v0.11.0

**Date:** 2026-11-07
**Previous release:** v0.10.0

### Added

- `version --json` (also `--format json` or `IEC61850CTL_FORMAT=json`) prints the build metadata as one JSON object with the keys `name`, `version`, `tag`, `commit`, `built`, `libraries`, `go`, `platform` in that order ([docs/json-output.md](docs/json-output.md#version---json)).
- Shell completion for flag values in bash, zsh, fish and PowerShell: every fixed-value flag (`--format`, `--log-level`, `--log-format`, `--fc`, `--type`, `--mode`, `--or-cat`, `--include`, `--layout`, `--opt-flds`, `--smp-mod`) completes its values, SCL, JSON, CSV and `.cfg` file flags complete files of that type, `--files-dir` directories and `--iface` the network interfaces. Other value flags no longer offer file names.

### Changed

- `version` prints one line in the organisation format, `iec61850ctl 0.11.0 (tag v0.11.0, commit <full sha>, built <date>, go-cotp 1.3.0, go-iec61850 1.7.0, go-mms 1.4.0, go-tpkt 1.1.0, go1.26.10, linux/amd64)`, was a multi-line `iec61850ctl version: v0.11.0` block. The version has no leading `v`; the tag part is left out when the binary was not built from a tag; the OT Fabric libraries (`go-*` modules) the binary is built on follow the build date. A `go install …@vX.Y.Z` build reports that version; a development build reports `dev`, with the VCS revision (`-dirty` for uncommitted changes) as commit.
- `make build` injects the version and tag only when HEAD is exactly on a tag, and otherwise builds a `dev` binary (was the `git describe` string, such as `v0.10.0-4-g0978e46-dirty`); it injects the full commit SHA (was the short one).

---

## v0.10.0

**Date:** 2026-11-07
**Previous release:** v0.9.0

### Breaking

Two script-facing changes; the mapping is also in [docs/exitcodes.md](docs/exitcodes.md).

- `goose publish` and `sv publish` refused by a safety guard rail exit `13`, the organisation safety code (otfabric/engineering `standards/api-design.md`), was `2`: without `--yes`, or with the test marker off (`--test=false` / `--simulation=false`) without `--live`. A missing `--iface` stays `2`. Nothing is sent in either case. `errs.ExitSafety`, `errs.ErrSafety` and `errs.Safetyf` are new in `pkg/errs`.
- `control operate` and `set object` change device state and now need `--yes`; without it they refuse before connecting and exit `2` (missing confirmation), where they used to operate or write. `control operate --dry-run` plans the sequence without `--yes`. Add `--yes` to scripts that operate or write.
- `goose gocb set` and `sv svcb set` now need `--yes`; without it they refuse before connecting and exit `2`, where they used to write the control block.
- `subscribe report --purge-buf` now needs `--yes`; without it the command refuses before connecting and exits `2`, where it used to purge the BRCB buffer. Subscriptions without `--purge-buf` are unchanged.

---

## v0.9.0

**Date:** 2026-11-07
**Previous release:** v0.8.0

### Breaking

- `server start` names its MMS domains as IEC 61850-8-1 requires, like other IEC 61850 servers: LDevice@ldName if set, else the IED name followed by the LD instance (`InteropIEDInteropLD`, was `InteropLD`). GoCB, dataset and SVCB references follow. Clients of the self-server set `IEC61850_IED_NAME` / `--ied-name` (`InteropIED`) as for any other server, or address the full domain. The new `--instance-domain-names` flag restores the bare LD instance names. `--values` files keyed by LD instance still apply.

### Added

- The e2e suite runs against a fifth independent stack, cbsigma (cB-Sigma/iec61850 and iec61850-sim v0.1.0, iec61850-interop v1.4.0): client journeys, reverse control/report/reader, and GOOSE in both directions (23 CI jobs).

### Changed

- Built on go-iec61850 v1.7.0. The e2e lock pins iec61850-interop v1.4.0, whose reference reporters and controllers find the logical device from the server directory.

---

## v0.8.0

**Date:** 2026-11-04
**Previous release:** v0.7.0

### Fixed

- Client commands could not connect to IEDs that check the COTP transport selectors, such as the ABB REB500 ([go-iec61850#28](https://github.com/otfabric/go-iec61850/issues/28)): the connection request carried no T-selectors and no TPDU size, and the IED refused it with *address unknown*. The client now sends the libiec61850 defaults (T-selector `0001`/`0001`, TPDU size 1024, session selector `0001`, presentation selector `00000001`, AP-title `1.1.1.999.1`, AE-qualifier `12`) without any flag.

### Added

- Global flags `--local-tsel`, `--remote-tsel`, `--ssel`, `--psel`, `--ap-title`, `--ae-qualifier` and `--tpdu-size` set the ISO addressing for IEDs configured with other values (the SCL `ConnectedAP` `OSI-*` P-types). Selectors are hex (`0001`, `00000001`); an empty value omits the parameter. An invalid value exits `2`.

### Changed

- Built on go-iec61850 v1.6.0, go-mms v1.4.0, go-cotp v1.3.0.

---

## v0.7.0

**Date:** 2026-11-04
**Previous release:** v0.6.2

### Breaking

- Requires Go 1.26 (was 1.25). CI tests Go 1.26 and 1.27.
- `server start` refuses client writes to status and measured values (FC `ST`, `MX`, `SG`, `SR`, `OR`, `EX`), which IEC 61850-7-2 makes read-only to clients; the client gets object-access-denied. The new `--allow-readonly-fc-writes` flag restores the old behaviour for simulators and test fixtures; the reverse e2e suite uses it.

### Fixed

- An unwritten UtcTime on `server start` (for example `SPS1.t`) was read back as 2042-07-14 01:04:00 because go-mms wrapped the zero time; it now reads as the epoch, 1970-01-01 00:00:00.
- `server start` loads large SCL models much faster (go-mms no longer re-sorts its name list on every registration).

### Changed

- Built on go-iec61850 v1.5.0, go-mms v1.3.2, go-cotp v1.2.0, go-tpkt v1.1.0; shared workflows at v3.3.1. `go fix ./...` applied.

---

## v0.6.2

**Date:** 2026-10-31
**Previous release:** v0.6.1

### Changed

- Tests, CI and documents only; `docs/json-output.md` added. `make coverage-gate` is now `make coverage-pkg-check`, and `COVERAGE_MIN` is now `COVER_PKG_MIN`.
- Built on go-iec61850 v1.4.5, go-mms v1.2.4, go-cotp v1.1.1, go-tpkt v1.0.2.

---

## v0.6.1

**Date:** 2026-10-31
**Previous release:** v0.6.0

### Changed

- Tests, CI and documents only; `docs/json-output.md` added. `make coverage-gate` is now `make coverage-pkg-check`, and `COVERAGE_MIN` is now `COVER_PKG_MIN`.
- Built on go-iec61850 v1.4.3, go-mms v1.2.3, go-cotp v1.1.1, go-tpkt v1.0.2.

---

## v0.6.0

**Date:** 2026-10-30
**Previous release:** v0.5.0

### Dependencies

- `go-iec61850` v1.2.2 → v1.3.0, `golang.org/x/sys` → v0.44.0 (govulncheck). Requires Go 1.25.

---

## v0.5.0

**Date:** 2026-10-30
**Previous release:** v0.4.1

### Summary

Exit codes converge on the organisation table (ADR-0006). **Scripts that test for these codes must change.**

| Case | Old | New |
|---|---|---|
| Unclassified failure | 1 | 10 |
| Invalid reference, configuration or SCL | 2 | 3 |
| Connection failed or lost | 3 | 4 |
| Timeout, `--count` not reached | 4 | 5 |
| Not found | 5 | 11 |
| Authentication failed, service not permitted, raw-socket permission | 6 | 9 |
| Write or enable verification mismatch | 7 | 12 |

Unchanged: 0, 2 for invalid flags and values and refused publishes, 6 for a server's rejection, 8, 130. The HTTP API's statuses and `code` values do not change.

### Added

- `IEC61850CTL_FORMAT` (canonical) and `IEC61850CTL_OUTPUT_FORMAT` set the default of `--format` on commands that have it.

---

## v0.4.1

**Date:** 2026-10-28

### Summary

Interop e2e moves to the renamed [iec61850-interop v1.0.1](https://github.com/otfabric/iec61850-interop/releases/tag/v1.0.1) adapters on [go-iec61850 v1.2.2](https://github.com/otfabric/go-iec61850/releases/tag/v1.2.2) and [go-mms v1.2.2](https://github.com/otfabric/go-mms/releases/tag/v1.2.2). The release also fixes four CLI inconsistencies in exit codes and output, and brings the README and reference docs up to date for MMS, GOOSE, Sampled Values, SCL and the HTTP API.

### Fixes

- **Missing objects exit `5`.** A server answer of MMS *object-non-existent* (the data-access result, or the access-class service error) now exits `5` (not found) instead of `6`. This covers `get object`, `get report` and the other reads of a nonexistent object. Other data-access errors (access denied, temporarily unavailable, …) still exit `6`. The HTTP API returns `404 not_found` for the same errors, where it returned `403 rejected`. `control` on a DO without a `ctlModel` (status-only) still exits `6`, now reported as not controllable.
- **`get report` ref.** `report.ref` in `get report --format json` is now `LD/LN.RP.name` / `LD/LN.BR.name`, the same form as `list reports`. `list reports --all` and `tree` use it too.
- **`goose gocb set` / `sv svcb set` verify enable.** With `--enable` or `--disable`, a GoEna/SvEna that reads back the other value now exits `7` (verification mismatch) instead of `0`. The read-back is still printed. This happens with `server start`, which accepts the write but does not publish.

### HTTP API

- **`POST /api/find/path` body keys are snake_case**: `ln_pattern`, `do_name`, `da_name`, `include_das`, `detailed`. The v0.4.0 PascalCase keys (`LNPattern`, `DOName`, `DAName`, `IncludeDAs`, `Detailed`) are still accepted but deprecated, and will be removed in a later release. When a body has both forms of a key, the snake_case one wins.

### Documentation

- The README describes the whole tool (MMS client and server, GOOSE, Sampled Values, SCL, HTTP API) instead of "IEC 61850 MMS". New sections: platform support and raw-socket permissions, release download with checksum verification, a safety table, and complete exit codes. The root `--help` matches.
- [docs/HTTP.md](docs/HTTP.md) (new): every endpoint with real responses, error codes, and deployment guidance. The API has no authentication or TLS, and `--listen` defaults to all interfaces.
- AUTOMATION, SERVER, PROTOCOL, INTEROP and SECURITY checked against the CLI: GOOSE/SV formats and events, refreshed JSON examples, GoCB/MSVCB behaviour of `server start`, and the GOOSE/SV security notes.

### Interop

- **iec61850-interop v1.0.1.** The adapter repository otfabric/mms-interop is now [otfabric/iec61850-interop](https://github.com/otfabric/iec61850-interop). e2e pins its v1.0.1 images by digest:

  | Stack | Image |
  |-------|-------|
  | libiec61850 | `ghcr.io/otfabric/iec61850-interop-libiec61850@sha256:c90b97fb41905983ad8e3db258aee03621348c53cbc50ac9d44dafb72df601e4` |
  | iec61850bean | `ghcr.io/otfabric/iec61850-interop-iec61850bean@sha256:5545f059848ac19178fa934a5018c815978081af002ca7db6479d4bfd527e864` |
  | dscsystems | `ghcr.io/otfabric/iec61850-interop-dscsystems@sha256:9c9a48eb3608c75e45a359b7c4614eb1cd7c3da9197dfbc18710b87647d7cf67` |
  | iec61850-rust | `ghcr.io/otfabric/iec61850-interop-iec61850-rust@sha256:77dc11a2580f784dcdb9f06f3420c0fe7cfa264e73bc881d6f2fe26bb79f6795` |

  The fixtures are unchanged (`iec61850-v3`, `goose-v1`, `sv-v1`). Local images default to `iec61850-interop-<stack>:local`, and `make e2e-update-fixtures` reads `IEC61850_INTEROP_DIR` (was `MMS_INTEROP_DIR`). The adapter environment variables and command names are unchanged.
- **DPS and BCR values.** `TestRead_ST_DPS1AndTotVAh` asserts `GGIO1.DPS1.stVal` = 2 (on) and `MMTR1.TotVAh.actVal` = 42 on all four stacks, with no exemptions.
- `TestInteropSuiteNames` keeps the old suite name out of everything but the historical release notes, and checks the lock's repository and image names.

### Dependencies

- `github.com/otfabric/go-iec61850` **v1.2.1** → **v1.2.2**
- `github.com/otfabric/go-mms` **v1.2.1** → **v1.2.2**

---

## v0.4.0

**Date:** 2026-10-28

### Summary

Sampled Values support on [go-iec61850 v1.2.1](https://github.com/otfabric/go-iec61850/releases/tag/v1.2.1), interop e2e against the SV adapters of [mms-interop v0.4.0](https://github.com/otfabric/iec61850-interop/releases/tag/v0.4.0), and GOOSE/SV reference pages with real example sessions.

### Highlights

#### Sampled Values (`sv` subtree)

- **`sv list --scl`**: the SampledValueControl blocks of an SCL file with their SMV address, svID, rate, noASDU, OptFlds, profile (`9-2LE` or `generic`) and the sample layout of the dataset. Output as text or JSON.
- **`sv sniff --iface`**: decodes SV ASDUs on an interface without supervision. Filters: `--appid`, `--dst`, `--sv-id`. Samples are decoded with `--layout` (`9-2LE` or a list of leaf encodings) or the layout of `--scl`/`--svcb`, else shown as hex. `--sample-every` thins the output.
- **`sv subscribe --iface --scl --svcb`**: a subscription built from SCL that validates confRev, datSet, smpRate/smpMod and the sample size, and supervises smpCnt per stream (start, gap, duplicate, out-of-order, timeout, restored, synch, confrev, invalid). A statistics table (rate, ASDUs, lost, duplicates, out-of-order, invalid, timeouts, smpCnt/wrap, smpSynch, confRev) prints every `--stats-interval` and at the end; `--sample-every` prints every Nth sample, with 9-2LE channels in amperes and volts. JSON Lines with `--format jsonl`.
- **`sv publish`**: publishes an SVCB from SCL at its configured rate.
  - The guard rails are those of `goose publish`: an explicit `--iface`, `--yes`, and frames with the simulation bit set unless `--simulation=false` is combined with `--live`.
  - `--value` sets sample leaves by index, member reference, `REF#N`, or 9-2LE channel (`IA`…`VN`, `qIA`…`qVN`). Qualities accept names (`invalid+test`), a 32-bit word or 13 binary digits.
  - `--waveform CHANNEL=PEAK[,HZ[,PHASE]]` injects a sine on a 9-2LE channel (peak A or V), computed from the sample index so it is exact under scheduling jitter.
  - `--smp-synch`, `--frequency`, `--src`, `--bare-domain`. The summary reports samples, frames, skipped and late samples, and send errors.
- **`sv svcb get|set`**: reads and writes a multicast SV control block over MMS: SvEna, MsvID, DatSet, SmpRate, OptFlds, SmpMod. SvEna is written last.
- SV transport and validation errors map onto the usual exit codes (`2`, `5`, `6`, `8`).

#### Documentation

- [docs/SV.md](docs/SV.md) (new) and [docs/GOOSE.md](docs/GOOSE.md) (rewritten) document every subcommand and flag with example sessions captured from real runs (`TestCaptureDocExamples`). The README command overview covers `sv`.
- `TestDocsCoverCommands` fails when a goose/sv subcommand or flag is missing from its page or the README. `TestDocExamplesParse` parses every documented command line and every cobra `Example`.

#### Interop

- e2e now pins mms-interop v0.4.0: IED fixture `iec61850-v3` (adds `MSVCB02`), GOOSE fixture `goose-v1`, SV fixture `sv-v1`.
- New CI jobs `e2e / sv-libiec61850`, `sv-dscsystems` and `sv-iec61850-rust`. They cover `sv subscribe`/`sv sniff` against each stack's SV publisher and `sv publish` against each stack's SV subscriber, for both the 9-2LE and the generic stream, with value, header and loss assertions.
- The forward jobs read `MSVCB02` with `sv svcb get` from the libiec61850 and dscsystems IED servers, and assert the failure on the stacks that do not model it.
- Registered limitation: libiec61850's SV subscriber drops ASDUs with a two-octet smpMod, which go-iec61850 sends.

#### Fixed

- go-iec61850 v1.2.1: `get ds` of a dataset that does not exist exits `5` on every stack; the first report of a member without a previous value no longer carries a spurious `quality-change` reason.
- `goose publish` and `sv publish` share one implementation of the publish guard rails.
- Three test flakes (GOOSE initial state, report keep-alive cancellation, parallel golangci-lint runs).

---

## v0.3.0

**Date:** 2026-10-28

### Summary

GOOSE support on [go-iec61850 v1.1.0](https://github.com/otfabric/go-iec61850/releases/tag/v1.1.0), plus a quality pass:
- typed errors with stable exit codes
- structured logging
- connect retries and timeouts
- in-process CLI tests with golden output
- chaos and fuzz tests
- a 90% per-package coverage gate

### Highlights

#### GOOSE (`goose` subtree)

- **`goose list --scl`**: the GOOSE control blocks in an SCL file, each with its GSE address (MAC, APPID, VLAN, Min/MaxTime) and dataset members. Output as text or JSON.
- **`goose sniff --iface`**: decodes every GOOSE frame on an interface. Filters: `--appid`, `--dst`, `--gocb-ref`. Output as text or JSONL.
- **`goose subscribe --iface --scl --gocb`**: a subscription built from SCL that validates confRev, datSet, goID and member types, and supervises the stream like LGOS (timeouts, stNum/sqNum gaps, duplicates, restarts). It ends with a per-stream summary. With `--count`, it exits `4` if the count is not reached within `--duration`.
- **`goose publish`**: publishes a GoCB from SCL with `--value` overrides and `--changes`/`--interval` state changes.
  - It needs an explicit `--iface` and `--yes`.
  - Frames carry `test=true` unless `--test=false` is combined with `--live`.
- **`goose gocb get|set`**: reads and writes a GoCB over MMS: GoEna, GoID and DatSet. GoEna is written last.
- **`--bare-domain`** matches publishers whose MMS domain is the bare LD instance (such as go-iec61850 and the bundled server) instead of IED name + LD.
- The raw transports are AF_PACKET on Linux (needs `CAP_NET_RAW`) and BPF on macOS/BSD (needs access to `/dev/bpf*`).

#### Errors and exit codes

- Stable exit codes:

  | Code | Meaning |
  |------|---------|
  | `2` | usage or invalid input |
  | `3` | connection failed or lost |
  | `4` | timeout |
  | `5` | not found |
  | `6` | rejected or denied |
  | `7` | verification or confirmation mismatch |
  | `8` | unsupported |
  | `130` | interrupted |

- GOOSE transport errors map onto the same codes: a missing interface gives `5`, missing permission gives `6`, an unsupported platform gives `8`.
- The HTTP API returns typed status codes and an error `code` field.

#### Global flags

- `--log-level` and `--log-format` (slog, on stderr).
- `--connect-timeout` and `--timeout`.
- `--retry` and `--retry-max-delay`. Retries use go-mms `RetryPolicy`/`Retry` with backoff and jitter; invalid input, authentication failures and interrupts are never retried.

#### Reliability

- `subscribe report --keepalive` (default `5s`) detects a lost association and exits with code `3`.
- Fixed:
  - Journal paging could loop forever.
  - `list das` output order is now stable and names are no longer doubled.
  - Control mode and confirmation failures return the right exit codes.
  - A float32 overflow in control values is now an error.
  - GOOSE `--value` rejects text that is not printable ASCII for VisibleString members.
  - `list lns` exits `5` for an unknown LD even when the server answers with an empty name list (dscsystems).
  - `get report` reports the BRCB read error when a BRCB exists but cannot be read, instead of the "no URCB" error of the RP fallback.
- `server start --files-dir` (read-only MMS file service) and `--port 0` (ephemeral port).

#### Testing

- `cmd/` is driven in-process against the bundled server, with golden output for every format.
- A chaos proxy injects stalls, resets and slow peers, with goroutine-leak checks.
- GOOSE e2e tests run over the go-iec61850 in-memory hub.
- Interop e2e now covers all four [mms-interop v0.3.0](https://github.com/otfabric/iec61850-interop/releases/tag/v0.3.0) stacks, with images pinned by digest. 20 CI jobs in total:
  - **Peers.** libiec61850 and iec61850bean as before, plus [dscsystems/go-iec61850](https://github.com/dscsystems/go-iec61850) and [iec61850-rust](https://github.com/csp0924/iec61850-rust).
  - **Client and reverse journeys.** Run against all four stacks: client, reverse control/report and reverse reader.
  - **GOOSE.** `goose publish`, `subscribe` and `sniff` against the GOOSE adapters of libiec61850, dscsystems and iec61850-rust, in both directions, on a Docker bridge.
  - **Known limitation.** iec61850-rust cannot read a BRCB (`TimeOfEntry` is object-access-unsupported). This is asserted as an expected failure.
- Fuzz targets cover references, SCL, value formatters and parsers, HTTP handlers, and GOOSE APPID/value parsing.
- New make targets: `make coverage-gate` (every package at 90% or more) and `make fuzz`. A CI `quality` job runs both.

### Dependencies

- `github.com/otfabric/go-iec61850` **v1.0.9** → **v1.1.0**
- `github.com/otfabric/go-mms` **v1.1.0** → **v1.2.1**
- `github.com/otfabric/go-cotp` **v1.0.4** → **v1.1.0** (indirect)
- `github.com/otfabric/go-tpkt` → **v1.0.1** (indirect)

### Removed

- The `results.json` and `test_rcb.sh` artefacts. `mapping.json` moved to `docs/examples/`.

---

## v0.2.1

**Date:** 2026-10-28

### Summary

Bump the MMS stack to [go-mms v1.1.0](https://github.com/otfabric/go-mms/releases/tag/v1.1.0)
and [go-iec61850 v1.0.9](https://github.com/otfabric/go-iec61850/releases/tag/v1.0.9).
No CLI flags or output schema change.

### Dependencies

- `github.com/otfabric/go-iec61850` **v1.0.6** → **v1.0.9**
- `github.com/otfabric/go-mms` **v1.0.5** → **v1.1.0**

### Changed

- Seeded `BinaryTime` values outside 1984-01-01…2163-06-05 are clamped
  to that range so the local server can still encode them (go-mms v1.1.0
  rejects Unix 0 and other out-of-range instants).
- `list files --detailed` already omitted a missing `lastModified`; that
  matches the optional field on the v1.1.0 wire.
- Unused BRCB `TimeOfEntry` on the bundled server is 1984-01-01 (from
  go-iec61850 v1.0.9), so a read of an empty buffer no longer fails.

---

## v0.2.0

**Date:** 2026-07-27

### Summary

Control and scalar write CLI, buffered-report purge/resume, reverse reader interoperability, and stronger failure/automation contracts. Requires [mms-interop v0.1.4](https://github.com/otfabric/iec61850-interop/releases/tag/v0.1.4) for the ING `SetInt1` write fixture and digest-pinned CI images.

### Highlights

#### Control

- **`control inspect` / `control operate`** — ctlModel-aware atomic journeys (`auto` / `direct` / `sbo` / `sbow`) on one association; no cross-process select
- **Confirmation** — only via `--confirm-ref`; statuses: `planned`, `operated`, `confirmed`, `operated-unconfirmed`, `confirmation-mismatch`, `failed`
- **JSON-on-failure** — with `--format json`, journeys that reach execution emit exactly one result document even on non-zero exit
- **Cancel cleanup** — best-effort after select-without-complete-operate (not a rollback); `LastApplError` only when the control-object reference matches
- **IEC61850bean SBOw** — forward client → Bean server is a registered expected failure (not a skip)

#### Scalar write

- **`set object`** — explicit scalar MMS write with `--verify`; types never inferred
- **`FC=CO` rejected** — use `control operate` for controllable objects
- **Writable fixture** — `InteropLD/GGIO1.SetInt1.setVal[SP]` (ING CDC)

#### Buffered reports

- `get report` exposes `purge_buf` / `entry_id_value` / `resv_tms` when present
- `subscribe report --type BR` supports `--purge-buf`, `--entry-id`, `--resv-tms` written **before** enable
- Isolated e2e: purge + GI, then resume with EntryID (libiec61850 required; Bean EntryID best-effort)

#### Reverse server interoperability

- External controller/reporter coverage retained (direct, SBO, SBOw; URCB enable → report → disable)
- New reader stacks: `server-reader-libiec61850` / `server-reader-iec61850bean`
- External `*-ied-client` adapters: associate, discovery, ST/MX/CF/DC reads, ST write, dataset, conclude
- Self-server seeds for `Mod.ctlModel` and `Mod.d`

#### Reliability and testing

- Unit coverage for connection fault after select → Cancel cleanup, concurrent direct operate, short endurance
- E2E negatives: mode mismatch, confirmation mismatch, `FC=CO` reject

### Interop pin

Lock file `e2e/testdata/interop.lock.json`:

| Field | Value |
|-------|--------|
| `source_tag` | `v0.1.4` |
| `source_commit` | `803e783616510396b6a7e38d79eb6c140428032f` |
| libiec61850 image | `ghcr.io/otfabric/mms-interop-libiec61850@sha256:9c29847dbd0523002b113a2fd1806cfb523bdd1610ae2e47f53b6156ec15fde7` |
| iec61850bean image | `ghcr.io/otfabric/mms-interop-iec61850bean@sha256:d95a64e2cb801db24ce9836e9dacc1035bf5131056802e241e9de6546861c611` |

Release provenance: [mms-interop v0.1.4](https://github.com/otfabric/iec61850-interop/releases/tag/v0.1.4) / [actions run](https://github.com/otfabric/iec61850-interop/actions/runs/30224434315).

### Scope notes

- HTTP API remains **read/browse/find only** (no control or write over HTTP).
- Standalone `control select` / cross-process SBO, time-activated controls, CDC-aware auto confirm-ref, and complex MMS writes remain out of scope.
- Complex JSON encodings (timestamps, bit/octet strings, arrays, structures) remain deferred — see [docs/AUTOMATION.md](docs/AUTOMATION.md).

### Dependencies

- `github.com/otfabric/go-iec61850` **v1.0.6**
- `github.com/otfabric/go-mms` **v1.0.5**
- Go **1.24+**
- mms-interop adapters **[v0.1.4](https://github.com/otfabric/iec61850-interop/releases/tag/v0.1.4)**

---

## v0.1.0

**Date:** 2026-07-26

### Summary

Automation-safe CLI contracts, black-box e2e against libiec61850 and IEC61850bean, and reverse controller/reporter interoperability against `server start`.

### Highlights

- **Stdout/stderr split** — command results on stdout; connection status and diagnostics on stderr
- **JSON / JSONL contracts** — browse formats remain broad; get/dataset/report use `text|json`; `subscribe report` supports `jsonl` (see [docs/AUTOMATION.md](docs/AUTOMATION.md))
- **IED name** — `--ied-name` / `IEC61850_IED_NAME` for client dial and server SCL selection
- **Black-box e2e** — client → libIEC / Bean, self-smoke, reverse controller/reporter ([docs/INTEROP.md](docs/INTEROP.md))
- **Fixture/image locking** — `e2e/testdata/interop.lock.json` with hashes and digest-pinned adapter images
- **Structured server readiness** — `--ready-json` / `--fixture-id` for automation and Docker-to-host tests

### Scope notes

- Control/write CLI, reverse reader coverage, and BRCB purge/resume follow in **v0.2.0**.
- Complex JSON encodings (timestamps, bit/octet strings, arrays, structures) remain deferred.

### Dependencies

- `github.com/otfabric/go-iec61850` **v1.0.5**
- `github.com/otfabric/go-mms` **v1.0.5**
- Go **1.24+**

---

## v0.0.1

**Date:** 2026-07-26

### Summary

Initial public OT Fabric release of **iec61850ctl**: a pure-Go IEC 61850 MMS CLI and local SCL-driven server on [go-iec61850](https://github.com/otfabric/go-iec61850) v1.0.5 and [go-mms](https://github.com/otfabric/go-mms) v1.0.5.

### Highlights

- Client browse/read for LDs, LNs, DOs, DAs, datasets, reports, files, and journals
- Report subscribe with GI and optional dataset baseline sync
- `tree` (including `--serialize`) and `find` / `find bulk`
- Offline `scl parse` / `scl convert`
- `server start --scl` with optional `--values` seeding; `generate-config` for external `.cfg` export only
- `http` REST front-end for selected list/get/find operations
- MIT license, GitHub Releases, `CGO_ENABLED=0` cross-builds

### Dependencies

- `github.com/otfabric/go-iec61850` **v1.0.5**
- `github.com/otfabric/go-mms` **v1.0.5** (armv7 / 32-bit build fix)
- Go **1.24+**

### Scope

- GOOSE / Sampled Values publishing and sniffing are **out of scope** for this release.
- Home: [github.com/otfabric/iec61850ctl](https://github.com/otfabric/iec61850ctl)

---
