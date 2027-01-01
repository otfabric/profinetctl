# Security Policy

## Reporting a Vulnerability

If you discover a security vulnerability in `profinetctl`, please report it responsibly.

**Do not open a public GitHub issue for security vulnerabilities.**

Instead, please email **security@otfabric.io**, or open a private advisory on GitHub (the [Security](https://github.com/otfabric/profinetctl/security) tab → **Advisories** → **Report a vulnerability**), with a description, steps to reproduce, the affected version (`profinetctl version`) and the impact you identified.

We will acknowledge your report within 48 hours and aim to provide a fix or mitigation within 7 days for critical issues.

## Supported Versions

| Version | Supported |
|---------|-----------|
| Latest release | Yes |
| Older releases | No |

## Security Considerations

### PROFINET has no built-in security

PROFINET IO (without the Security Class 1–3 extensions, which profinetctl does not implement) has no authentication and no encryption. Anyone on the Layer 2 network of a device can rename it, change its IP address, reset it, write its records and connect to it as IO-Controller. profinetctl does not change that.

- **Use it only on devices and networks you own or are authorized to work on.**
- **Keep PROFINET networks isolated** from office networks and the Internet; DCP and the cyclic data are Layer 2 and must not cross into untrusted segments.

### Commands that change a device

| Command | Effect |
|---------|--------|
| `name set`, `ip set` | change the station name or IP address; a running AR with an IO-Controller that finds the device by its name or address breaks, and the controller cannot find the device again until the name is restored |
| `reset` | DCP ResetToFactory: erases configuration (by `--mode`) and aborts the device's ARs. It needs `--confirm` with the target's station name or MAC address |
| `record write`, `im write` | write records in a device access AR; a parameter record changes how the device behaves. With `--gsdml` or `--model` they write in an IOCAR, with the effects of `connect` below: one controller AR, refused by a device a PLC controls, or taking the device from it when the PLC's AR is down |
| `connect --param`, `--reparam` | write parameter records before PrmEnd, or re-parameterize the running AR: the device's behaviour changes |
| `connect --mrp-role` | writes the MRP records of a multiport device: changes its ring redundancy role; a wrong role can open or loop a ring |
| `connect --peer-check` | writes PDPortDataCheck: the device reports a diagnosis when the port's neighbor differs |
| `connect --assign-ip` (`--permanent-ip`) | sets the IP address with DCP before connecting, permanently with `--permanent-ip` |
| `connect`, `ar`, `iocr`, `io`, `alarms` | establish an AR as IO-Controller. A device accepts one controller AR (or a few): connecting to a device that a PLC controls is refused, or takes the device from it when the PLC's AR is down. With `--output` profinetctl drives the device's outputs: **actuators move**. Outputs not given are sent with IOPS *bad*, which keeps them in their safe state |
| `disconnect` | releases an AR: the device stops its outputs (safe state) |
| `signal` | flashes the LED; harmless |

Read-only commands (`discover`, `identify`, `name get`, `ip get`, `record read`, `im read`, `diagnostics`, `device info`, `status`, `lldp neighbors`, `topology`, `topology check`, `mrp status`) send DCP requests and ReadImplicit calls only; `hello listen` only listens, and the `gsdml` commands read local files. `topology check` runs profinetctl's IO-Controller for its reads, which binds UDP port 34964 and listens for DCP Hello, as `connect` does. DCP Identify is multicast: every device on the segment answers.

A command that names a device with `--station` acts only on a device whose answer carries that station name. When more than 4096 devices answer the DCP Identify of that lookup, the station cannot be told apart: the command sends nothing more and exits 6 (`duplicate_station_name`). Above 4096 answers, `discover` and `topology` show the devices of the first 4096, marked truncated (exit code 7). `topology` reads only the devices whose IP address lies in a subnet of the interface (`--read-any-address` reads the others too), and its reads end after 2 × `--timeout`.

### Restricting what profinetctl sends

The `--allow-*` flags (README, "Allow-list") give profinetctl go-profinet's allow-list: the operation classes, record index ranges and DCP Set blocks it may send. A request outside it is refused before it is sent (exit code 12). It is a local restriction of the tool, for a script or an operator that should only read, or only name devices: it authenticates nobody, does not protect a device from anyone else on the network, and does not cover DCP Identify and Get, LLDP, Release or the cyclic data of an AR it allowed. Without the flags there is no allow-list.

### Privileges

profinetctl needs raw Ethernet access (root, CAP_NET_RAW, `/dev/bpf*` or Npcap). Prefer granting the capability to the binary (`setcap cap_net_raw,cap_net_admin+ep`) over running it as root, and do not grant it on shared hosts.

### Input files

GSDML files are parsed with a size limit (64 MiB) and without external entities or DTD processing; model files are JSON. Model (`--model`), record data (`--data-file`) and expected topology (`--expect`) files above 16 MiB are refused. Paths come only from the command line: nothing a device sends names a local file.

### Device data on the terminal

Station names, LLDP strings, I&M text and other values come from the devices. Text and table output escape control characters and invalid UTF-8 in them (`\u001b`, `\xff`), so a device cannot send escape sequences to your terminal; table cells also escape newlines and tabs. Text output keeps a newline inside a value. JSON output escapes them as `\u001b`, DEL and C1 controls included, and replaces invalid UTF-8.

### Output files

`--pcap` writes every frame, including record data, to the file you name. It, `gsdml generate -O` and `gsdml gsdx --extract -O` create files with mode 0600 (readable by you only) and replace an existing file's contents.

### Not certified

profinetctl is not certified by PROFIBUS & PROFINET International and claims no conformance to the PROFINET specification. Do not use it as a safety function.
