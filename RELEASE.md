# Releasing profinetctl

Releases are cut by the **Release** workflow (`.github/workflows/release.yml`, the shared `otfabric/.github` `go-binary-release.yml@v3.10.0`): run it from the Actions tab with the version bump (`patch`, `minor`, `major`). It tags the version, builds the binaries for Linux (x86-64, ARM64, ARMv7), macOS (x86-64, ARM64) and Windows (x86-64, ARM64) with the version, tag, commit and build date in `profinetctl version`, and publishes them with SHA-256 checksums.

## go-profinet

profinetctl requires a released go-profinet version (go.mod). When a release needs a newer go-profinet, release go-profinet first, then `GOWORK=off go get github.com/otfabric/go-profinet@vX.Y.Z && GOWORK=off go mod tidy`.

## Notes

The notes of a version are the body of its GitHub release: the Release
workflow (the shared `go-binary-release.yml`) takes everything after the
heading `## vX.Y.Z` up to the next line that is exactly `---`. One section
per version, newest first, the heading exactly `## vX.Y.Z`, each section
ending with a `---` line and no `---` line inside a section
(`make release-notes-check`).

## Checklist

- `make check` passes locally (it includes `make release-notes-check`); CI is green.
- [docs/exitcodes.md](docs/exitcodes.md) and [docs/json-output.md](docs/json-output.md) describe any change of exit codes or JSON fields; a breaking change is called out in the release notes.
- `SECURITY.md` lists the supported versions.

---

## v0.25.2

**Date:** 2027-01-01
**Previous release:** v0.25.1

Built on go-profinet v0.35.3 (was v0.35.2). No change to the commands,
flags, exit codes or JSON output of profinetctl.

### Notes

- go-profinet v0.35.3 has no change in behaviour: it corrects tests that a
  stalled machine could fail, and a description in its documentation.

---

## v0.25.1

**Date:** 2027-01-01
**Previous release:** v0.25.0

Built on go-profinet v0.35.2 (was v0.35.1). No change to the commands,
flags, exit codes or JSON output of profinetctl.

### Changes

- go-profinet v0.35.2: one source address gets at most 8 of the 32 RPC
  answers that are sent at a time, so a peer that cannot be reached leaves
  room for the others, and corrections in the device for writes after another
  controller took a submodule. Its notes have the list.

---

## v0.25.0

**Date:** 2027-01-01
**Previous release:** v0.24.10

Built on go-profinet v0.35.1 (was v0.35.0).

### Breaking

- An empty value of an `--allow-*` flag (`--allow-dcp-block ""`,
  `--allow-operation "read,"`), and in an `--allow-list-file` an empty list
  or a field given twice, are refused with exit code 3. Before, they counted
  as not given. A script that passes a shell variable that may be empty
  leaves the flag out in that case.
- A number (record indexes, slots, subslots, ident numbers, in flags and in
  the file) is decimal, or hexadecimal with `0x`: `010` is 10. Before, a
  leading zero made it octal.

### Changes

- JSON output escapes DEL and the C1 control characters (`U+007F` to
  `U+009F`) of a device's text, as it did the others. The decoded strings
  are the same.
- go-profinet v0.35.1: limits on the work and memory for a GSDML file, a
  request that found no room at a raw socket is sent again, and corrections
  for devices with several controllers and for a Connect right after a Release. Its notes have the list.

---

## v0.24.10

**Date:** 2026-12-31
**Previous release:** v0.24.9

Built on go-profinet v0.35.0 (was v0.34.2). No change to the commands,
flags, exit codes or JSON output of profinetctl.

### Changes

- go-profinet v0.35.0: an input frame still being handled when the AR
  ended can no longer make the inputs' IOPS good again.

### Tests

