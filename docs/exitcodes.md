# Process exit codes

`profinetctl` uses stable exit codes for scripting. A fatal error is rendered once: as one `error:` line on stderr, or as a single JSON `error` object on stdout when `--format json` (or `PROFINETCTL_FORMAT=json`) is active. A usage error follows `--format` as well, even when the rest of the command line cannot be parsed: `{"error": {"kind": "usage", "code": "invalid_input", "message": ...}}`.

| Code | Meaning |
|------|---------|
| 0 | Success |
| 2 | Usage (`usage`): unknown command or flag, a missing required flag, an allow-list flag combined with one it excludes (`--allow-nothing` with another, `--allow-list-file` with the list flags) or an index range or DCP block whose operation the allow-list does not allow (`invalid_flag_combination`), `--param-value` or `--param-defaults` without `--gsdml`, a `--param` of a record the parameter plan writes, no device selected (`--station` or `--mac`), both selections, a missing `--confirm` for `reset` or one that names another device, `diagnostics --api` without `--slot` or `--subslot` |
| 3 | Invalid input (`invalid_input`): a flag value, environment variable, GSDML file or model that does not make sense, a `--param-value` the file does not allow (no such record or field, a field that is not Changeable, a value outside its AllowedValues or ValueItem, a field given twice) or a parameter plan an AR command cannot write, or a GSDML file with content go-profinet does not support (`unsupported_gsdml`) (a negative duration, a zero cycle factor, a send clock × reduction ratio above 65535, an address that is no host address, an input file above 16 MiB), an interface that does not exist, an allow-list flag value go-profinet does not have (an unknown operation, a record index above 0xFFFF or a range whose first index is after its last, an unknown DCP block, an empty value), an `--allow-list-file` that cannot be read (`input_file_open_failed`), is not one JSON object of the allow-list's fields, names a field twice, has an empty list, or names no operation. Nothing was sent |
| 4 | Transport (`transport`): the interface cannot be opened, a socket cannot be bound or fails |
| 5 | Timeout (`timeout`): the device did not answer a DCP request or an RPC call in time (`--timeout`), or an AR did not reach Running within `--connect-timeout` |
| 6 | Refused or protocol error (`refused`, `protocol`): the device answered with a PNIO error status, refused a DCP Set with a block error, rejected the Connect, or answered with a malformed frame; more than one device answers to the station name, or more than 4096 devices answer the DCP Identify of a lookup by station name, so that the station cannot be told apart (`duplicate_station_name`; nothing is sent); a device has no IP address for RPC |
| 7 | Partial success: a **valid** result was written to stdout, and some of it failed: `gsdml validate` found errors, `gsdml schema validate` found a file not valid against its schema, `gsdml check` found errors (with `--strict` any issue), `gsdml gsdx` found container issues or GSDML errors, go-profinet refused the plan of `gsdml plan` for errors of the records (`planned` false, the errors in `issues`), `topology check` found differences, an I&M record or part of `device info`, `status` or `topology` could not be read (for `device info` also: the device does not answer APIData, so only API 0 was read), a ring port record of `mrp status` could not be read, `im write` wrote one or more of its records and the next one failed (`written`, `failed`), more than 4096 devices answered the DCP Identify of `discover` (`devices`) or `topology`, which show those of the first 4096 answers (`truncated`) |
| 8 | Unsupported (`unsupported`): the device does not support the operation: `mrp status` of a device without media redundancy |
| 9 | Permission (`permission`): the host denies raw Ethernet access: code `permission_denied` |
| 10 | Output or internal (`output`, `internal`): the result could not be written, or something unexpected happened |
| 11 | Not found (`not_found`, protocol-specific): no device answers to the station name (DCP Identify), no module with that ident number in the GSDML |
| 12 | Policy denied (`policy_denied`, protocol-specific): the allow-list of the invocation (`--allow-operation`, `--allow-read-index`, `--allow-write-index`, `--allow-dcp-block`, `--allow-list-file`, `--allow-nothing`) refused a request: go-profinet's `profinet.ErrNotAllowed` (`*controller.NotAllowedError`, `*dcp.NotAllowedError`). Nothing of that request was sent; for an AR command, no AR was attempted |
| 130 | Interrupted (`interrupted`): Ctrl-C or SIGTERM before a one-shot command had its result |

**Kind vs code:** `kind` drives the exit code; `code` in the JSON error object is stable for machines. Do not parse the human `message`.

