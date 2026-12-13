// SPDX-License-Identifier: MIT

//go:build interop

package interop

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

// requireEnv set to 1 turns a missing prerequisite (Docker, an image) into
// a failure: the CI job sets it (otfabric/engineering
// standards/testing.md#prerequisites).
const requireEnv = "PROFINETCTL_REQUIRE_INTEROP"

// toolImage runs profinetctl on the test network; any Linux image will do,
// the binary is static. Pinned by digest (the multi-platform index);
// PROFINETCTL_INTEROP_TOOL_IMAGE names another.
func toolImage() string {
	if v := os.Getenv("PROFINETCTL_INTEROP_TOOL_IMAGE"); v != "" {
		return v
	}
	return "debian:bookworm-slim@sha256:e67eeead736ff7bbe258ef088bff683635c561b1fcfefad0806c1df4ab49ce0e"
}

// peer is an independent IO-Device implementation: an adapter image of
// otfabric/profinet-interop (its docs/CONTAINER_CONTRACT.md: the device
// command, print-capabilities).
type peer struct {
	adapter  string // profinet-interop adapter, e.g. pnet
	station  string // the NameOfStation it is started with
	vendorID float64
}

// image returns PROFINETCTL_INTEROP_<ADAPTER>_IMAGE or the local build
// profinet-interop-<adapter>:dev.
func (p peer) image() string {
	env := "PROFINETCTL_INTEROP_" + strings.ToUpper(strings.ReplaceAll(p.adapter, "-", "_")) + "_IMAGE"
	if v := os.Getenv(env); v != "" {
		return v
	}
	return "profinet-interop-" + p.adapter + ":dev"
}

var (
	setupOnce sync.Once
	setupErr  error // a missing prerequisite: skipped, or failed with requireEnv
	buildErr  error // a failure to build profinetctl: always a failure
	share     string
	goarch    string
)

func docker(ctx context.Context, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "docker", args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return out, fmt.Errorf("docker %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}

// prerequisite skips t for a missing prerequisite, or fails it when
// requireEnv is 1.
func prerequisite(t *testing.T, err error) {
	t.Helper()
	if os.Getenv(requireEnv) == "1" {
		t.Fatalf("%v (%s=1)", err, requireEnv)
	}
	t.Skipf("%v (%s=1 makes this a failure)", err, requireEnv)
}

// setup builds profinetctl for Linux on the Docker host's architecture
// into a temporary directory, once per test binary, with the model file
// of the p-net sample device next to it.
func setup(t *testing.T) {
	t.Helper()
	setupOnce.Do(func() {
		ctx := context.Background()
		arch, err := docker(ctx, "info", "--format", "{{.Architecture}}")
		if err != nil {
			setupErr = fmt.Errorf("Docker is not available: %w", err)
			return
		}
		goarch = map[string]string{"x86_64": "amd64", "amd64": "amd64", "aarch64": "arm64", "arm64": "arm64"}[strings.TrimSpace(string(arch))]
		if goarch == "" {
			setupErr = fmt.Errorf("Docker host architecture %q: no profinetctl build for it here", strings.TrimSpace(string(arch)))
			return
		}
		if share, buildErr = os.MkdirTemp("", "profinetctl-interop-"); buildErr != nil {
			return
		}
		build := exec.Command("go", "build", "-o", filepath.Join(share, "profinetctl"), ".")
		build.Dir = ".."
		build.Env = append(os.Environ(), "GOOS=linux", "GOARCH="+goarch, "CGO_ENABLED=0", "GOWORK=off")
		if out, err := build.CombinedOutput(); err != nil {
			buildErr = fmt.Errorf("build profinetctl: %v: %s", err, out)
			return
		}
		model, err := os.ReadFile("../testdata/pnet-model.json")
		if err != nil {
			buildErr = err
			return
		}
		buildErr = os.WriteFile(filepath.Join(share, "pnet-model.json"), model, 0o644)
	})
	if buildErr != nil {
		t.Fatal(buildErr)
	}
	if setupErr != nil {
		prerequisite(t, setupErr)
	}
}

// net is the Docker network of one test: the peer at .10, profinetctl at
// .3, a fresh container for every command.
type net struct {
	t          *testing.T
	name       string
	prefix     string // "10.a.b."
	mac        string // of profinetctl's container
	containers []string
}

func newNet(t *testing.T) *net {
	t.Helper()
	var b [3]byte
	_, _ = rand.Read(b[:])
	n := &net{t: t, name: fmt.Sprintf("pnctl-it-%x", b), prefix: fmt.Sprintf("10.%d.%d.", 142+int(b[0])%40, b[1])}
	n.mac = fmt.Sprintf("02:42:0a:%02x:%02x:03", 142+int(b[0])%40, b[1])
	if _, err := docker(context.Background(), "network", "create", "--subnet", n.prefix+"0/24", n.name); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		for _, c := range n.containers {
			if t.Failed() {
				if out, err := docker(ctx, "logs", "--tail", "40", c); err == nil {
					t.Logf("logs of %s:\n%s", c, out)
				}
			}
			if _, err := docker(ctx, "rm", "-f", c); err != nil {
				t.Logf("remove %s: %v", c, err)
			}
		}
		if _, err := docker(ctx, "network", "rm", n.name); err != nil {
			t.Logf("remove network %s: %v", n.name, err)
		}
	})
	return n
}

