// SPDX-License-Identifier: MIT

// Package interop runs the built profinetctl binary against independent
// PROFINET IO-Device implementations: rt-labs p-net and pnio-rs, the
// adapter images of otfabric/profinet-interop. The tests carry the interop
// build tag; run them with make interop (Docker). The images are local
// builds of profinet-interop (its image-pnet and image-pnio-rs targets),
// since p-net's licence keeps them from being published;
// PROFINETCTL_INTEROP_PNET_IMAGE and PROFINETCTL_INTEROP_PNIO_RS_IMAGE name
// others. Without Docker or an image a test is skipped, unless
// PROFINETCTL_REQUIRE_INTEROP=1, which makes it fail. With
// PROFINETCTL_INTEROP_RESULTS set to a directory, the run writes
// results.json there (otfabric interop-result-v1).
package interop