- The tests that open an AR run on a fake clock (since #73), so a stalled
  test process no longer loses the AR.

### Notes

- go-profinet v0.35.0 also adds API that profinetctl does not use: the
  application's RUN or STOP (`SetRun`), the controller's status at the
  device (`OutputStatus`), and callbacks for changed cyclic data
  (`OnInput`, `OnOutput`).

---

## v0.24.9

**Date:** 2026-12-14
**Previous release:** v0.24.8

Built on go-profinet v0.34.2 (was v0.34.1). No change to the commands,
flags, exit codes or JSON output of profinetctl.

### Notes

- go-profinet v0.34.2 has no library change: it records interop evidence
  against profinet-interop v0.20.4 (pnio-rs v0.2.1) and fixes two of its
  own tests.

---

## v0.24.8

**Date:** 2026-12-14
**Previous release:** v0.24.7

Built on go-profinet v0.34.1 (was v0.34.0). No change to the commands,
flags, exit codes or JSON output of profinetctl.

### Notes

- go-profinet v0.34.1 has no library change: it runs its device tests in
  parallel so that the race run fits CI's time limit.

---

## v0.24.7

**Date:** 2026-12-13
**Previous release:** v0.24.6

Built on go-profinet v0.34.0 (was v0.33.2). No change to the commands,
flags, exit codes or JSON output of profinetctl.

### Changes

- go-profinet v0.34.0: closing a controller at the end of a command takes
  at most its `CloseTimeout` plus one second, the Release of an AR
  included, where it could take about `CloseTimeout` plus the RPC timeout
  when a device did not answer the Release.
- go-profinet v0.34.0: the allow-list's refusal callback, which records
  the target in a refusal's JSON error, is bounded by the refused call's
  context.
- Repository on otfabric/engineering policy 1.11 (since #69): a goroutine
  leak check for the command tests, an interop suite against p-net and
  pnio-rs (`make interop`), a nightly fuzz and race workflow, TESTING.md,
  LIMITATIONS.md and ARCHITECTURE.md.

---

## v0.24.6

**Date:** 2026-12-13
**Previous release:** v0.24.5

Built on go-profinet v0.33.2 (was v0.33.1). No change to the commands,
flags, exit codes or JSON output of profinetctl.

### Fixes

- go-profinet v0.33.2: on Linux, the AF_PACKET backend completes the UDP or
  TCP checksum of an IPv4 frame that the kernel hands over with it left to
  checksum offload (a frame sent by the same host, or through a veth such
  as a container's interface). The user-space IP stack used to drop those
  datagrams as bad checksums, so RPC from a peer in another container on
  the same host failed.

---

## v0.24.5

**Date:** 2026-12-09
**Previous release:** v0.24.4

Built on go-profinet v0.33.1 (was v0.33.0). No change to the commands,
flags, exit codes or JSON output of profinetctl.

### Notes

- go-profinet v0.33.1 has no library change: it records newer interop
  evidence (profinet-interop v0.20.1) and fixes one of its own tests.

---

## v0.24.4

**Date:** 2026-12-08
**Previous release:** v0.24.3

Built on go-profinet v0.33.0 (was v0.32.0). No change to the commands,
flags, exit codes or JSON output of profinetctl.

### Notes

- go-profinet v0.33.0's IO-Device serves RecordOutputDataObjectElement
  (0x8029). profinetctl runs no device; `record read` of index 0x8029
  against a go-profinet v0.33.0 device now returns the record instead of
  "invalid index".
- The rest of v0.33.0 is tests and a test-only hook of the controller;
  its release notes list every change.

---

## v0.24.3

**Date:** 2026-12-08
**Previous release:** v0.24.2

Built on go-profinet v0.32.0 (was v0.31.0). No change to the commands,
flags, exit codes or JSON output of profinetctl.

### Changed behaviour (from go-profinet)

- **`ar`**: the input data hold time starts with the device's first valid
  input frame, not at the ApplicationReady. Until that frame arrives,
  `--activity-timeout` (default 10 s) bounds the wait. A device that
  starts its inputs late no longer has its AR aborted after one data hold
  time; one that sends none fails after the activity timeout ("no valid
  input frame within the activity timeout") instead.
- **`ar`**: primary input frames without DataValid no longer reload the
  data hold time. A device that sends only such frames ends the AR as if
  it had sent none.
- go-profinet issue #148 has the background; its v0.32.0 release notes
  list every change.

### Tests

- `TestStationAnswersWithAnotherName` gives the device it expects to find
  2 s to answer instead of 300 ms. Under -race, with the package's tests
  in parallel, CI missed the answer once.

---

## v0.24.2

**Date:** 2026-12-05
**Previous release:** v0.24.1

Built on go-profinet v0.31.0 (was v0.29.1). No change to the commands,
flags, exit codes or JSON output of profinetctl.

### Security

- go-profinet v0.29.1, which profinetctl v0.24.1 is built on (and earlier
  releases on earlier versions), is affected by
  **GHSA-rwx4-pp2h-w4vh**, **GHSA-wh99-6cmr-x383**,
  **GHSA-pr38-2j54-f5v6**, **GHSA-jvr3-5vf5-57p5**,
  **GHSA-q9g6-pq8p-3gxj** and **GHSA-vf77-gf4j-r3mq**; go-profinet
  v0.30.0 and later close them. profinetctl v0.24.2 is built on v0.31.0.

### Changed

- **Controller notifications**: go-profinet v0.30.0 calls the
  controller's `OnState` and `OnAlarm` after the event, on a goroutine of
  its own, through a bounded queue. profinetctl's callbacks only queue the
  event for the stream without waiting (and report what they drop as
  `events-dropped`, as before), so the library's queue empties as fast as
  it fills; the stream's events and their order are unchanged.
- **Log output**: go-profinet v0.30.0 delivers its log entries on a
  goroutine of its own. With `--debug`, a library line on stderr may
  appear slightly after the event it describes; stdout is unchanged.
- **DCP Set**: a device built on go-profinet v0.30.0 or later answers a
  Set that arrives while another tool's Set runs with "resource error".
  profinetctl reports it as any refused block (`dcp_block_error`).
- profinetctl's LLDP listener (no `Local`, no transmission) and its use
  of `rt` (none) are not affected by the v0.31.0 changes to `lldp.Agent`
  and `rt.Provider`.

### Breaking

None.

### Tests

- No test changes: the suite passes against go-profinet v0.31.0
  unchanged.

---

## v0.24.1

**Date:** 2026-12-04
**Previous release:** v0.24.0

Built on go-profinet v0.29.1 (was v0.28.1). No change to the commands,
flags, exit codes or JSON output of profinetctl.

### Security

- **GHSA-7w7j-j8rx-54xp**: go-profinet v0.28.1, which profinetctl
  v0.24.0 is built on (and earlier releases on earlier versions), is
  affected; go-profinet v0.28.2 and later close it. profinetctl v0.24.1
  is built on v0.29.1.

### Changed

- **`connect --reparam` refused by the allow-list**: go-profinet v0.29.1
  asks the allow-list about every step of a re-parameterization, and
  reports a refusal, before it waits for another re-parameterization of
  the device. profinetctl reports the refusal as before: a
  `reparameterized` event with the error (`not allowed`), nothing of the
  re-parameterization is sent, and the AR runs on. profinetctl does not
  re-parameterize from a refusal, so nothing else changes.

### Breaking

None.

### Tests

- `TestAllowListRefusesTheReparameterization`: a `--reparam` that the
  allow-list refuses (no `prm-begin`) is a `reparameterized` event with the
  refusal, the device keeps the value of `--param` and the AR runs on
  without an abort; one it allows is written.

---

## v0.24.0

**Date:** 2026-12-04
**Previous release:** v0.23.1

`--pcap` writes the capture on a goroutine of its own, so that a capture
file that does not keep up no longer holds up the exchange with the
devices; AR events that do not fit in their queue are counted. Built on
go-profinet v0.28.1, as before.

### Breaking

- **`--pcap` drops frames that the file does not take in time.** Up to
  4096 frames wait for the capture file; a frame beyond that is not
  captured. Before, every frame was written on the goroutine that received
  or sent it, the cyclic output of an AR included, under a lock shared by
  all of them: a FIFO whose reader (a live Wireshark) fell behind stopped
  the reception of every frame on the interface and every sender, the
  device's watchdog expired and the AR was aborted, and the command did
  not end until the FIFO was read. Now the frames not captured are named
  at the end, `warning: pcap file <file> is incomplete: <n> frames not
  captured: the file did not keep up`, after the first write error if
  there was one. When the interface closes, profinetctl waits at most 2 s
  for the frames still waiting. The file holds whole frames only and stays
  a valid pcap file.

### Added

- `connect`, `alarms`: an `events-dropped` event (`dropped`, the count;
  text: `<time> events-dropped <n> events did not fit in the queue`) comes
  before the next record when AR events (`state`, `alarm`, `module-diff`,
  `reparameterized`) did not fit in the queue of 256 that waits for the
  output. Before, they were dropped without a trace.

### Tests

- `TestCyclicPathIndependentOfCapture`: `connect --pcap` to a FIFO whose
  reader reads nothing; the AR runs to the end with its inputs and no
  watchdog expiry, the command ends, stderr names the frames not captured,
  and the reader gets a pcap header and whole records only. Against
  v0.23.1 it fails: `connect` does not end while the FIFO takes nothing.
  `TestPcapTapDropsAndBoundsStop`, `TestARStreamReportsDroppedEvents`.

---

## v0.23.1

**Date:** 2026-12-01
**Previous release:** v0.23.0

Built on go-profinet v0.28.1 (was v0.28.0). No change to the commands,
flags, exit codes or JSON output of profinetctl.

What go-profinet v0.28.1 means for profinetctl:

- **Fixed in go-profinet's DCP responder, which profinetctl does not
  run**: a device built on go-profinet v0.28.0 that refused a DCP
  Control/Start while RejectDCPsetRequests was in force still opened a
  Set transaction for the requester for 3 s, and a refused Control/Stop
  closed the requester's transaction. Against such a device under an AR
  that set the bit, a refused `name set`, `ip set` or `reset` of
  profinetctl (exit 6, `dcp_block_error`) could make the device answer
  another tool's `signal` and, for up to 3 s after the AR ended, its
  Sets with "resource error". A device on v0.28.1 opens or closes a
  transaction only for a bracket it answered without error. profinetctl
  sends the same requests as before.
- go-profinet v0.28.1 states that v0.28.0 implements two Security Class
  1 capabilities (RejectDCPsetRequests and the CIM SNMP records), not
  Security Class 1.

---

## v0.23.0

**Date:** 2026-12-01
**Previous release:** v0.22.3

profinetctl exposes go-profinet's allow-list (engineering policy 1.7,
SEC-R02): what profinetctl may send, checked before anything is sent.
Still built on go-profinet v0.28.0. Without the new flags nothing
changes: there is no allow-list, and the commands send what they sent
before.

### Added

- **Allow-list flags** (global): `--allow-operation` (go-profinet's
  operation classes `connect`, `read`, `read-implicit`, `write`,
  `prm-begin`, `prm-end`, `other-control`, `dcp-set`; repeatable),
  `--allow-read-index` and `--allow-write-index` (record index ranges
  `FIRST-LAST`), `--allow-dcp-block` (DCP Set blocks such as
  `Device/NameOfStation`), `--allow-list-file` (the same as a JSON file)
  and `--allow-nothing`. They set `controller.Allowlist` on the
  controller of the AR commands and on the record clients, and the
  `dcp.SetAllowlist` go-profinet's controller derives from it on the DCP
  requester of `name set`, `ip set`, `signal` and `reset`. DCP Identify
  and Get, LLDP, Release and what belongs to an established AR are not
  covered (go-profinet SECURITY.md, "What a controller may send"); the
  README's "Allow-list" section lists what each command needs.
- **An empty allow-list allows nothing**, as in go-profinet, and only
  `--allow-nothing` gives one: an `--allow-list-file` without operations
  is refused (exit 3), and so is an index range or a DCP block whose
  operation the list does not allow (exit 2 with the flags, 3 in a file).

### Exit codes and JSON output

- **New exit code `12`** (kind and code `policy_denied`): the allow-list
  refused a request; nothing of it was sent, and an AR command attempted
  no AR. The JSON error object adds `"reason": "policy_denied"`,
  `operation`, `record` (`api`, `slot`, `subslot`, `index`) or `block`,
  and `target` (`station`, `mac`, `ip`). A command whose result has
  several parts (`device info`, `status`, I&M1–4 of `im read`,
  `topology`, `topology check`) reports a refused part as a part that
  failed (exit 7). The other codes are unchanged (docs/exitcodes.md,
  docs/json-output.md).
- A malformed allow-list flag or file is invalid input (exit 3:
  `invalid_input`, `input_file_open_failed`); a combination the flags
  exclude is a usage error (exit 2: `invalid_flag_combination`).

---

## v0.22.3

**Date:** 2026-11-30
**Previous release:** v0.22.2

Built on go-profinet v0.28.0 (was v0.27.0). No change to the commands,
flags, exit codes or JSON output of profinetctl.

What go-profinet v0.28.0 means for profinetctl:

- **Connect does not set RejectDCPsetRequests**: go-profinet's
  controller can now ask a device to refuse DCP Set requests while the
  AR runs (`controller.DeviceConfig.RejectDCPSet`, ARProperties bit 27).
  profinetctl does not set it, so `connect` and the other AR commands
  send the same Connect as before, and a device under an AR of
  profinetctl still accepts `name set`, `ip set` and `reset`.
- **A device under another controller's AR may refuse a Set**: a
  go-profinet device now honours the bit, as p-net already did. While a
  controller that set it holds an AR with the device, `name set`,
  `ip set` and `reset` are refused with the DCP block error "SET not
  possible by local reasons" (exit 6, `dcp_block_error`), as for any
  other device that refuses a Set; `signal` is still answered. A device
  under a controller that does not set the bit behaves as before.
- **New in the library, not exposed by profinetctl**: the CIM SNMP
  records (CIMSNMPAdjust 0x8200, CIMSNMPReal 0x8201) and their codecs,
  `dcp.SetGuard` and `snmp.Agent.SetCommunities`. `record read` and
  `record write` reach those records by index on a device that serves
  them, as any other record.

---

## v0.22.2

**Date:** 2026-11-30
**Previous release:** v0.22.1

Built on go-profinet v0.27.0 (was v0.26.0). No change to the commands,
flags, exit codes or JSON output of profinetctl.

What go-profinet v0.27.0 means for profinetctl:

- **`--debug` output**: the go-profinet entries that belong to a request
  are now a constant message with fields. Of those profinetctl can
  print, `discover` and `identify` log a dropped Identify response as
  `msg="dcp: identify response dropped" source=… error=…`, and the AR
  commands log a re-parameterization (`--reparam`) as
  `msg="controller: re-parameterized" station=… parameters=…`; before,
  each was one formatted sentence. A script that parses `--debug`
  stderr must match the new messages. stdout and the exit codes are
  unchanged.
- **New in the library, not exposed by profinetctl**: an opt-in
  allow-list of what a controller or a record client sends
  (`controller.Config.Allowed`, `controller.RecordClientOptions.Allowed`:
  operation classes, record index ranges for reads and writes, DCP Set
  blocks) and its DCP counterpart (`dcp.ClientOptions.Allowed`).
  profinetctl sends only what its command line asks for and sets no
  allow-list, so nothing it sends is refused.
- `rpc.Server` answers a handler that panics with a FAULT instead of
  ending the process; profinetctl runs no RPC server, so this does not
  affect it.

---

## v0.22.1

**Date:** 2026-11-30
**Previous release:** v0.22.0

Built on go-profinet v0.26.0 (was v0.24.0). No change to the commands,
flags, exit codes or JSON output of profinetctl.

What the go-profinet releases in between mean for profinetctl:

- **Callbacks of the controller are guarded** (v0.26.0): the controller
  runs its `OnState` and `OnAlarm` callbacks, which profinetctl uses to
  print the events of `connect` and the other AR commands, on a
  goroutine of their own. A callback that panics is logged at Warn and
  the AR goes on; before, it ended the process.
- **Alarm sequence numbers** (v0.25.0, `alarm.Endpoint`): a DATA PDU
  whose first transmission failed or whose send was cancelled no longer
  uses up its sequence number, a pending PDU keeps its own copy of the
  payload, and after a DATA PDU timed out the endpoint sends no further
  DATA PDU (the AR is to be aborted).
- **RPC fragments in mixed byte order are refused** (v0.25.0): a
  fragmented call or answer whose fragments differ in DRep byte order is
  malformed; before, the body was read in the last fragment's order.
- **Decoded LLDP**: the PROFINET MRP port status TLV is now decoded by
  go-profinet (v0.25.0); `lldp` shows the same fields as before.
- Against go-profinet IO-Devices (v0.25.0): their LLDP TTL is 21 s (was
  20 s), which `lldp` shows; written MRP timers of the 200 and 500 ms
  profiles are applied and other timers refused; a controller that
  reconnects with a new IOCAR writes its port checks again; a repeated
  identical diagnosis no longer raises a second alarm, and the
  AlarmSpecifier of a maintenance diagnosis no longer advertises a fault.
- Policy 1.7 (v0.26.0) added device-side decision points
  (`device.Config.Authorize`, `dcp.Policy.Authorize`) and typed events;
  a go-profinet IO-Device that uses them may refuse a Connect, a record
  Read or Write or a DCP Set that profinetctl sends, with the status the
  application chose (for example "access denied"), which profinetctl
  reports as for any other device refusal.

The Release workflow uses the shared `go-binary-release.yml@v3.9.0`,
which refuses draft release notes.

---

## v0.22.0

**Date:** 2026-11-24
**Previous release:** v0.21.0

## Summary

Built on go-profinet v0.24.0, whose `gsdml.Configuration` configures
configurable GSDML submodules (`UseableSubmodules`). `--plug-submodule`
chooses them for an AR and `gsdml plan`, the new `gsdml config` shows a
device access point's configuration and its choices, and the device
access points and modules v0.21.0 refused for configurable submodules
now work with their defaults.

## Changes

### Added

- **`--plug-submodule SLOT:SUBSLOT=SUBMODULE`** (`connect`, the other AR
  commands, `gsdml plan`; repeatable, after `--plug`; slot 0 is the
  DAP): puts a configurable submodule in a subslot the file allows it in,
  by its SubmoduleItem ID or by its ident number when only one submodule
  has it, or with `-` leaves the subslot empty.
- **`gsdml config FILE [--dap ID] [--plug ...] [--plug-submodule ...]`**:
  the resolved configuration (each slot with its module and submodules, a
  configurable submodule marked with its ID) and the configurable
  submodules of the DAP and of each plugged module, with the subslots the
  file allows, fixes and uses them in. JSON: docs/json-output.md.
- **`gsdml modules`**: `configurable_submodules` per module in JSON,
  ", N configurable" in text.

### Changed

- **go-profinet v0.24.0** (from v0.23.0).
- **Configurable submodules.** profinetctl builds the model with
  go-profinet's `gsdml.Configuration` when `--plug-submodule` is given,
  when a device access point's defaults need configurable submodules
  (`ToModel` refuses it), and when a `--plug` names a module that has
  them; otherwise it is `gsdml.ToModel`'s model, as before. Each
  configurable submodule is in the subslots the file fixes it in, else
  uses it in. The configuration plugs a module only in a slot the file
  allows and does not replace a module the file fixes in a slot.
- **`--gsdml`, `gsdml modules`, `submodules`, `inspect`, `check`**: a
  device access point v0.21.0 refused with `unsupported_gsdml` for a
  configurable submodule is its default configuration. A default that
  needs a choice (two submodules used in one subslot) exits 3 with
  `invalid_input` and names the subslot; `gsdml check` reports it as
  unvalidated, rule `model`.
- **`gsdml modules`**: a module with configurable submodules is among
  the usable modules (its submodules and IO lengths those of its
  defaults); `omitted_modules` now holds only the modules go-profinet
  cannot place, with why.
- **`--plug` of a module with configurable submodules** plugs it with its
  defaults instead of exiting 3 with `unsupported_gsdml`. A slot the file
  does not allow, or one with a module the file fixes, is `invalid_input`
  (exit 3).

### Breaking

- `--plug-any-slot` with a configuration of configurable submodules exits
  2 with `invalid_flag_combination`; it had no such configuration to
  apply to before. `--plug-submodule` with `--model` does too.
- `gsdml modules` JSON: modules with configurable submodules move from
  `omitted_modules` to `modules`.
- Exit codes and messages for files with configurable submodules change
  as above: `unsupported_gsdml` becomes success, or `invalid_input` for a
  choice the file does not allow or a default that needs one.

The reading of the subslot attributes is go-profinet's, not checked
against PI's specification or an engineering tool (its LIMITATIONS.md).

---

## v0.21.0

**Date:** 2026-11-24
**Previous release:** v0.20.1

## Summary

Built on go-profinet v0.23.0, whose `gsdml.ToModel` refuses a device
access point that needs configurable submodules (`UseableSubmodules`),
which it does not convert, and leaves a catalog module that needs one out
of the catalog. `gsdml modules` lists those modules with why, and `--plug`
of one says why it cannot be plugged instead of reporting an unknown
ident.

## Changes

### Changed

- **go-profinet v0.23.0** (from v0.22.0). `--gsdml` and the `gsdml`
  commands that build a model (`modules`, `submodules`, `plan`, `connect`
  and the other AR commands) fail with `unsupported_gsdml` (exit 3) for a
  device access point whose own submodules or plugged modules include a
  configurable submodule with `FixedInSubslots` or `UsedInSubslots`. Such
  a file was accepted before and gave a model without those submodules.
  `gsdml inspect` reports the error per DAP.
- **`--plug SLOT=IDENT`** (`connect`, the AR commands, `gsdml plan`): a
  module of the file that the catalog leaves out fails with
  `unsupported_gsdml` (exit 3), naming the module and go-profinet's
  reason, with or without `--plug-any-slot`. An ident the file does not
  have is still `invalid_input` (exit 3).

### Added

- **`gsdml modules`**: `omitted_modules` in JSON (`id`, `ident_number`,
  `reason`), the modules after the usable ones in text, and rows with
  `omitted` in the table.

### Breaking

A GSDML file profinetctl took before can now exit 3 with
`unsupported_gsdml` (go-profinet's RELEASE.md, v0.23.0, gives the counts
on its local corpus). Configurable submodules cannot be selected yet.

---

## v0.20.1

**Date:** unreleased
**Previous release:** v0.20.0

## Summary

`im read` fails with the kind of its I&M0 read: a timeout exits 5 and a
malformed answer is a protocol error, as `record read` reports them; it
reported every I&M0 failure as a refusal (exit 6, `pnio_error`). `make
pnet-smoke` now also runs the commands that take `--api` against p-net
and go-profinet's device with a submodule in API 0x4E01, and checks the
structure of their JSON. Still built on go-profinet v0.22.0.

## Changes

### Fixed

- **`im read`**: when I&M0 cannot be read, the error keeps the kind and
  code of that read (docs/exitcodes.md): `timeout`/`request_timeout`
  (exit 5) when the device does not answer, `protocol`/`protocol_violation`
  (exit 6) for a malformed answer, such as the empty response p-net gives
  for an API it does not have; a PNIO error status stays
  `refused`/`pnio_error` (exit 6). The message is unchanged (`I&M0: ...`).
  A record that does not decode is a `protocol_violation` too.
  A script that expected exit 6 for an I&M0 timeout gets 5.

### Tests

- **`make pnet-smoke`** (Docker and python3, not run in CI). The new
  checks parse the JSON and compare fields (python3 on the host); the
  script waits for the AR and the device it starts instead of sleeping,
  and fails when the AR leaves Running during the checks or does not end
  cleanly at SIGTERM.
  - against p-net while a second profinetctl holds an AR with its IO
    module in API 0x4E01 (`testdata/pnet-model-api.json`): `device info`
    lists slot 1 in API 0x4E01; `im read --api 0x4E01` and `diagnostics
    --api 0x4E01` of slot 1 are answered, the same in API 0x4E02 are not
    (p-net has no such API), which shows that the API reaches the device;
    p-net answers I&M and the diagnosis of a slot in any API it has, so
    this is the evidence, not the content; after the ARs of the script
    with slot 1 in API 0, p-net lists slot 1 in API 0 as well as in
    0x4E01 (observed), so `device info` is checked for the 0x4E01 entry;
  - against go-profinet's interop device (otfnode of the go-profinet
    version in go.mod, `testdata/otf-device-api.json`; not an independent
    implementation): `device info`, `record read --api` of 0x0011 and the
    read-only profile record 0xB900, `diagnostics --api`, and the refusals
    in the wrong API (invalid area/API) and of I&M outside the DAP
    (invalid index);
  - the expected exit code of `identify` of a station no device answers
    to is 11 (not found), as since v0.7.0; the script expected 8.
- Not in the smoke test: `record read` of a user record (index 0x7FFF or
  below) at p-net. p-net (ea5e554, the tree profinet-interop builds) ends
  with a segmentation fault on a Read Implicit of such a record, in any
  API, with or without an AR: it has no AR for the read and its user
  record callback dereferences one (pf_cmrpc.c, pf_fspm.c). Fixed upstream
  after that tree (rtlabs-com/p-net issue #594, commit c752521).

---

## v0.20.0

**Date:** 2026-11-24
**Previous release:** v0.19.0

## Summary

`im read` and `diagnostics` address a submodule of an API other than 0
with `--api`, and the diagnosis of a device names the API of each entry
of such a submodule. `device info` already showed the submodules of every
API (v0.18.0); with this release the commands that read one submodule's
records no longer assume API 0 either. Still built on go-profinet v0.22.0.

## Changes

### Added

- **`im read --api N`**: reads the I&M records of the submodule at (API,
  slot, subslot); default 0. JSON field `api` (docs/json-output.md); the
  text names the API when it is not 0 (`... API 0x00004E01 slot 4 subslot
  0x0002`).
- **`diagnostics --api N`** with `--slot`/`--subslot`: the diagnosis of
  that submodule (go-profinet's `ReadSubmoduleDiagnosis`, index 0x800C in
  the API). `--api` without `--slot` or `--subslot` is a usage error
  (exit code 2, `invalid_flag_combination`): the diagnosis of the device
  (0xF80C) holds every API's entries.

### Changed

- **`diagnostics`**: the text names the API of an entry of an API other
  than 0 (`API 0x00004E01 slot 4 subslot 0x0002 channel ...`), and the
  table gets an `API` column when there is such an entry. The JSON field
  `api` of each entry is unchanged.

### Breaking

Consumer assessment: devices with submodules in API 0 alone give the same
output, exit codes and wire traffic as with v0.19.0, apart from the new
`api` field (0) of `im read`. For a device with submodules of another
API, scripts parsing the text or table of `diagnostics` see the API
prefix and the leading `API` column.

---

## v0.19.0

**Date:** 2026-11-23
**Previous release:** v0.18.0

## Summary

Built on go-profinet v0.22.0 (from v0.21.0): parameter records in the
profile range 0xB000–0xBFFF, the record indexes of a subslot reserved for
profiles, are records like the user records 0x0000–0x7FFF. A GSDML file
with them converts, `gsdml check` and `gsdml validate` check them, `gsdml
submodules` and `gsdml plan` list them, and `connect` and the other
commands that use `--gsdml` write them at the start of an AR. `gsdml plan`
shows the API of each write. profinetctl implements no profile: what
PROFIdrive or IO-Link defines for such a record is the device's.

## Changes

### Added

- **`gsdml plan`**: JSON field `api` of each write, the API of its
  submodule in the plugged configuration (docs/json-output.md). The text
  shows the API of a write to a submodule of an API other than 0
  (`API 0x00004E01 slot 4 subslot 0x0002 record 46592 ...`), and the table
  gets an `API` column when there is such a write; a plan of API 0 alone
  is shown as before.

### Changed

- Built on go-profinet v0.22.0 (from v0.21.0).
- **`--gsdml`** (`connect`, `ar`, `record write --gsdml`, `gsdml plan`,
  `gsdml submodules`, `gsdml inspect`): a `ParameterRecordDataItem` in
  0xB000–0xBFFF converts like a user record, with its Consts, Refs and
  defaults. `connect --param-defaults` and `--param-value` write it before
  PrmEnd in its submodule's API. A record above 0x7FFF outside that range
  (0x8000–0xAFFF, 0xC000–0xFFFF) is still an invalid GSDML file.
  `--model FILE` accepts a record in 0xB000–0xBFFF.
- **`gsdml check`**: no `record-index` warning for a record in
  0xB000–0xBFFF, and the record rules (`parameter-record`, ValueItems,
  TransferSequence, ...) now check those records.
- **`gsdml validate`** reports the errors of the record rules for those
  records too.

### Breaking

Consumer assessment: files and models without records in 0xB000–0xBFFF
give the same output, exit codes and wire traffic as with v0.18.0, apart
from the new `api` field of `gsdml plan`. Scripts that use files with
such records (in the public corpus: three IO-Link Wireless master files,
six device access points) see these differences:

- **Exit code**: `connect`, `ar`, `gsdml plan` and the other `--gsdml`
  commands refused such a file with exit code 3 (`invalid_gsdml`, "record
  Index"); they now run, and exit 0 on success.
- **Wire**: an AR with `--param-defaults` or a `--param-value` writes the
  file's records in 0xB000–0xBFFF before PrmEnd; v0.18.0 never got that
  far. A device that does not accept them refuses the write and the AR,
  as for any refused parameter record.
- **`gsdml check`**: such a file had a `record-index` warning per record
  and a `model` error per device access point (exit code 7); now it has
  neither, and may have errors of the record rules it did not report.
- **`gsdml validate`**: a file valid with v0.18.0 may now report errors
  of those records (exit code 7).

---

## v0.18.0

**Date:** 2026-11-23
**Previous release:** v0.17.1

## Summary

Built on go-profinet v0.21.0 (from v0.17.0). `device info` shows the
submodules of every API of a device, not those of API 0 alone; commands
that take `--gsdml` keep the submodules' APIs of the file and send them on
the wire; `gsdml validate` and `gsdml check` report the parameter records
of the file as go-profinet's record rules check them.

## Changes

### Added

- **`device info`**: JSON field `api_discovery`, `"apidata"` when the
  device listed its APIs in APIData (0xF821), `"unavailable"` when it did
  not answer it (docs/json-output.md). The text shows the API of a module
  of an API other than 0 (`slot 4   module 0x00000050 API 0x00004E01`),
  and the table gets an `API` column when such a module is present.
- **`gsdml submodules`**: JSON field `api`, the submodule's
  `VirtualSubmoduleItem` `API` (0 when the file gives none). The text shows
  the API of a submodule of an API other than 0
  (`0x00000050/0x00000052  API 0x00004E01  subslot 0x0002`), and the table
  gets an `API` column when such a submodule is listed.

### Changed

- **`device info`** reads APIData (0xF821) for the device's APIs, then
  RealIdentificationData (0xF000) of each, at most 64, outside an AR;
  `modules` is in slot order, API order within a slot. A failed read of
  one API is an error for that API (`RealIdentificationData (API
  0x00004E01): …`), and the others are shown. A device of API 0 alone is
  shown as before.
- **`--gsdml`** (`connect`, `ar`, `gsdml plan` and the other commands that
  build a model from a GSDML file): the model keeps each submodule's
  `VirtualSubmoduleItem` `API` (go-profinet v0.20.0), so an AR addresses
  those submodules, their IO data and their parameter records in their
  API. `--model FILE` accepts a submodule's `api`.
- **`gsdml generate`** writes the `API` attribute of a submodule of an API
  other than 0.
- **`gsdml validate`** reports the errors of the parameter records:
  a record go-profinet cannot convert (`parameter-record`), Consts that
  share octets, a ValueItemTarget that names no ValueItem, TransferSequence
  values that are not 1 to N. A file with them is no longer valid (exit
  code 7), where before it was valid and failed only with `--gsdml`.
- **`gsdml check`** reports the record rules too (errors, warnings and
  unvalidated issues, e.g. `parameter-encoding` for a field without a
  verified encoding). A record go-profinet cannot convert is now a
  `parameter-record` error, and the device access points are then not
  converted (rule `model`), as with any other error.
- `scope` of both names the record rules (docs/json-output.md).

### Breaking

Consumer assessment: scripts that read the exit code of `device info`, or
that connect to devices described by GSDML files with submodules of an API
other than 0, see a difference; for devices and files of API 0 alone the
output, exit codes and wire traffic are those of v0.17.1, apart from the
new JSON fields (`api_discovery` of `device info`, `api` of
`gsdml submodules`) and the `gsdml validate`/`check` record rules above.

- **Exit code of `device info`**: a device that does not answer APIData
  (0xF821) is read at API 0 only and the command exits **7** (partial),
  with the error "API discovery unavailable; results may be incomplete
  (API 0 only)"; v0.17.1 exited 0 for the same device and did not say the
  result could be incomplete (docs/exitcodes.md).
- **Wire**: with `--gsdml`, a submodule of an API other than 0 is sent in
  its API (Connect, IO data, parameter writes); v0.17.1 sent API 0, which
  such a device refuses or answers for another submodule.
- **GSDML input**: a `VirtualSubmoduleItem` whose `API` is not an
  Unsigned32 is now an invalid GSDML file for `--gsdml` (exit 3,
  `invalid_gsdml`), and a DAP submodule of an API other than 0 is
  unsupported (exit 3, `unsupported_gsdml`); `gsdml check` reports them as
  a `model` error and a `model` unvalidated issue, `gsdml inspect` in the
  device access point's `error`. v0.17.1 ignored the attribute. `--model FILE` with a DAP submodule of an API other than
  0 is an invalid model (exit 3).

---

## v0.17.1

**Date:** 2026-11-22
**Previous release:** v0.17.0

## Summary

`gsdml plan` previews what an AR writes more faithfully: it takes the AR
commands' `--slot`, and its table output no longer hides the plan's
issues.

## Changes

### Added

- **`gsdml plan --slot N`**: only the DAP and these slots, as the AR
  commands' `--slot` (shared device), so that the plan is the one an AR
  with the same flags writes.

### Changed

- **`gsdml plan --format table`** writes the plan's issues to stderr, each
  with its severity; the table itself still has the writes only. Text
  output names the severity of each issue too, and so do the AR commands'
  `warning: parameter plan:` lines.
- An AR command with both a parameter plan (`--param-value`,
  `--param-defaults`) and `--param` warns on stderr that the `--param`
  records are written after the plan's, unchecked against the GSDML file
  and its TransferSequence.

---

## v0.17.0

**Date:** 2026-11-22
**Previous release:** v0.16.0

## Summary

Parameter records from the GSDML file's fields: `--param-value` sets a
field by its ID or name and profinetctl builds the record with go-profinet
v0.17.0's `PlanParameters`, checked against the file before anything is
sent; `gsdml plan` shows the records without connecting.

## Changes

### Added

- **`gsdml plan FILE`**: the parameter records an AR with the same
  `--dap`, `--plug`, `--param-value` and `--param-defaults` writes before
  PrmEnd, in write order (ascending TransferSequence per submodule, then
  the records without one in file order; submodules in slot and subslot
  order), with the records' issues. Sends nothing. Exit code 7 when
  go-profinet refuses the plan for errors of the records (`planned`
  false).
- **`--param-value SLOT:SUBSLOT:INDEX:FIELD=VALUE`** and
  **`--param-defaults`** on `connect`, `ar`, `iocr`, `io` and `alarms`
  (with `--gsdml`): the planned records are written before PrmEnd, ahead
  of `--param`. Only Changeable fields can be set; a value outside a
  field's AllowedValues or ValueItem exits 3 and sends nothing. Warnings of
  the plan go to stderr.

### Changed

- Built on go-profinet v0.17.0 (from v0.14.1).
- Exit code 2 (`invalid_flag_combination`) for `--param-value` or
  `--param-defaults` without `--gsdml`, and for a `--param` of a record
  the plan writes; exit code 3 (`invalid_input`) for a `--param-value` the
  file does not allow (docs/exitcodes.md).

---

## v0.16.0

**Date:** 2026-11-22
**Previous release:** v0.15.1

## Summary

Three places where profinetctl said less than it checked, or more than it
should accept: `gsdml inspect` now gives the validity `gsdml validate`
gives, `gsdml check` reports the device access points it does not convert,
and `--plug` keeps to the slots the GSDML file allows a module in.

### Breaking

- **`gsdml inspect`**: `Valid` (JSON `valid`, `issues`) is what `gsdml
  validate` reports for the file: its structure against the GSDML schema of
  its version, and the semantic rules that are errors.
  - Before, inspect checked go-profinet's version-independent catalog, so
    it could say "yes" for a file that `gsdml validate` refuses.
  - `--against catalog` gives the old result. A new `Checked:` line (JSON
    `scope`) says what was checked.
- **`--plug`** (`connect`, `ar`, `iocr`, `io`, `alarms` with `--gsdml`):
  a module is refused with `invalid_input`, exit code 3, before anything is
  sent, in a slot that is
  - not among the device access point's `PhysicalSlots`, or
  - not in the module's `AllowedInSlots`.
  - A list that is absent or does not parse is not checked. These are the
    lists of go-profinet's slot rule (`gsdml check`, rule `slots`).
  - `FixedInSlots` is not enforced: `--plug` still replaces a module the
    file fixes.
  - `--plug-any-slot` restores the old behaviour, to test how a device
    answers a module in the wrong slot. With `--model` nothing is checked,
    as before.

### Fixed

- **`gsdml check`**: a file with more than 64 device access points has one
  `unvalidated` issue, rule `model`, path `…/DeviceAccessPointList`, for
  those after the first 64. Before, they were not converted to a model, and
  nothing said so. With `--strict` it gives exit code 7.

---

## v0.15.1

**Date:** 2026-11-22
**Previous release:** v0.15.0

## Summary

Built on go-profinet v0.14.1. The file `gsdml generate` writes for a model
with a parameter record without a default value now passes `gsdml
validate` and `gsdml check`.

## Changes

### Fixed

- **`gsdml generate`**: a parameter record without a default value is
  written with a `Const` of zeros.
  - Before, it had no `Const`, which the schemas require from V2.31.
    `gsdml validate` and `gsdml check` reported it as a schema error,
    the known issue of v0.15.0.
  - The cause was go-profinet's `gsdml.FromModel`, fixed in v0.14.1.
  - The record's value is unchanged: a missing default means zeros.
- **`gsdml generate`**: a model with a parameter record of no octets now
  fails for V2.31 and later, because those schemas have no valid form for
  it. The error code is `invalid_model` and the exit code 3.

---

## v0.15.0

**Date:** 2026-11-22
**Previous release:** v0.14.0

Built on go-profinet v0.14.0 (was v0.12.0), which has a generated model of
every GSDML schema version, 1.0 to 2.46, with a validator checked against
xmllint. `gsdml validate` and `gsdml check` now validate a file against the
schema of its own version, and the new `gsdml schema` commands give access
to the model.

### Breaking

- `gsdml validate` and `gsdml check` validate the structure of a file
  against the GSDML schema of the version it names (rule `schema`), not
  go-profinet's version-independent catalog. A file the catalog accepted
  can now have errors, and exit code 7: an element or attribute the
  schema of its version does not allow (an element outside the catalog
  was unvalidated, it is now an error when the schema refuses it), the
  order and number of elements, facets, and identity constraints in their
  scopes. `--against catalog` restores the previous behaviour, and a file
  naming no version go-profinet has a schema for is still checked against
  the catalog (`check` reports that as unvalidated, rule `schema`).
  Consumers of the JSON: the `scope` text changes; `rule` values gain
  `schema`.

### Added

- Issues of `gsdml validate` and `gsdml check` have the `line` of their
  element (JSON `line`, a `line N:` prefix in text, a `LINE` column in
  tables); `gsdml validate` has `schema_version`.
- `gsdml schema versions`: the GSDML schema versions go-profinet has.
- `gsdml schema validate FILE [--version V]`: validation against the
  schema of the file's version (or `V`) only, each issue with its line
  and path; exit code 7 when the file is not valid, `unsupported_gsdml`
  for a file naming no version go-profinet has.
- `gsdml schema dump FILE [--version V] [--no-validate]`: the typed model
  of a file as JSON, in the schema's names and order, with JSON numbers
  and booleans for numeric and boolean types; a float value JSON cannot
  represent (INF, -INF, NaN) is `unsupported_gsdml`.


### Known issue

- A file `gsdml generate` writes for a model with a parameter record
  without a default value (go-profinet v0.14.0 `gsdml.FromModel`) has no
  `Const` element in that `ParameterRecordDataItem`, which the schemas
  require from V2.31 (the file names V2.35): `gsdml validate` and `gsdml check` now report it as an
  error (rule `schema`), as xmllint would. The fix belongs in
  go-profinet; `--against catalog` reports no error.
---

## v0.14.0

**Date:** 2026-11-22
**Previous release:** v0.13.1

Built on go-profinet v0.12.0 (was v0.10.0), whose GSDML conversion refuses
values it used to turn into a default or write wrongly; `gsdml check`
now shows those, and a file go-profinet does not support has its own
error code.

### Added

- `gsdml check` converts each device access point to a model, as
  `--gsdml FILE --dap ID` does, when the catalog finds no errors. One
  that does not convert is an issue with rule `model`: an error (exit
  code 7), or unvalidated when go-profinet does not support what the
  file has, such as a Ref DefaultValue of type `Integer16_S` (exit code 7
  with `--strict`). Until now a file could pass `gsdml check` and still
  fail with `--gsdml`.
- Error code `unsupported_gsdml` (kind `invalid_input`, exit code 3): a
  GSDML file that go-profinet refuses as unsupported rather than
  malformed, a document type declaration with an internal subset or a Ref
  default of a DataType whose encoding it does not know. Those failed as
  `invalid_gsdml` (docs/exitcodes.md).

### Changed

- Built on go-profinet v0.12.0. Its GSDML conversion (`--gsdml`, `gsdml
  inspect`, `modules`, `submodules`) refuses, with `invalid_gsdml` unless
  said: an integer Ref default in Go literal syntax (`"010"` is now ten,
  `"0b1"` refused); a Boolean capability or Ref default other than true,
  false, 1 or 0; a Ref BitLength or BitOffset or a Boolean capability
  given as `""`; malformed optional
  numbers and value lists (`MinDeviceInterval="32ms"`); a string or octet
  default longer than its Length; and, as `unsupported_gsdml`, the cases
  above. Each used to load with a default or a wrong record. From
  go-profinet v0.11.0: a Ref `BitArea` without BitLength loads (BitLength
  1), and the `module_diff` of `ar` no longer lists the matching
  submodules of a go-profinet device.
- `gsdml check`'s `scope` names the conversion of the device access points.

---

## v0.13.1

**Date:** 2026-11-15
**Previous release:** v0.13.0

### Changed

- Built on go-profinet v0.10.0 (was v0.9.1). Its DCP responder answers Get and Set from every requester; a Set inside another requester's open Set transaction is answered with a resource error instead of being ignored. profinetctl does not run a DCP responder, so its commands behave as before.

---

## v0.13.0

**Date:** 2026-11-15
**Previous release:** v0.12.0

### Summary

Two exit-code changes for scripts: `im write` reports a partial write, and
`discover`, `topology` and the lookups by station name handle more than 4096
answers to one DCP Identify. No command or flag is added or removed.

### Breaking

- `im write` with several records, when a record fails after others were
  written: the exit code is 7 (partial) where it was that of the failure (5
  or 6), and stdout has the result where it had the fatal error. The JSON
  result names the records written (`written`, present also when every
  record was written) and the one that failed (`failed`: `record`, `kind`,
  `code`, `message`); text output ends with a `failed:` line, and stderr
  still names the records written. When the first record fails, nothing was
  written and the exit code is that of its error, as before; an interruption
  stays 130. No flag restores the old exit code. `failed.kind` and
  `failed.code` are those of the former fatal error
  ([docs/exitcodes.md](docs/exitcodes.md) maps the kind to its exit code);
  one record per invocation (`--function` and `--location` are one, I&M1)
  keeps the exit code of the failure.
- More than 4096 devices answering one DCP Identify (go-profinet keeps
  4096): `discover` (`devices`) and `topology` show those of the first 4096
  answers, with `"truncated": true` in JSON and a `truncated:` line in text,
  and exit 7. A command that looks a device up with `--station` exits 6
  (`duplicate_station_name`) and sends nothing more. Both printed nothing
  and exited 10 (`internal_unexpected`). No flag restores that: a script
  that handled exit 10 there handles 7 with `truncated`, or 6, instead.

### Documentation

- [docs/exitcodes.md](docs/exitcodes.md) and
  [docs/json-output.md](docs/json-output.md): the two cases above
  (`written`, `failed`, `truncated`). README.md and SECURITY.md: the same.

---

## v0.12.0

**Date:** 2026-11-15
**Previous release:** v0.11.1

### Summary

Fixes in how profinetctl selects a station by name, keeps the I&M1 field not
given to `im write`, bounds the reads of `topology` and the work of
`gsdml inspect`, and ends on Ctrl-C. One flag is added
(`topology --read-any-address`). Exit codes change where a command used to
go on or succeed wrongly, as listed below.

### Fixed

- `--station`, in every command that looks a station up by name and in
  `discover --station`: only an answer that carries the station name is
  taken. An answer with another name counts as no answer: the command exits
  11 (`device_not_found`, the message counts the answers ignored) and sends
  that station nothing. When the named station answers as well, it is the
  one selected, where the exit code was 6 (`duplicate_station_name`).
- `im write` with only `--function` or only `--location` keeps the other
  field of I&M1, as its help says: when the current I&M1 cannot be read (no
  answer, a refusal, a malformed record), it writes nothing and exits with
  the error of the read (5 or 6), where it wrote I&M1 with the other field
  empty and exited 0. When one of several records fails, stderr names those
  written before it; the exit code stays that of the failure.
- `topology` reads only the devices whose IP address lies in a subnet of the
  interface; the others are listed with an error (exit code 7), and the new
  flag `--read-any-address` reads them as before. The reads end after
  2 × `--timeout` in all; the devices not read by then have an error (exit
  code 7).
- `gsdml inspect` converts the first 64 device access points of a file; the
  others are listed with their ID, ident number and conformance class, and
  `"error": "not converted: more than 64 device access points"`.
- The `gsdml` commands exit 130 after Ctrl-C or SIGTERM instead of finishing
  their work and exiting 0 or 7. A second Ctrl-C or SIGTERM ends any command
  at once ([docs/exitcodes.md](docs/exitcodes.md)).

### Documentation

- [docs/json-output.md](docs/json-output.md): `mrp status` of a device
  without media redundancy exits 8, as the code and docs/exitcodes.md say
  (it said 6).
- SECURITY.md: `record write` and `im write` with `--gsdml` or `--model`
  establish an IOCAR; `topology check` binds UDP 34964 and listens for DCP
  Hello; the `--station` and `topology` rules above. README.md:
  `topology check` binds UDP 34964; a missing privilege exits 9, as
  docs/exitcodes.md says (it said 4). RELEASE.md: the release workflow is
  `go-binary-release.yml@v3.9.0`.

### CI

- A job runs `make e2e`, the suite of the built binary, with a case that
  interrupts a command with SIGINT and with SIGTERM and expects exit code
  130.

---

## v0.11.1

**Date:** 2026-11-15
**Previous release:** v0.11.0

No command or flag is added or changed.

### Changed

- Built on go-profinet v0.9.1 (was v0.9.0) (go-profinet RELEASE.md, v0.9.1). For the tool this means:
  - `discover`, `topology` and the commands that look a station up by name end with an error when more than 4096 stations answer one DCP Identify (go-profinet's bound per Identify); below that nothing changes.
  - The GSDML commands (`gsdml check`, `validate`, `inspect`, `modules`, `submodules`, `gsdx`, `generate`) refuse a document of more than 1 048 576 elements, list at most 16 384 issues per severity and one that counts the rest, and refuse a module with more than 1440 submodules or more than 16 MiB of parameter records over its plugged submodules.
  - Controller commands report no AR for a device until its connection is complete; the simulated device ends an AR whose abort arrives while its Connect runs, and refuses that Connect.
  - The IP stack the commands use keeps at most 1024 addresses in its ARP table and closes its sockets when it stops.

---

## v0.11.0

**Date:** 2026-11-14
**Previous release:** v0.10.1

### Summary

profinetctl is built on go-profinet v0.9.0, which bounds the work a peer or
a file can cause and tightens connection lifecycles. The changes reach every
command; the CLI's flags, exit codes and JSON fields are unchanged.

### Changed

- Controller commands ignore RPC answers that come from a host other than the
  one addressed.
- `gsdml` commands bound the work spent on large or repetitive files:
  `gsdml check` reports slot warnings up to a per-list limit and quotes long
  names shortened, and GSDX signature parts are read once.

### Dependencies

- go-profinet v0.8.1 → v0.9.0.

---

## v0.10.1

**Date:** 2026-11-12
**Previous release:** v0.10.0

### Summary

profinetctl is built on go-profinet v0.8.1, whose interop suite runs
profinet-interop v0.8.0. No change in behaviour.

### Dependencies

- go-profinet v0.8.0 → v0.8.1.

---

## v0.10.0

**Date:** 2026-11-08
**Previous release:** v0.9.0

### Summary

profinetctl is built on go-profinet v0.8.0, which was validated against
traffic recorded from real equipment (a SIMATIC S7-1500 CPU 1515-2 PN and
older Siemens, GE and switch devices; go-profinet's testdata/captures).
`lldp neighbors` shows the management address's interface number and OID,
and the go-profinet fixes reach every command.

### Added

- `lldp neighbors` JSON: `management_if_index` and `management_oid` (dotted,
  for example `1.3.6.1.4.1.24686`, the PNO enterprise OID Siemens devices
  send), both omitted when absent ([docs/json-output.md](docs/json-output.md)).

### Changed (from go-profinet v0.8.0)

- `discover` and every DCP output: a NameOfStation or TypeOfStation padded
  with NULs (an S7-300 pads its name to 108 octets) is shown without the
  padding.
- `lldp neighbors`, `topology`: an LLDPDU with a second Chassis ID, Port ID
  or TTL TLV is ignored (IEEE 802.1AB); a non-IPv4 management address no
  longer hides the rest of the TLV list.
- `alarms`, `connect`, `io`: profinetctl as IO-Controller answers a
  device's ERR-RTA with ERR-RTA "AR alarm.ind(err)" (`CF 81 FD 0B`), as a
  CPU 1515-2 PN does.

### Dependencies

- go-profinet v0.7.0 → v0.8.0.

---

## v0.9.0

**Date:** 2026-11-07
**Previous release:** v0.8.0

### Summary

`version` prints one line, as every OT Fabric CLI does, or JSON with
`--json` (or `-o json`). Shell completion completes `--mrp-role`, the I&M
records and files by type, and no longer offers file names for addresses,
names and numbers.

### Added

- `version --json`, and `version` with `--format json`/`-o json` or
  `PROFINETCTL_FORMAT=json`: `{"name","version","tag","commit","built","libraries","go","platform"}`,
  every key present; `libraries` lists go-profinet with its version.
- Completion of `--mrp-role` (client, manager, off) and `im read --record`
  (0-4), next to `--format`, `--mode` and `--interface`. GSDML arguments
  and `--gsdml` complete `.xml` files, `gsdml gsdx` `.gsdx`, `--model` and
  `--expect` `.json`, `--pcap` `.pcap`; `--data-file` and `--output-file`
  any file. Every other value flag and argument completes nothing instead
  of file names.

### Changed

- `version` prints one line: `profinetctl 0.9.0 (tag v0.9.0, commit <sha>,
  built <date>, go-profinet 0.7.0, go1.26.10, linux/amd64)`, instead of one
  line per field. No leading `v`; the full commit (from the build, or from
  Go's build information with `-dirty` for a modified tree); the tag is left
  out when there is none; a development build (a pseudo-version too) is
  `dev`, built `unknown`. Scripts that read `profinetctl version: …` should
  use `version --json`.
- `make build` injects the full commit SHA, and a version and tag only when
  HEAD is exactly on a tag (otherwise the binary reports `dev`).

---

## v0.8.0

**Date:** 2026-11-05
**Previous release:** v0.7.2

Hardening from a gosec/opengrep review (8 findings at low/low: 4 fixed in
code; the file paths the operator names are 3 findings recorded as false
positives) and a hostile-input review. Built on go-profinet v0.7.0; Go 1.26 or later.

### Security

- Text and table output escape control characters and invalid UTF-8 in
  what devices send (station and type names, LLDP strings, I&M text,
  errors): a device can no longer put terminal escape sequences on the
  operator's screen, or add rows to a table. JSON output is unchanged.
- Files profinetctl creates (`--pcap`, `gsdml generate -O`,
  `gsdml gsdx --extract -O`) have mode 0600. A `--pcap` file is only
  emptied once the interface is open, so a failed open keeps an existing
  capture; a capture that could not be written completely is reported on
  stderr.
- Model, `--data-file` and `--expect` files above 16 MiB are refused.
- `topology` reads the port data of at most 8 stations at a time.

### Changed (exit codes and flags)

These were accepted before and are now refused with exit 3
(`invalid_input`) before anything is sent:

- a negative value of any duration flag, and 0 for `--connect-timeout`,
  `--activity-timeout`, `io statistics --duration` and
  `io monitor --interval` (0 ran `io statistics` until interrupted);
- `--send-clock`, `--reduction-ratio`, `--watchdog-factor` or
  `--data-hold-factor` of 0 (silently replaced by the default before), a
  send clock × reduction ratio above 65535, `--rpc-port` outside 1–65535;
- a `--controller-name`, `--peer-check` station or `--link`/`--expect`
  station that is not a valid NameOfStation, a port ID or
  `--mrp-domain-name` above 240 octets, an `--expect` link without a
  station or port;
- `ip set` and `--assign-ip` with an address that is no host address
  (0.0.0.0, loopback, multicast, broadcast, the network or broadcast
  address of the subnet, a /0 prefix) or a gateway outside the subnet;
- `mrp status --ports 0` (above 255 is a usage error, exit 2).

Refused as a usage error (exit 2):

- `disconnect` without `--session-key` (a Release with key 0 was sent);
- two of `discover --station`, `--alias`, `--ip`, `--vendor/--device`
  (only the first was used); `ip set --clear --gateway`;
  `--mrp-domain-name` without `--mrp-role`.

Other changes:

- `io status --settle 0` takes the snapshot at once instead of waiting
  for Ctrl-C.
- `io statistics` interrupted with Ctrl-C exits 130, as
  docs/exitcodes.md states for one-shot commands (it printed the counters
  with exit 0).
- `mrp status` reads each port with its own `--timeout` and lists the
  ports it could not read in `errors` (exit 7) instead of leaving them
  out; a port submodule the device does not have is still left out.
- `connect --reparam`: the re-parameterization is cancelled before the
  AR is released at the end of `--duration`.

### Dependencies

- go-profinet v0.7.0 (see its release notes), Go 1.26 floor, CI on Go
  1.26 and 1.27, shared workflows v3.3.1.

---

## v0.7.2

**Date:** 2026-10-31
**Previous release:** v0.7.1

### Changed

- Policy 1.2: build output in `bin/` and `release/`, a per-package coverage floor, and more tests and CI. No change in behaviour.
- Built on go-profinet v0.6.2.

---

## v0.7.1

**Date:** 2026-10-31
**Previous release:** v0.7.0

### Dependencies

- go-profinet v0.6.1 (see its release notes). No command changes.

---

## v0.7.0

**Date:** 2026-10-30
**Previous release:** v0.6.0

### Summary

**Breaking for scripts:** the exit codes follow the OT Fabric organisation table (ADR-0006 of otfabric/engineering). Nothing else changes in the commands.

### Exit codes

| Case | Old | New | JSON error |
|---|---|---|---|
| `permission_denied` | 4 | 9 | kind `permission`, was `transport` |
| `unsupported` | 6 | 8 | kind `unsupported`, was `refused` |
| `device_not_found` and other `not_found` errors | 8 | 11 | the kind is unchanged |

Every other exit code is unchanged. See [docs/exitcodes.md](docs/exitcodes.md).

### Environment

`PROFINETCTL_FORMAT` is now the canonical name of the format variable; `PROFINETCTL_OUTPUT_FORMAT` stays accepted, and `PROFINETCTL_FORMAT` wins when both are set.

---

## v0.6.0

**Date:** 2026-10-29
**Previous release:** v0.3.2

## Summary

Built on go-profinet v0.6.0 and released together with it and
profinet-interop v0.6.0: from this version the three share one version
number (there is no v0.4.x or v0.5.x of profinetctl). The examples cover
every command.

## Changes

- go-profinet v0.6.0: PNIO error statuses of CMRPC name their cause ("AR
  UUID unknown", "state conflict", …) in error messages, for example a
  `disconnect` of an AR the device does not know.
- `mrp status` of a device without media redundancy (its read answers
  "invalid index") fails as `unsupported` (exit 6) with a clear message
  instead of the raw PNIO status.
- `make examples-doc` also shows `hello listen` while a device starts,
  `alarms` with the diagnosis that follows, `mrp status` and
  `disconnect`; docs/EXAMPLES.md on main is regenerated from this
  release's binary.
- SECURITY.md: 0.6.x supported; docs/exitcodes.md and
  docs/json-output.md name the `mrp status` case.

---

## v0.3.2

**Date:** 2026-10-28
**Previous release:** v0.3.1

## Summary

`topology check` speaks text, and the documentation was checked command
by command against the code.

## Changes

- `topology check` with `--format text` writes one line per expected link
  (its verdict and what the ends report), the unexpected links and the
  unreachable stations; it printed the JSON report before.
- Stream events without detail (`reparameterized` that succeeded) end
  without a trailing space.
- docs/json-output.md: `device info` names `module_ident_number` and
  `submodule_ident_number` (as the code always did); `disconnect` and
  `gsdml generate` results; optional lists are omitted when empty.
- docs/exitcodes.md: exit 7 of `gsdml check`, `gsdml gsdx` and `topology
  check`; `hello listen` streams.
- README: the flags of `discover`, `record write`/`im write` in an IOCAR,
  `lldp neighbors`, `topology`, `mrp status`, `io`, and the AR flags of
  `connect`; GSDX inspection versus signature verification.
- SECURITY.md: 0.3.x supported; `connect --param/--reparam/--mrp-role/
  --peer-check/--assign-ip` among the commands that change a device.
- `make examples-doc` also shows `gsdml check`, `gsdml generate`,
  `topology check` and `connect --reparam`; docs/EXAMPLES.md on
  main is regenerated from this release's binary.

---

## v0.3.1

**Date:** 2026-10-28
**Previous release:** v0.3.0

## Summary

Requires go-profinet v0.5.0 (MRP automatic manager, MRP verified against
the Linux kernel's bridge MRP).

## Changes

- go-profinet v0.5.0: a device's unchanged state is no longer saved again,
  and `mrp status` of a go-profinet device configured as an automatic
  manager (MRA) shows the role it acts in.
- README: MRA cannot be set with `--mrp-role` (no PROFINET MRP_Role value).

---

## v0.3.0

**Date:** 2026-10-28
**Previous release:** v0.2.0

## Summary

Requires go-profinet v0.4.0. `connect --reparam` re-parameterizes a
running AR; the limitations say what profinetctl does with MRP, shared
devices and system redundancy.

## Changes

- `connect --reparam SLOT:SUBSLOT:INDEX:HEX` (repeatable) and
  `--reparam-after` (default 1 s): PrmBegin, the records, PrmEnd and the
  device's ApplicationReady while cyclic data goes on; a `reparameterized`
  event (with `error` when it failed) in the stream.
- README limitations corrected: profinetctl gives a multiport device its
  MRP role and reads its state, and expects a subset of modules on a shared
  device (it said "no MRP, no shared devices"); S2 is not exposed.
- go-profinet v0.4.0: an allocation-free AF_PACKET backend on Linux, stable
  LLDP neighbor indexes in the device's SNMP agent, and fixes (a second
  controller could be refused "out of AR resources").

---

## v0.2.0

**Date:** 2026-10-27
**Previous release:** v0.1.2

Built on go-profinet v0.3.0
([release notes](https://github.com/otfabric/go-profinet/releases/tag/v0.3.0)):
commands for the features of its software-only roadmap. No change to the
output or exit codes of existing commands.

- `gsdml check FILE [--strict]`: the full GSDML check, every issue with its
  severity (error, warning, unvalidated) and rule; exit code 7 on errors,
  with `--strict` on any issue.
- `gsdml gsdx FILE`: inspect a GSDX container (parts, relationships, core
  properties, signature metadata; signatures are not verified, PI's GSDX
  rules are members only), each GSDML part checked; `--extract` writes one
  part.
- `topology check --link A/PORT=B/PORT | --expect FILE`: verify the cabling
  against the expected links; exit code 7 when it differs.
- `hello listen`: stream the DCP Hellos of devices that announce themselves.
- `mrp status`: a device's MRP role, domain, ring state and ring ports.
- `connect` and the AR commands: `--slot N` expects only some modules
  (shared device), `--peer-check PORT=STATION/PORT` writes a peer check,
  `--mrp-role client|manager|off` writes the MRP records of a multiport
  device.
- JSON of the new commands in [docs/json-output.md](docs/json-output.md).

---

## v0.1.2

**Date:** 2026-10-27
**Previous release:** v0.1.1

Built on go-profinet v0.2.0
([release notes](https://github.com/otfabric/go-profinet/releases/tag/v0.2.0)).

- `gsdml validate` also checks that the input and the output data of every
  submodule fit an RT frame (1439 octets plus the provider status): a file
  that breaks it now has issues (exit code 7). Its JSON issues gain
  `severity` (`"error"`) and `rule` (`"structure"`, `"reference"` or
  `"io-data-length"`); see [docs/json-output.md](docs/json-output.md). The
  `checked:` line says so.
- The IO-Controller commands (`connect`, `io`, `alarms`) run on go-profinet
  v0.2.0's controller, whose state waits now return only after the state's
  callback. No other change to commands, output or exit codes.
- RELEASE.md in the otfabric release-notes format, checked by
  `make release-notes-check` and CI.

---

## v0.1.1

**Date:** 2026-10-26
**Previous release:** v0.1.0

Built on go-profinet v0.1.2: AR state changes of a device in order, RPC
responses of many fragments no longer time out on a loaded host, BPF ports
return `ErrClosed` after Close. No change to commands, output or exit
codes.

---

## v0.1.0

**Date:** 2026-10-26

First version, built on go-profinet v0.1.1.

- DCP discovery and commissioning: `discover`, `identify`, `name get/set`, `ip get/set`, `signal`, `reset`.
- Records and identification: `record read/write`, `im read/write`, `diagnostics`, `device info`, `status`.
- Topology: `lldp neighbors`, `topology` (PDRealData of every device).
- GSDML: `gsdml inspect`, `validate`, `modules`, `submodules`, `generate`.
- IO-Controller from a GSDML file or a go-profinet model: `connect`, `ar`, `iocr`, `io status/monitor/statistics`, `alarms`, `disconnect`.
- Text, table and JSON output with stable exit codes ([docs/exitcodes.md](docs/exitcodes.md), [docs/json-output.md](docs/json-output.md)); verified against rt-labs p-net ([docs/EXAMPLES.md](docs/EXAMPLES.md)).

---