// start runs the device of p on the network and returns once it answers a
// DCP Identify by its station name.
func (n *net) start(p peer) error {
	name := n.name + "-" + p.adapter
	n.containers = append(n.containers, name)
	if _, err := docker(context.Background(), "run", "-d", "--name", name, "--network", n.name, "--ip", n.prefix+"10",
		"--cap-add", "NET_RAW", "--cap-add", "NET_ADMIN", p.image(), "device", "--station", p.station); err != nil {
		return err
	}
	deadline := time.Now().Add(60 * time.Second)
	for {
		out, code, err := n.ctl("identify", "-s", p.station, "--timeout", "1s", "--format", "json")
		if err == nil && code == 0 {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("%s did not answer identify -s %s within 60 s: exit %d, %v: %s", p.adapter, p.station, code, err, out)
		}
		time.Sleep(time.Second)
	}
}

// ctl runs profinetctl with args on the network and returns its stdout
// and exit code; err is a failure to run it at all.
func (n *net) ctl(args ...string) (stdout []byte, code int, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "docker", append([]string{"run", "--rm", "--network", n.name, "--ip", n.prefix + "3",
		"--mac-address", n.mac, "--cap-add", "NET_RAW", "--cap-add", "NET_ADMIN", "-v", share + ":/w", toolImage(),
		"/w/profinetctl", "-i", "eth0"}, args...)...)
	var out, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &stderr
	err = cmd.Run()
	var exit *exec.ExitError
	switch {
	case err == nil:
		return out.Bytes(), 0, nil
	case errors.As(err, &exit) && exit.ExitCode() < 125:
		// 125 and above are docker run's own failures.
		return out.Bytes(), exit.ExitCode(), nil
	default:
		return out.Bytes(), -1, fmt.Errorf("docker run profinetctl %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
}

// scenario is one command line, the exit code docs/exitcodes.md gives
// for the outcome, and a check of its JSON result (nil: none).
type scenario struct {
	feature string // the last part of the scenario ID
	args    []string
	code    int
	check   func(r map[string]any) error
}

// field returns the value at path in a decoded JSON document: object keys,
// or ints for array elements.
func field(v any, path ...any) any {
	for _, p := range path {
		switch k := p.(type) {
		case string:
			m, _ := v.(map[string]any)
			v = m[k]
		case int:
			a, _ := v.([]any)
			if k >= len(a) {
				return nil
			}
			v = a[k]
		}
	}
	return v
}

func want(ok bool, format string, args ...any) error {
	if ok {
		return nil
	}
	return fmt.Errorf(format, args...)
}

// common are the scenarios every peer runs: DCP and Read Implicit.
func common(p peer) []scenario {
	s := p.station
	return []scenario{
		{"dcp.discover", []string{"discover", "--wait", "2s"}, 0, func(r map[string]any) error {
			for _, d := range field(r, "devices").([]any) {
				if field(d, "name_of_station") == s && field(d, "vendor_id") == p.vendorID {
					return nil
				}
			}
			return fmt.Errorf("no device %s with vendor ID %#x in devices", s, int(p.vendorID))
		}},
		{"dcp.identify", []string{"identify", "-s", s}, 0, func(r map[string]any) error {
			return want(field(r, "device", "name_of_station") == s && field(r, "device", "vendor_id") == p.vendorID,
				"device %v", field(r, "device"))
		}},
		{"rpc.im-read", []string{"im", "read", "-s", s}, 0, func(r map[string]any) error {
			return want(field(r, "records", 0, "record") == "I&M0" && field(r, "records", 0, "im0", "vendor_id") == p.vendorID,
				"records %v", field(r, "records"))
		}},
		{"rpc.record-read", []string{"record", "read", "-s", s, "--index", "0xF841"}, 0, func(r map[string]any) error {
			l, _ := field(r, "length").(float64)
			return want(field(r, "index") == float64(0xF841) && l > 0 && field(r, "data") != "", "PDRealData %v", r)
		}},
		{"dcp.signal", []string{"signal", "-s", s}, 0, nil},
	}
}

// peers are the independent implementations, each with the scenarios of
// what it supports, as observed against the profinet-interop images.
var peers = []struct {
	peer
	name      string // implementation name in the results
	scenarios []scenario
}{
	{peer: peer{adapter: "pnet", station: "pnet-dut", vendorID: 0x0493}, name: "p-net", scenarios: []scenario{
		{"rpc.device-info", []string{"device", "info", "-s", "pnet-dut"}, 0, func(r map[string]any) error {
			m, _ := field(r, "modules").([]any)
			return want(field(r, "api_discovery") == "apidata" && len(m) > 0, "api_discovery %v, %d modules", field(r, "api_discovery"), len(m))
		}},
		{"rpc.diagnostics", []string{"diagnostics", "-s", "pnet-dut"}, 0, func(r map[string]any) error {
			e, ok := field(r, "entries").([]any)
			return want(ok && len(e) == 0, "entries %v", field(r, "entries"))
		}},
		// An AR with the model of the p-net sample application: the cyclic
		// exchange reaches Running and ends with the release at --duration.
		{"cm.connect", []string{"connect", "-s", "pnet-dut", "--model", "/w/pnet-model.json", "--reduction-ratio", "8",
			"--data-hold-factor", "10", "--watchdog-factor", "10", "--duration", "2s"}, 0, nil},
	}},
	// pnio-rs v0.2.0 answers neither APIData (0xF821) nor
	// RealIdentificationData (0xF000) nor the diagnosis (0xF80C): invalid
	// index (capabilities: diagnosisRecords false). profinetctl reports the
	// first two as a partial result (exit 7), the last as the device's
	// refusal (exit 6), as docs/exitcodes.md has them.
	{peer: peer{adapter: "pnio-rs", station: "rs-dut", vendorID: 0xFFFF}, name: "pnio-rs", scenarios: []scenario{
		{"rpc.device-info-partial", []string{"device", "info", "-s", "rs-dut"}, 7, func(r map[string]any) error {
			e, _ := field(r, "errors").([]any)
			return want(field(r, "api_discovery") == "unavailable" && len(e) > 0 && field(r, "im0", "vendor_id") == float64(0xFFFF),
				"api_discovery %v, errors %v", field(r, "api_discovery"), e)
		}},
		{"rpc.diagnostics-refused", []string{"diagnostics", "-s", "rs-dut"}, 6, func(r map[string]any) error {
			msg, _ := field(r, "error", "message").(string)
			return want(field(r, "error", "kind") == "refused" && field(r, "error", "code") == "pnio_error" && strings.Contains(msg, "index 0xF80C"),
				"error %v", field(r, "error"))
		}},
	}},
}

// The commands of profinetctl against each independent IO-Device: exit
// codes and JSON results. The name set runs last: it renames the device
// and back.
func TestCommandsAgainstIndependentDevices(t *testing.T) {
	for _, p := range peers {
		t.Run(p.adapter, func(t *testing.T) {
			setup(t)
			if _, err := docker(context.Background(), "image", "inspect", p.image()); err != nil {
				prerequisite(t, fmt.Errorf("image %s (profinet-interop's make image-%s): %w", p.image(), p.adapter, err))
			}
			impl := describe(t, p.name, p.image())
			n := newNet(t)
			scenarios := append(common(p.peer), p.scenarios...)
			scenarios = append(scenarios, scenario{"dcp.name-set", nil, 0, nil})
			if err := n.start(p.peer); err != nil {
				for _, s := range scenarios {
					record(impl, s.feature, "infra-error", 0, err.Error())
				}
				t.Fatal(err)
			}
			for _, s := range scenarios {
				t.Run(s.feature, func(t *testing.T) {
					begin := time.Now()
					var err error
					if s.args == nil {
						err = n.renameAndBack(p.station)
					} else {
						err = n.run(s)
					}
					outcome, reason := "pass", ""
					if err != nil {
						outcome, reason = "fail", err.Error()
						t.Error(err)
					}
					record(impl, s.feature, outcome, time.Since(begin), reason)
				})
			}
		})
	}
}

// run runs s with --format json and checks its exit code and result.
func (n *net) run(s scenario) error {
	out, code, err := n.ctl(append(s.args, "--format", "json")...)
	if err != nil {
		return err
	}
	if code != s.code {
		return fmt.Errorf("profinetctl %s: exit %d, want %d\n%s", strings.Join(s.args, " "), code, s.code, out)
	}
	if s.check == nil {
		return nil
	}
	var r map[string]any
	if err := json.Unmarshal(out, &r); err != nil {
		return fmt.Errorf("profinetctl %s: the result is not one JSON object: %v\n%s", strings.Join(s.args, " "), err, out)
	}
	if err := s.check(r); err != nil {
		return fmt.Errorf("profinetctl %s: %w", strings.Join(s.args, " "), err)
	}
	return nil
}

// renameAndBack sets a new NameOfStation, finds the device by it, and
// sets the old one again.
func (n *net) renameAndBack(station string) error {
	renamed := station + "-renamed"
	for _, s := range []scenario{
		{args: []string{"name", "set", renamed, "-s", station}},
		{args: []string{"identify", "-s", renamed}, check: func(r map[string]any) error {
			return want(field(r, "device", "name_of_station") == renamed, "device %v", field(r, "device"))
		}},
		{args: []string{"name", "set", station, "-s", renamed}},
		{args: []string{"identify", "-s", station}},
	} {
		if err := n.run(s); err != nil {
			return err
		}
	}
	return nil
}

// --- results (otfabric interop-result-v1) --------------------------------

type implementation struct {
	Name        string `json:"name"`
	Upstream    string `json:"upstream,omitempty"`
	Version     string `json:"version"`
	Revision    string `json:"revision,omitempty"`
	Image       string `json:"image,omitempty"`
	License     string `json:"license,omitempty"`
	Independent bool   `json:"independent"`
}

type result struct {
	ID         string            `json:"id"`
	Suite      string            `json:"suite"`
	Feature    string            `json:"feature"`
	Roles      map[string]string `json:"roles"`
	Platform   string            `json:"platform"`
	Outcome    string            `json:"outcome"`
	DurationMs int64             `json:"durationMs"`
	Reason     string            `json:"reason,omitempty"`
}

var results struct {
	sync.Mutex
	started time.Time
	impls   []implementation
	list    []result
}

// describe returns the implementation an image holds, from its
// print-capabilities document, and adds it to the results. The image is
// named by its local image ID: the profinet-interop images are built
// locally, not pulled by a registry digest.
func describe(t *testing.T, name, img string) implementation {
	t.Helper()
	ctx := context.Background()
	out, err := docker(ctx, "run", "--rm", img, "print-capabilities")
	if err != nil {
		t.Fatal(err)
	}
	var c struct {
		License  string `json:"license"`
		Upstream struct {
			Name     string `json:"name"`
			Version  string `json:"version"`
			Revision string `json:"revision"`
		} `json:"upstream"`
	}
	if err := json.Unmarshal(out, &c); err != nil {
		t.Fatalf("print-capabilities of %s: %v\n%s", img, err, out)
	}
	impl := implementation{Name: name, Upstream: c.Upstream.Name, Version: c.Upstream.Version, Revision: c.Upstream.Revision,
		License: c.License, Independent: true}
	if id, err := docker(ctx, "image", "inspect", "--format", "{{.Id}}", img); err == nil {
		ref := img
		if i := strings.LastIndex(ref, "@"); i >= 0 {
			ref = ref[:i]
		}
		impl.Image = ref + "@" + strings.TrimSpace(string(id))
	}
	results.Lock()
	results.impls = append(results.impls, impl)
	results.Unlock()
	return impl
}

func record(impl implementation, feature, outcome string, d time.Duration, reason string) {
	results.Lock()
	defer results.Unlock()
	results.list = append(results.list, result{
		ID:    "profinetctl." + strings.ReplaceAll(strings.ToLower(impl.Name), " ", "-") + "." + feature,
		Suite: "interop", Feature: feature,
		Roles:    map[string]string{"controller": "profinetctl", "device": impl.Name},
		Platform: "linux/" + goarch, Outcome: outcome, DurationMs: d.Milliseconds(), Reason: reason,
	})
}

func TestMain(m *testing.M) {
	results.started = time.Now().UTC()
	code := m.Run()
	if dir := os.Getenv("PROFINETCTL_INTEROP_RESULTS"); dir != "" && len(results.list) > 0 {
		if err := writeResults(filepath.Join(dir, "results.json")); err != nil {
			fmt.Fprintln(os.Stderr, "write results:", err)
			code = 1
		}
	}
	if share != "" {
		_ = os.RemoveAll(share)
	}
	os.Exit(code)
}

var reVersion = regexp.MustCompile(`^v?\d+\.\d+\.\d+$`)

func gitOutput(args ...string) string {
	out, err := exec.Command("git", append([]string{"-C", ".."}, args...)...).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func writeResults(path string) error {
	results.Lock()
	defer results.Unlock()
	summary := map[string]int{"pass": 0, "fail": 0, "unsupported": 0, "not-tested": 0, "known-difference": 0, "infra-error": 0}
	for _, r := range results.list {
		summary[r.Outcome]++
	}
	sha := os.Getenv("GITHUB_SHA")
	if sha == "" {
		sha = gitOutput("rev-parse", "HEAD")
	}
	version := gitOutput("describe", "--tags", "--always", "--dirty")
	if version == "" {
		version = "dev"
	}
	doc := map[string]any{
		"schemaVersion":   "1.0",
		"repository":      "otfabric/profinetctl",
		"gitSha":          sha,
		"startedAt":       results.started.Format(time.RFC3339),
		"finishedAt":      time.Now().UTC().Format(time.RFC3339),
		"gate":            "profinetctl",
		"host":            map[string]string{"os": runtime.GOOS, "arch": runtime.GOARCH},
		"implementations": append([]implementation{{Name: "profinetctl", Version: version, Independent: false}}, results.impls...),
		"summary":         summary,
		"results":         results.list,
		"reproduce":       "PROFINETCTL_REQUIRE_INTEROP=1 make interop",
	}
	// The profinet-interop release the images were built from, when the
	// caller says (CI: the ref it checks out).
	if v := os.Getenv("PROFINETCTL_INTEROP_REF"); reVersion.MatchString(v) {
		doc["interopVersion"] = v
	}
	b, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o644)
}
