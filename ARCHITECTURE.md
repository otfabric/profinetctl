# Architecture

profinetctl is a command-line front end of [go-profinet](https://github.com/otfabric/go-profinet). Protocol behaviour (DCP, LLDP, DCE/RPC, the AR state machine, the cyclic exchange, GSDML) is go-profinet's; profinetctl owns the command line, flags, output and exit codes (AGENTS.md, hard rule 5).

## Layers

The import graph (`go list -f '{{.ImportPath}}: {{.Imports}}' ./...`):

```
main.go ──► cmd ──► internal/runner ──► internal/errs
             │                     └──► internal/format
             ├──► internal/errs, internal/format, internal/cli, internal/buildinfo
             ├──► go-profinet (controller, dcp, lldp, rpc, pnio, model, gsdml, mrp, pcap, l2, l2/osport, ethernet)
             └──► spf13/cobra, spf13/pflag
```

| Package | Role |
|---|---|
| `main` (main.go) | Sets the build metadata injected by `-ldflags` and exits with the code of `cmd.Execute`. |
| `cmd` | The command tree (Cobra), flag validation, target selection, the calls into go-profinet and the result types. `Run(ctx, backend, args, stdout, stderr)` is the whole program without the process; `Execute` adds the OS backend and the signal context. |
| `internal/errs` | Typed errors: a `Kind`, which selects the exit code, and a stable `code` for scripts ([docs/exitcodes.md](docs/exitcodes.md)). |
| `internal/runner` | The invocation (output format, success exit code) carried in the context; `Write` renders a result and records a partial exit (7); `RenderFatal` renders a fatal error once, as an `error:` line or a JSON `error` object, and returns its exit code. |
| `internal/format` | Text, table and JSON rendering, the JSON Lines `StreamWriter` of the streaming commands, and `SafeText`/`SafeCell`, which escape control characters from devices before they reach a terminal. |
| `internal/cli` | Cobra helpers: enum flag completion, required-flag and unknown-command handling. |
| `internal/buildinfo` | What `profinetctl version` prints: version, tag, commit and build date (set from main), and the OT Fabric modules of the build (go-profinet) from the Go build information. |

go-profinet errors become typed errors in one place, `classify` (cmd/common.go); a command returns only typed errors (AGENTS.md, hard rule 7).

## Backends

`cmd.Backend` (cmd/backend.go) opens an interface as a `Link`: a go-profinet Layer 2 mux and the UDP sockets for DCE/RPC.

| Backend | Where | Layer 2 | UDP |
|---|---|---|---|
| `osBackend` | the binary | go-profinet `l2/osport`: AF_PACKET (Linux), BPF (macOS), Npcap (Windows) | the host's stack |
| the test network | `cmd` tests (cmd/harness_test.go) | go-profinet `vnet`, a virtual Ethernet network with go-profinet IO-Devices | go-profinet's user-space stack on the virtual network |

`--pcap` wraps the port before the mux reads from it (`tappedPort`), so the capture holds every frame sent and received on the link.

## Goroutines and ownership

profinetctl starts goroutines in three places; everything else runs on the goroutine of the command or inside go-profinet, which owns its own workers and ends them at `Close`.

| Goroutine | Started by | Ends when | Bounded by |
|---|---|---|---|
| The capture writer (`pcapTap.run`) | `pcapTap.start`, when `--pcap` opens a link | `pcapTap.stop` (from `endCapture`, at the end of the command) closes its stop channel; it writes what is queued and returns. If the file does not keep up, `stop` waits at most `captureDrainTimeout` (2 s), then abandons the rest and reports the frames not captured | a queue of `captureQueue` (4096) frames; a frame that finds it full is dropped and counted, so the l2 reader and the cyclic sender never wait for the file |
| The PDRealData reads of `topology` | `topology`, one per device with an address | the read returns; each read has `--timeout`, all reads together end with the read phase; the command waits for them all (`sync.WaitGroup`) before it returns | a semaphore limits the reads that run at once |
| The signal watcher | `signalContext` (cmd/root.go), once per process in `Execute` | the context ends (first SIGINT or SIGTERM, or the stop function); it restores the default signal action so that a second signal ends the process | one per process |

The tests of the `cmd` package check that none of them outlives a test (cmd/leakcheck_test.go, [TESTING.md](TESTING.md#goroutine-leaks)).

## Output and exit codes

Every result type renders as text, as a table and as JSON (snake_case fields, [docs/json-output.md](docs/json-output.md)). A command writes its result once, through `runner.Write`; the streaming commands (`connect`, `alarms`, `io monitor`, `hello listen`) write one record at a time. A fatal error is rendered once by `runner.RenderFatal`. Exit codes and JSON fields are a public contract (AGENTS.md, hard rule 1).

## Commands that change a device

`name set`, `ip set`, `signal`, `reset`, `record write`, `im write`, `disconnect` and the commands that establish an AR validate every flag before anything is sent; `reset` requires `--confirm` with the station name. The allow-list flags (`--allow-*`) are handed to go-profinet, which refuses a request before it is sent ([docs/exitcodes.md](docs/exitcodes.md), exit code 12).