| `kind` | `code` values |
|--------|---------------|
| `usage` | `invalid_input`, `invalid_flag_combination`, `confirmation_required` |
| `invalid_input` | `invalid_input`, `invalid_format`, `invalid_flag_combination`, `invalid_gsdml`, `unsupported_gsdml` (a document type declaration with an internal subset, a file naming no schema version go-profinet has, for `gsdml schema validate` and `gsdml schema dump` without `--version`, a float value JSON cannot represent (INF, -INF or NaN) for `gsdml schema dump`, a Ref DefaultValue of a DataType whose encoding go-profinet does not know, a configurable submodule go-profinet cannot place, such as a `PortSubmoduleItem` in a module: the file may be valid), `invalid_model`, `input_file_open_failed`, `output_file_create_failed`, `interface_open_failed` (no such interface) |
| `transport` | `interface_open_failed`, `socket_failed` |
| `timeout` | `request_timeout`, `connect_failed` |
| `refused` | `pnio_error` (the message names the status: ErrorCode, ErrorDecode, ErrorCode1, ErrorCode2), `dcp_block_error`, `connect_failed`, `duplicate_station_name`, `invalid_input` (no IP address) |
| `protocol` | `protocol_violation` |
| `unsupported` | `unsupported` |
| `permission` | `permission_denied` |
| `not_found` | `device_not_found`, `invalid_input` (`gsdml submodules --module` with an unknown ident number) |
| `policy_denied` | `policy_denied` |
| `interrupted` | `context_canceled` |
| `output` | `table_render_failed`, `output_write_failed`, `output_file_write_failed` |
| `internal` | `internal_unexpected` |

Configurations (`--plug`, `--plug-submodule`, `gsdml config`): a `--plug` or `--plug-submodule` the GSDML file does not allow (a slot or subslot outside its lists, a module or submodule it fixes there, an unknown ID or ident number) and a default configuration that needs a choice (two submodules used in one subslot by default) are `invalid_input` (exit 3); `--plug-any-slot` with a configuration of configurable submodules and `--plug-submodule` with `--model` are `invalid_flag_combination` (exit 2).

**Partial exit:** only after a success payload was written. A failure to open the interface, to resolve the device or to write the result is fatal and uses the codes above, never `7`. `im write` is partial only when a record fails after others were written: when the first record fails, nothing was written and its error is fatal; an interruption stays `130`.

**Streaming commands:** `connect`, `alarms`, `io monitor` and `hello listen` write one record at a time. `--duration` or Ctrl-C (SIGINT) and SIGTERM end the stream normally with exit code 0: the AR is released, and `connect` writes its summary. A failure before the AR runs is fatal.

**A second signal:** after the first Ctrl-C or SIGTERM, a second one ends profinetctl at once, by the signal, without output or cleanup (an AR is not released).

**Commands that change a device:** `name set`, `ip set`, `signal`, `reset`, `record write`, `im write`, `disconnect` and the commands that establish an AR validate their flags before sending; a rejected invocation exits `2` or `3` and has sent nothing. A refusal by the device exits `6`, a missing answer `5`; after a timeout a Set may or may not have been applied. When `im write` exits `7`, `failed` names the record that failed with the `kind` and `code` of its error, as a fatal error would have them (the table above maps the kind to its exit code); after `timeout` that record may or may not have been written.

**Allow-list:** without an `--allow-*` flag there is none, and nothing is refused. A refusal is fatal (`12`) for a command with one result; the JSON error object adds `reason` (`"policy_denied"`), `operation` (go-profinet's name: `connect`, `read`, `read-implicit`, `write`, `prm-begin`, `prm-end`, `other-control`, `dcp-set`), `record` (`api`, `slot`, `subslot`, `index`) of a read or a write, `block` of a DCP Set (`"Device/NameOfStation"`), and `target` (`station`, `mac`, `ip`, those known) ([json-output.md](json-output.md)). A command whose result has several parts (`device info`, `status`, I&M1–4 of `im read`, `topology`, `topology check`) reports a refused part as a part that failed, with exit code `7`; a refused `connect --reparam` is reported in its `reparameterized` event and does not change the exit code. An allow-list that allows nothing is `--allow-nothing`, never an empty file or a missing operation: those are refused before anything is sent (README, "Allow-list").

**`--debug`:** logs go-profinet's diagnostics and, after a fatal error, the chain of causes (`cause: …` lines) on stderr. It does not change stdout or the exit code.

**Organisation table:** these codes follow the OT Fabric CLI exit-code table; `11` and `12` are specific to profinetctl. profinetctl does not use `1`: it keeps its organisation meaning.

**Format variable:** `PROFINETCTL_FORMAT` is the name to use; `PROFINETCTL_OUTPUT_FORMAT` stays accepted. When both are set, `PROFINETCTL_FORMAT` wins.
