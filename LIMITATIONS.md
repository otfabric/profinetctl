# Limitations

What profinetctl does not do, where it runs, and what it has and has not been verified against. Protocol support is go-profinet's: its [support, feature and interop matrix](https://github.com/otfabric/go-profinet/blob/main/docs/FEATURE-STATUS.md) and [LIMITATIONS.md](https://github.com/otfabric/go-profinet/blob/main/LIMITATIONS.md) say what it implements and how it is tested.

## Scope

- IO-Controller with RT_CLASS_1 and RT_CLASS_2 (advanced startup); no IRT (RT_CLASS_3), no PROFIsafe. MRP: it gives a multiport device its role (`--mrp-role`) and reads its state (`mrp status`); it is not an MRP node itself. The automatic manager (MRA) is a role of a device's own configuration (PROFINET's MRP_Role has no value for it), so `--mrp-role` cannot set it; `mrp status` shows what such a device acts as, client or manager. Shared device: it expects a subset of the modules (`--slot`); another controller owns the rest. System redundancy (S2), an experiment of go-profinet that is not interoperable, is not exposed.
- `connect --reparam` needs a device that accepts PrmBegin in Data: go-profinet's device and profinet-py do; p-net and pnio-rs refuse it (the AR runs on, the event reports the refusal).
- OT Fabric is not a PROFIBUS & PROFINET International member: no verification of GSDX signatures (`gsdml gsdx` inspects the container), no MRCD, no certification. The full impact is in go-profinet's [docs/PI-MEMBERSHIP.md](https://github.com/otfabric/go-profinet/blob/main/docs/PI-MEMBERSHIP.md).
- `gsdml validate`, `gsdml check` and `gsdml schema validate` validate against go-profinet's model of the GSDML schemas, generated from PI's reference schemas and checked against xmllint (go-profinet's [docs/GSDML-TYPED.md](https://github.com/otfabric/go-profinet/blob/main/docs/GSDML-TYPED.md)); the schemas are not part of profinetctl, and none of this is PI's GSDML checker.
- `disconnect` cannot release an AR at devices that tie it to the RPC activity of its Connect (p-net); they close it after the CM activity timeout.
- `topology` reads devices that have an IP address in a subnet of the interface (`--read-any-address`: any address); switches without PROFINET (no DCP) appear only as neighbors.
- Timing of the cyclic exchange depends on the host: a general-purpose OS schedules cycles of 1 ms and up; see the jitter in `io statistics`. profinetctl gives no real-time or safety guarantee.
## Verification

- Every command is tested in process against go-profinet IO-Devices on a virtual network ([TESTING.md](TESTING.md)). go-profinet's device is not an independent implementation.
- Against independent implementations, the built binary is tested with the scenarios listed in [TESTING.md](TESTING.md#interop): rt-labs p-net (commit ea5e554, the tree profinet-interop builds) and pnio-rs v0.2.0, both IO-Devices, in Docker on a Linux bridge, with the images of profinet-interop at the release CI pins. `make pnet-smoke` covers more commands against p-net. Nothing else is verified: no commercial device and no PROFINET switch.
- Certification: none. profinetctl is not certified by PROFIBUS & PROFINET International and claims no conformance.

## Platforms

| Platform | Backend | Built for release | Tested in CI |
|---|---|---|---|
| Linux x86-64 | AF_PACKET | yes | unit tests, e2e with a veth pair, smoke and interop in Docker |
| Linux ARM64 | AF_PACKET | yes | built only |
| Linux ARMv7 | AF_PACKET | yes | typechecked (with linux/386) and built; int has 32 bits there |
| macOS x86-64, ARM64 | BPF | yes | built only |
| Windows x86-64, ARM64 | Npcap | yes | built only |

The privileges each backend needs are in the README ("Privileges").
