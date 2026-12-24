# Testing

Every command runs in process against go-profinet IO-Devices on a virtual Ethernet network, so the unit tier needs neither privileges nor hardware. The built binary is tested on its own (e2e) and against independent PROFINET implementations in Docker (smoke and interop).

## Tiers

| Tier | Command | Where | Prerequisites |
|---|---|---|---|
| Unit and integration | `make test` | `cmd/*_test.go`, `internal/*/*_test.go`, `main_test.go` | none |
| Coverage | `make coverage`, `make coverage-pkg-check` | the tests above, whole-module profile | none |
| Fuzz | `make fuzz` (`FUZZTIME`, default 10s) | `cmd/fuzz_test.go` | none |
| End to end | `make e2e` | `e2e/` (build tag `e2e`) | none; the interrupt cases need an interface (below) |
| Smoke against p-net | `make pnet-smoke` | `scripts/pnet-smoke.sh` | Docker, python3, the image `profinet-interop-pnet:dev` |
| Interop | `make interop` | `interop/` (build tag `interop`) | Docker, the images `profinet-interop-pnet:dev` and `profinet-interop-pnio-rs:dev` |
| Everything CI's checks run locally | `make check` | | staticcheck, golangci-lint, govulncheck on PATH |

### Unit and integration

`cmd/harness_test.go` builds a go-profinet `vnet` network with go-profinet IO-Devices on it (`newTestNet`, `n.device`) and runs `cmd.Run` with the arguments a user would type, checking stdout, stderr and the exit code. The tests run with the race detector (`make test`).

A test that opens an AR runs on the fake clock of `testing/synctest` (`synctest.Test(t, testConnect)`). Controller and device send a frame every few milliseconds and end the AR when none arrives within the data hold time (200 ms in the tests), so on the real clock a test process that the machine does not run for that long loses the AR, as a real controller would: the nightly stress job failed on that on 2026-12-18, 2026-12-19 and 2026-12-23. The virtual network, both protocol stacks and the commands are in memory, so in a synctest bubble time passes only when all of them wait, and the timing assertions do not depend on the load. `TestCyclicPathIndependentOfCapture` stays on the real clock: its capture writer blocks in a FIFO, where a fake clock stands still. e2e and interop run the binary on the real clock.

### End to end

`make e2e` builds `bin/profinetctl` and runs `e2e/` against it (`PROFINETCTL_E2E_BIN`). The cases that interrupt a listening command need an interface the binary can open, named by `PROFINETCTL_E2E_INTERFACE`; without it they are skipped. CI creates a veth pair and runs `make e2e E2E_SETCAP=1`, which gives the binary `CAP_NET_RAW` and `CAP_NET_ADMIN`.

### Smoke against p-net

`make pnet-smoke` (scripts/pnet-smoke.sh) runs the DCP, record, I&M, diagnosis, topology, AR and DCP Set commands of the built binary against rt-labs p-net on a Docker bridge network, and the `--api` commands against go-profinet's interop device (otfnode, not an independent implementation). Build the image with the `image-pnet` target of a [profinet-interop](https://github.com/otfabric/profinet-interop) checkout; `PROFINET_INTEROP_PNET_IMAGE` names another. CI builds it at the release that `PNET_SMOKE_INTEROP_REF` in `.github/workflows/ci.yml` pins.

### Interop

`make interop` runs `interop/` (build tag `interop`): it builds profinetctl for Linux into a temporary directory, starts each independent IO-Device in a container on its own Docker bridge network, and runs the binary in another container, one command per container, checking the exit code that [docs/exitcodes.md](docs/exitcodes.md) gives and the JSON result.

| Peer | Image (default) | Scenarios |
|---|---|---|
| rt-labs p-net | `profinet-interop-pnet:dev` | discover, identify, I&M read, record read (PDRealData), signal, device info, diagnostics, an AR with `connect`, name set and back |
| pnio-rs | `profinet-interop-pnio-rs:dev` | discover, identify, I&M read, record read (PDRealData), signal, device info as a partial result (exit 7: pnio-rs answers neither APIData nor RealIdentificationData), diagnostics refused (exit 6: pnio-rs has no diagnosis records), name set and back |

Build the images with the `image-pnet` and `image-pnio-rs` targets of a profinet-interop checkout. They are local builds: p-net's GPL image is not published, and neither is pnio-rs's, so they cannot be pinned by a registry digest. The tool container that runs profinetctl is pinned by digest. Variables:

| Variable | Effect |
|---|---|
| `PROFINETCTL_REQUIRE_INTEROP=1` | a missing Docker or image fails the test instead of skipping it (CI sets it) |
| `PROFINETCTL_INTEROP_PNET_IMAGE`, `PROFINETCTL_INTEROP_PNIO_RS_IMAGE` | other peer images |
| `PROFINETCTL_INTEROP_TOOL_IMAGE` | another image to run profinetctl in |
| `PROFINETCTL_INTEROP_RESULTS=<dir>` | writes `<dir>/results.json` in the otfabric interop-result-v1 format; each peer image is named by its local image ID |
| `PROFINETCTL_INTEROP_REF` | the profinet-interop release the images were built from, recorded in results.json |

CI's `interop` job (`.github/workflows/ci.yml`) builds both images at the profinet-interop release it pins, runs `make interop` with `PROFINETCTL_REQUIRE_INTEROP=1`, lists the outcomes in the job summary and uploads results.json.

## Coverage

`make coverage` runs the tests with `-coverpkg=./...` and fails below `COVERAGE_MIN` (90 %) of the whole module; `make coverage-pkg-check` fails when a package is below `COVER_PKG_MIN` (85 %). CI gates the same total (`coverage-min` in ci.yml) and the per-package floor. The `e2e` and `interop` packages have no statements outside their build-tagged test files, so they add nothing to the profile; nothing else is excluded.

## Goroutine leaks

The `cmd` package starts goroutines in three places (ARCHITECTURE.md, "Goroutines and ownership"). `TestMain` (cmd/harness_test.go) runs the tests through `runCheckingGoroutines` (cmd/leakcheck_test.go): after the last test it compares the goroutine stacks with those before the first, waits up to five seconds for new ones to end, and fails with the stacks of those that do not. The tests that start one of these goroutines directly and are not parallel also check per test (`checkGoroutines`). `TestLeakCheckNamesALeakedGoroutine` shows that the check finds a goroutine left running and names it. The goroutines that the runtime and `os/signal` keep for the life of the process are not counted.

## Fuzzing

`make fuzz` discovers every `Fuzz*` target of the module and runs each for `FUZZTIME`; CI runs them for 10 s. A failing input is written to `testdata/fuzz/<target>/` of the package; commit it with the fix, and `go test` runs it from then on as a regression case.

## Extended tier

`.github/workflows/extended.yml` runs nightly and by hand: every fuzz target for 10 minutes on Go 1.27 (on Go 1.26 up to 1.26.11 the end of `-fuzztime` can fail a target with "context deadline exceeded" and no failing input, go.dev/issue/75804), and the tests ten times with the race detector, which repeats the goroutine leak check as often.

## CI

Pull requests run `ci.yml` (unit tests on Go 1.26 and 1.27, coverage, fuzz for 10 s, govulncheck, the per-package floor, release-notes format, e2e, the p-net smoke test, interop, the 32-bit typecheck and the release builds) unless the change is documentation only, and `docs.yml` (docsync, otfabric-policy) always ([CONTRIBUTING.md](CONTRIBUTING.md#when-ci-runs)).
