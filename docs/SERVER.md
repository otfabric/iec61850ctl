# IEC 61850 MMS server (iec61850ctl)

## Overview

`iec61850ctl server` runs a pure-Go IEC 61850 MMS server using [go-iec61850](https://github.com/otfabric/go-iec61850) and [go-mms](https://github.com/otfabric/go-mms). There is **no CGO** and **no libiec61850** at runtime.

The primary input is **SCL** (ICD / CID / SCD). Optional serialized JSON from `tree --serialize` can seed leaf values. Generating a libiec61850 `.cfg` is **export-only** for external C tooling.

## Quick start

```sh
# First IED in the file
iec61850ctl server start --scl device.cid --host 0.0.0.0 --port 102

# Explicit IED name
iec61850ctl server start --scl device.cid --ied-name MyIED --port 102
```

Stop with Ctrl+C.

### `server start` flags

| Flag | Description |
|------|-------------|
| `--scl` | Path to SCL/CID/ICD (**required**) |
| `--ied-name` | IED in the SCL (default: first IED that has a server with logical devices) |
| `--values` | Optional serialized IED JSON to seed leaves |
| `--host` | Bind address (default `0.0.0.0`) |
| `--port` / `-p` | MMS port (default `102`; `0` binds an ephemeral port, printed on stderr and in `--ready-json`) |
| `--files-dir` | Directory served read-only over MMS file services (`list files`, `get file`); not recursive, delete/rename are denied |
| `--instance-domain-names` | Name each MMS domain by its LDevice@inst alone (`InteropLD`), as before v0.9.0. Off by default: domains follow IEC 61850-8-1, LDevice@ldName if set, else the IED name followed by the LD inst (`InteropIEDInteropLD`), like other IEC 61850 servers; GoCB, dataset and SVCB references use the same domain. `--values` files keyed by LD inst still apply |
| `--allow-readonly-fc-writes` | Accept client writes to status and measured values (FC `ST`, `MX`, `SG`, `SR`, `OR`, `EX`). Off by default: IEC 61850-7-2 makes them read-only to clients, and the server answers such a write with object-access-denied. For simulators and test fixtures only |
| `--max-connections` | MMS connections served at once (default `5`; `0` or less also means 5), at most `65535`: a larger value is refused at start with exit `2` (since v0.18.0). A connection beyond it is closed at once, before the association. Above 1, one host holds at most one fewer at once, and associates at most 8 (see [Limits](#limits)). Before v0.14.0 the flag was not applied and the server served up to 1024 connections |
| `--ready-json` | After bind, emit one readiness JSON line on **stdout** |
| `--fixture-id` | Fixture revision string included in the readiness event (e.g. `iec61850-v3`) |

### Structured readiness (`--ready-json`)

When `--ready-json` is set, the server writes exactly one JSON line to **stdout** after the listener is bound. The human “listening on …” message always goes to **stderr**.

```json
{"event":"ready","address":"0.0.0.0:1102","fixture":"iec61850-v3","adapter":"iec61850ctl","version":"<build>","ied_name":"InteropIED"}
```

| Field | Meaning |
|-------|---------|
| `event` | Always `ready` |
| `address` | Bind address as `host:port` |
| `fixture` | Present when `--fixture-id` was set |
| `adapter` | Always `iec61850ctl` |
| `version` | Build/version string from the CLI |
| `ied_name` | Selected IED name |

Automation should parse stdout as a single readiness document, then connect clients to the published address. Stop the process with SIGTERM (Ctrl+C); tests force-kill only after a bounded wait.

### Docker-to-host clients

External iec61850-interop adapters often run in Docker and reach a host-bound CLI server:

```sh
iec61850ctl server start \
  --scl e2e/testdata/interop.icd \
  --values e2e/testdata/self-server-values.json \
  --ied-name InteropIED --fixture-id iec61850-v3 \
  --host 0.0.0.0 --port 1102 --ready-json

docker run --rm --add-host=host.docker.internal:host-gateway \
  --entrypoint libiec61850-ied-controller \
  iec61850-interop-libiec61850:local \
  --host host.docker.internal --port 1102 --do SPCSO1 --ctlval 1
```

### Reverse interoperability coverage

Black-box e2e (Phase 3A) drives iec61850-interop **controller** and **reporter** adapters against `server start`:

- Controllers: direct (`SPCSO1`), SBO (`SPCSO2`), SBOw (`SPCSO3`)
- Reporters: URCB data-change (enable → write → report → disable → conclude)

See [INTEROP.md](INTEROP.md). Phase 3B also exercises capability-declared `*-ied-client` adapters for browse/read/write/dataset against `server start`. Forward client control/write against **external** adapter servers (`control operate`, `set object` to `SetInt1.setVal[SP]`) is covered separately on the client matrix (Phase 4).

### Interop control registration

Every `server start` registers handlers for the iec61850-interop controllable objects on **`InteropLD`**:

| DO | ctlModel |
|----|----------|
| `GGIO1.SPCSO1` | direct-with-normal-security |
| `GGIO1.SPCSO2` | sbo-with-normal-security |
| `GGIO1.SPCSO3` | sbo-with-enhanced-security |

Operate updates the matching `stVal` in the value store. Registration is unconditional; for SCLs without those objects the handlers are inert (SBO install may warn). They are required for Phase 3A reverse controller e2e.

## Value seeding from a live device

```sh
iec61850ctl tree --host 192.0.2.10 --serialize --include all --output device.json
iec61850ctl server start --scl device.cid --values device.json --port 102
```

- **SCL** defines the model structure (`NewServerModelFromSCL`).
- **JSON** best-effort seeds `ValueStore` keys of the form `LD/LN$FC$path`. A leaf whose UTC time has milliseconds outside 0..65535 or a time quality outside 0..255, or whose bit string number is outside 0..65535, refuses the whole file: `server start` exits 3 before it listens.

### Serialized JSON shape

Produced by `tree --serialize`. Field names are **PascalCase** (Go `encoding/json` defaults on `domain.IED` — there are no snake_case tags):

```json
{
  "Meta": {
    "SourceHost": "192.0.2.10",
    "SourcePort": 102,
    "SerializedAt": "2026-07-26T12:00:00Z",
    "Generator": "iec61850ctl tree --serialize"
  },
  "LogicalDevices": [],
  "Leaves": [
    {
      "Ref": "InteropLD/GGIO1.SPS1.stVal",
      "FC": "ST",
      "Type": "BOOL",
      "Value": { "Raw": false, "Type": "BOOL" }
    }
  ]
}
```

`server start --values` expects this shape (see `e2e/testdata/self-server-values.json`). Use `--include data_sets,report_control_blocks` or `--include all` to attach optional sections on serialize. Use `--path` to limit traversal and `--output` to write a file.

## Export-only: `.cfg` for external libiec61850

`server generate-config` writes a text `.cfg` suitable for the **C** libiec61850 server. **iec61850ctl does not load or run `.cfg` files.**

```sh
iec61850ctl tree --host 192.0.2.10 --serialize --output device.json
iec61850ctl server generate-config --input device.json --output server.cfg --name ""
```

| Flag | Description |
|------|-------------|
| `--input` / `-i` | Serialized IED JSON (**required**) |
| `--output` / `-o` | Output `.cfg` path (**required**) |
| `--name` | MODEL name (empty = LD name only as MMS domain) |

## Data flow

```mermaid
flowchart LR
  subgraph primary [Primary]
    SCL[SCL CID ICD SCD]
    Start["server start --scl"]
    MMS[MMS server]
    SCL --> Start --> MMS
  end
  subgraph seed [Optional seed]
    IED[Live IED]
    Tree["tree --serialize"]
    JSON[device.json]
    IED --> Tree --> JSON
    JSON -->|"--values"| Start
  end
  subgraph export [Export only]
    JSON2[device.json]
    Gen["server generate-config"]
    CFG[.cfg]
    Ext[External libiec61850]
    JSON2 --> Gen --> CFG --> Ext
  end
```

## GOOSE and Sampled Values control blocks

The server exposes the SCL's GSEControl and SampledValueControl blocks over
MMS (`LLN0$GO$<name>`, `LLN0$MS$<name>`), so `goose gocb get` and `sv svcb
get` work against it. It does **not** publish GOOSE or SV on a network
interface: writing GoEna or SvEna is accepted, but the block reads back
disabled and no frames are sent, so `gocb set --enable` / `svcb set --enable`
exit `12`. To put frames on the wire, use `goose
publish` or `sv publish` (see [GOOSE.md](GOOSE.md) and [SV.md](SV.md)).

## Limits

`server start` uses the defaults of go-iec61850 and go-mms; only the number of connections is set by a flag (`--max-connections`, default 5).

- A client write of a non-zero IntgPd below 100 ms to a BRCB, URCB or LCB is answered with object-value-invalid. IntgPd 0 is accepted; the periods in the SCL file are not checked.
- An SCL file larger than 1 GiB, nested deeper than 1024 elements, with more than 64 type references on one path (DOType, SDO DOType, DAType) or with more than 33,554,432 expanded DO, SDO, DA and BDA instances is refused at start.
- NumOfSG, LActTm and ResvTms of an SGCB are read-only: a write gets object-access-denied.
- One client address (an IPv6 client: its /64) holds at most 8 associations and 24 connections at once, and with `--max-connections` above 1 always fewer of each than `--max-connections` (go-mms `MaxAssociationsPerSource`, since v0.17.0; go-iec61850 v1.38.0 for connections, since v0.20.0): with the default of 5, one host associates 4 clients at once and its fifth connection is closed at once, before the association, while a client from another address is still served. Before v0.20.0 the fifth was refused with AARE rejected-transient, and connections that do not associate could take every place. With `--max-connections` of 10 or more, the ninth association of a host is refused with AARE rejected-transient. To serve N clients from one host at once, set `--max-connections` to N+1 (N up to 8). The server is a test IED, and the share stays at go-mms's default.
- go-mms bounds each association: 32 open files, 256 named variable lists (4,096 per server, 1,000 members each), and a write to a client that stops reading ends its association after 10 s.

## Requirements

- Build: Go **1.26+**, `CGO_ENABLED=0`
- Runtime: no native IEC 61850 libraries
- Binding privileged ports (e.g. 102) may require elevated privileges on some OS setups

See also [PROTOCOL.md](PROTOCOL.md) and [../README.md](../README.md).
