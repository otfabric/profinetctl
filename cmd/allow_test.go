// SPDX-License-Identifier: MIT

package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"slices"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/otfabric/go-profinet/controller"
	"github.com/otfabric/go-profinet/dcp"
	"github.com/otfabric/go-profinet/ethernet"
	"github.com/otfabric/go-profinet/rpc"

	"github.com/otfabric/profinetctl/internal/errs"
)

func TestParseOperation(t *testing.T) {
	t.Parallel()
	for _, o := range operations {
		for _, s := range []string{o.String(), " " + strings.ToUpper(o.String()) + " "} {
			if got, err := parseOperation(s); err != nil || got != o {
				t.Fatalf("%q: %v %v", s, got, err)
			}
		}
	}
	if _, err := parseOperation("release"); err == nil || !strings.Contains(err.Error(), "connect, read, read-implicit") {
		t.Fatalf("release: %v", err)
	}
}

func TestParseIndexRange(t *testing.T) {
	t.Parallel()
	for s, want := range map[string]controller.IndexRange{
		"0xAFF0":        {First: 0xAFF0, Last: 0xAFF0},
		"16":            {First: 16, Last: 16},
		"0xAFF0-0xAFFF": {First: 0xAFF0, Last: 0xAFFF},
		" 1 - 0xFFFF ":  {First: 1, Last: 0xFFFF},
		"0-0":           {},
	} {
		if got, err := parseIndexRange(s); err != nil || got != want {
			t.Fatalf("%q: %+v %v", s, got, err)
		}
	}
	for _, s := range []string{"", "x", "0x10000", "-1", "1-", "2-1", "0xAFFF-0xAFF0", "1-2-3"} {
		if _, err := parseIndexRange(s); err == nil {
			t.Fatalf("%q accepted", s)
		}
	}
}

func TestParseBlock(t *testing.T) {
	t.Parallel()
	for _, b := range namedBlocks {
		if got, err := parseBlock(strings.ToLower(b.String())); err != nil || got != b {
			t.Fatalf("%s: %v %v", b, got, err)
		}
	}
	for s, want := range map[string]dcp.BlockID{
		"2/2":       dcp.DeviceName,
		"0x01/0x2":  dcp.IPParameter,
		"DHCP/12":   dcp.DHCPHostName,
		"dhcp/61":   dcp.DHCPClientID,
		"ip/3":      dcp.IPFullSuite,
		"Device/2":  dcp.DeviceName,
		"Control/6": dcp.CtrlReset,
		"7/1":       dcp.NewBlockID(dcp.OptionNMEDomain, 1),
	} {
		if got, err := parseBlock(s); err != nil || got != want {
			t.Fatalf("%q: %v %v", s, got, err)
		}
	}
	for _, s := range []string{"", "Device", "Name", "Foo/1", "2/256", "256/1", "2/x", "All"} {
		if _, err := parseBlock(s); err == nil {
			t.Fatalf("%q accepted", s)
		}
	}
}

func TestSplitValues(t *testing.T) {
	t.Parallel()
	if got, err := splitValues("x", []string{"read, write", " connect"}); err != nil || !slices.Equal(got, []string{"read", "write", "connect"}) {
		t.Fatalf("%q %v", got, err)
	}
	// An empty value would lift the restriction the flag asks for.
	for _, v := range []string{"", " ", "read,", ",read", "read,,write"} {
		if got, err := splitValues("x", []string{"read", v}); err == nil || kindCode(t, err) != "invalid_input/invalid_input" {
			t.Fatalf("%q: %q %v", v, got, err)
		}
	}
}

// kindCode returns the kind and code of a typed error.
func kindCode(t *testing.T, err error) string {
	t.Helper()
	e, ok := errs.As(err)
	if !ok {
		t.Fatalf("untyped error %v", err)
	}
	return string(e.Kind) + "/" + e.Code
}

func TestAllowFlagsBuild(t *testing.T) {
	t.Parallel()
	if l, err := (&allowFlags{}).build(); l != nil || err != nil {
		t.Fatalf("no flags: %+v %v", l, err)
	}
	l, err := (&allowFlags{nothing: true}).build()
	if err != nil || l == nil || len(l.Operations) != 0 {
		t.Fatalf("nothing: %+v %v", l, err)
	}
	l, err = (&allowFlags{
		operations:   []string{"read-implicit,write", "dcp-set"},
		readIndexes:  []string{"0xAFF0-0xAFFF", "0xF000"},
		writeIndexes: []string{"0x10"},
		dcpBlocks:    []string{"Device/NameOfStation,IP/Parameter"},
	}).build()
	if err != nil || !slices.Equal(l.Operations, []controller.Operation{controller.OpReadImplicit, controller.OpWrite, controller.OpDCPSet}) ||
		!slices.Equal(l.ReadIndexes, []controller.IndexRange{{First: 0xAFF0, Last: 0xAFFF}, {First: 0xF000, Last: 0xF000}}) ||
		!slices.Equal(l.WriteIndexes, []controller.IndexRange{{First: 0x10, Last: 0x10}}) ||
		!slices.Equal(l.DCPBlocks, []dcp.BlockID{dcp.DeviceName, dcp.IPParameter}) {
		t.Fatalf("lists: %+v %v", l, err)
	}
	for _, c := range []struct {
		f    allowFlags
		want string
	}{
		{allowFlags{nothing: true, operations: []string{"read"}}, "usage/invalid_flag_combination"},
		{allowFlags{nothing: true, file: "x.json"}, "usage/invalid_flag_combination"},
		{allowFlags{file: "x.json", operations: []string{"read"}}, "usage/invalid_flag_combination"},
		{allowFlags{readIndexes: []string{"1"}}, "usage/invalid_flag_combination"},
		{allowFlags{operations: []string{"write"}, readIndexes: []string{"1"}}, "usage/invalid_flag_combination"},
		{allowFlags{operations: []string{"read"}, writeIndexes: []string{"1"}}, "usage/invalid_flag_combination"},
		{allowFlags{operations: []string{"write"}, dcpBlocks: []string{"IP/Parameter"}}, "usage/invalid_flag_combination"},
		{allowFlags{operations: []string{"nope"}}, "invalid_input/invalid_input"},
		{allowFlags{operations: []string{""}}, "invalid_input/invalid_input"},
		{allowFlags{operations: []string{"read"}, readIndexes: []string{""}}, "invalid_input/invalid_input"},
		{allowFlags{operations: []string{"write"}, writeIndexes: []string{""}}, "invalid_input/invalid_input"},
		{allowFlags{operations: []string{"dcp-set"}, dcpBlocks: []string{""}}, "invalid_input/invalid_input"},
		{allowFlags{fileGiven: true}, "invalid_input/invalid_input"},
		{allowFlags{operations: []string{"read"}, readIndexes: []string{"2-1"}}, "invalid_input/invalid_input"},
		{allowFlags{operations: []string{"write"}, writeIndexes: []string{"x"}}, "invalid_input/invalid_input"},
		{allowFlags{operations: []string{"dcp-set"}, dcpBlocks: []string{"x"}}, "invalid_input/invalid_input"},
	} {
		if _, err := c.f.build(); err == nil || kindCode(t, err) != c.want {
			t.Fatalf("%+v: %v, want %s", c.f, err, c.want)
		}
	}
	// A read range with read alone is enough.
	if _, err := (&allowFlags{operations: []string{"read"}, readIndexes: []string{"1"}}).build(); err != nil {
		t.Fatal(err)
	}
}

func TestReadAllowFile(t *testing.T) {
	t.Parallel()
	file := func(s string) string { return writeFile(t, "allow.json", []byte(s)) }
	l, err := (&allowFlags{file: file(`{
		"operations": ["read", "read-implicit", "write", "dcp-set"],
		"read_indexes": [{"first": "0xAFF0", "last": "0xAFFF"}, {"first": 61440}],
		"write_indexes": [{"first": 16, "last": "0x20"}],
		"dcp_blocks": ["Device/NameOfStation", "1/2"]
	}`)}).build()
	if err != nil || len(l.Operations) != 4 ||
		!slices.Equal(l.ReadIndexes, []controller.IndexRange{{First: 0xAFF0, Last: 0xAFFF}, {First: 0xF000, Last: 0xF000}}) ||
		!slices.Equal(l.WriteIndexes, []controller.IndexRange{{First: 0x10, Last: 0x20}}) ||
		!slices.Equal(l.DCPBlocks, []dcp.BlockID{dcp.DeviceName, dcp.IPParameter}) {
		t.Fatalf("file: %+v %v", l, err)
	}
	if _, err := (&allowFlags{file: file(`{"operations":["connect"]}` + "\n")}).build(); err != nil {
		t.Fatalf("trailing newline: %v", err)
	}
	if _, err := (&allowFlags{file: t.TempDir() + "/none.json"}).build(); err == nil || kindCode(t, err) != "invalid_input/input_file_open_failed" {
		t.Fatalf("missing file: %v", err)
	}
	for _, s := range []string{
		``,
		`[`,
		`{"operations": ["read"], "extra": 1}`,
		`{"operations": ["read"]} {}`,
		`{"operations": ["nope"]}`,
		`{"operations": []}`,
		`{}`,
		`{"operations": ["read"], "read_indexes": [{"last": 1}]}`,
		`{"operations": ["read"], "read_indexes": [{"first": 2, "last": 1}]}`,
		`{"operations": ["read"], "read_indexes": [{"first": "x"}]}`,
		`{"operations": ["read"], "read_indexes": [{"first": 70000}]}`,
		`{"operations": ["read"], "read_indexes": [{"first": true}]}`,
		`{"operations": ["write"], "write_indexes": [{"first": -1}]}`,
		`{"operations": ["write"], "write_indexes": [{"first": 2, "last": 1}]}`,
		`{"operations": ["write"], "read_indexes": [{"first": 1}]}`,
		`{"operations": ["dcp-set"], "dcp_blocks": ["nope"]}`,
		`{"operations": ["dcp-set"], "dcp_blocks": []}`,
		`{"operations": ["read"], "read_indexes": []}`,
		`{"operations": ["read"], "Read_Indexes": null}`,
		`{"operations": ["write"], "write_indexes": [ ]}`,
		`{"operations": ["write"], "write_indexes": [{"first": 16, "last": 65535}], "write_indexes": [{"first": 16}]}`,
		`{"operations": ["write"], "write_indexes": [{"first": 16, "last": 17, "Last": 65535}]}`,
		`{"operations": ["read"], "Operations": ["write"]}`,
		`{"operations": ["read"], "dcp_blocks": ["IP/Parameter"]}`,
	} {
		if _, err := (&allowFlags{file: file(s)}).build(); err == nil || kindCode(t, err) != "invalid_input/invalid_input" {
			t.Fatalf("%s: %v", s, err)
		}
	}
	if _, err := (&allowFlags{file: file(`{"operations": []}`)}).build(); !strings.Contains(err.Error(), "--allow-nothing") {
		t.Fatalf("empty list: %v", err)
	}
}

// A document that ends or breaks anywhere is an error.
func TestRepeatedKeyMalformed(t *testing.T) {
	t.Parallel()
	for _, s := range []string{``, `{`, `{1: 2}`, `{"a"`, `{"a": `, `{"a": [`, `{"a": [1`, `{"a": {"b": }}`, `{"a": 1]`} {
		if err := repeatedKey(json.NewDecoder(strings.NewReader(s))); err == nil {
			t.Errorf("%q: no error", s)
		}
	}
	for _, s := range []string{`null`, `1`, `[]`, `{"a": {"b": 1}, "c": [{"b": 1}, {"b": 2}]}`} {
		if err := repeatedKey(json.NewDecoder(strings.NewReader(s))); err != nil {
			t.Errorf("%q: %v", s, err)
		}
	}
}

func TestPolicyDCPList(t *testing.T) {
	t.Parallel()
	var p policy
	if p.dcpList() != nil {
		t.Fatal("no list: a DCP list")
	}
	p.setList(&controller.Allowlist{Operations: []controller.Operation{controller.OpRead, controller.OpDCPSet}})
	if p.dcpList() != nil {
		t.Fatal("dcp-set without blocks: restricted")
	}
	p.setList(&controller.Allowlist{Operations: []controller.Operation{controller.OpDCPSet}, DCPBlocks: []dcp.BlockID{dcp.DeviceName}})
	if s := p.dcpList(); s == nil || !slices.Equal(s.Blocks, []dcp.BlockID{dcp.DeviceName}) || s.Refused == nil {
		t.Fatalf("blocks: %+v", s)
	}
	p.setList(&controller.Allowlist{Operations: []controller.Operation{controller.OpRead}})
	if s := p.dcpList(); s == nil || len(s.Blocks) != 0 {
		t.Fatalf("no dcp-set: %+v", s)
	}
	p.setList(nil)
	if p.list != nil {
		t.Fatal("nil list kept")
	}
}

func TestPolicyComplete(t *testing.T) {
	t.Parallel()
	var p policy
	plain := errors.New("plain")
	if p.complete(plain) != plain || p.complete(nil) != nil {
		t.Fatal("not a policy error changed")
	}
	other := errs.New(errs.KindTimeout, errs.CodeRequestTimeout, "t", nil)
	if p.complete(other) != other || other.Policy != nil {
		t.Fatal("other kind changed")
	}
	mac := ethernet.MAC{2, 0, 0, 0, 0, 9}
	p.resolve(dcp.Identity{NameOfStation: "dev-a", MAC: mac})
	e := policyDenied("x", &controller.NotAllowedError{Op: controller.OpConnect})
	_ = p.complete(e)
	if e.Policy.Target != (errs.PolicyTarget{Station: "dev-a", MAC: mac.String()}) {
		t.Fatalf("resolved: %+v", e.Policy.Target)
	}
	p.refused(controller.Refusal{Op: controller.OpRead, Addr: &net.UDPAddr{IP: net.IPv4(192, 168, 0, 7), Port: rpc.Port}})
	e = policyDenied("x", &controller.NotAllowedError{Op: controller.OpRead, Record: controller.Record{Slot: 1, Subslot: 2, Index: 3}})
	_ = p.complete(e)
	if e.Policy.Target != (errs.PolicyTarget{Station: "dev-a", MAC: mac.String(), IP: "192.168.0.7"}) ||
		*e.Policy.Record != (errs.PolicyRecord{Slot: 1, Subslot: 2, Index: 3}) || e.Policy.Operation != "read" {
		t.Fatalf("refusal: %+v %+v", e.Policy, e.Policy.Record)
	}
	other2 := ethernet.MAC{2, 0, 0, 0, 0, 8}
	p.dcpRefused(dcp.SetRefusal{Dst: other2, Block: dcp.DeviceName})
	e = policyDenied("x", fmt.Errorf("w: %w", &dcp.NotAllowedError{Block: dcp.DeviceName}))
	e.Policy.Target.Station = "given"
	_ = p.complete(e)
	if e.Policy.Target != (errs.PolicyTarget{Station: "given", MAC: other2.String()}) {
		t.Fatalf("dcp: %+v", e.Policy.Target)
	}
	if e.Policy.Operation != "dcp-set" || e.Policy.Block != "Device/NameOfStation" || e.Policy.Record != nil {
		t.Fatalf("dcp: %+v", e.Policy)
	}
	if !strings.HasSuffix(e.Message, "; nothing was sent") || e.Kind != errs.KindPolicyDenied || e.Code != errs.CodePolicyDenied {
		t.Fatalf("error %+v", e)
	}
}

func TestPolicyRecordClientRefusesAnInvalidList(t *testing.T) {
	t.Parallel()
	p := policy{list: &controller.Allowlist{Operations: []controller.Operation{99}}}
	defer func() {
		if r := recover(); r == nil || !strings.Contains(fmt.Sprint(r), "allow-list") {
			t.Fatalf("recovered %v", r)
		}
	}()
	p.recordClient(&app{}, nil, nil, rpc.NilUUID)
}

// policyError is the JSON error of a refusal.
type policyError struct {
	Error struct {
		Kind, Code, Message, Reason, Operation, Block string
		Record                                        *struct{ API, Slot, Subslot, Index int }
		Target                                        *struct{ Station, MAC, IP string }
	}
}

// refused runs profinetctl, which must exit 12, and decodes its JSON error.
func (n *testNet) refused(args ...string) policyError {
	n.t.Helper()
	out, errOut, code := n.run(append(args, "--format", "json")...)
	if code != errs.ExitPolicyDenied {
		n.t.Fatalf("profinetctl %s: exit %d, want 12\nstdout: %s\nstderr: %s", strings.Join(args, " "), code, out, errOut)
	}
	var e policyError
	if err := json.Unmarshal([]byte(out), &e); err != nil {
		n.t.Fatalf("%v\n%s", err, out)
	}
	if e.Error.Kind != "policy_denied" || e.Error.Code != "policy_denied" || e.Error.Reason != "policy_denied" {
		n.t.Fatalf("error %+v", e.Error)
	}
	return e
}

func TestAllowListRefusesRecords(t *testing.T) {
	t.Parallel()
	n := newTestNet(t)
	d := n.device("dev-a", "192.168.0.10")
	base := []string{"-i", "pn0", "record", "read", "-s", "dev-a"}
	e := n.refused(append(base, "--index", "0xAFF0", "--allow-operation", "read-implicit", "--allow-read-index", "0xF000-0xF0FF")...)
	if e.Error.Operation != "read-implicit" || e.Error.Record == nil || e.Error.Record.Index != 0xAFF0 || e.Error.Record.Subslot != 1 ||
		e.Error.Target == nil || e.Error.Target.Station != "dev-a" || e.Error.Target.MAC != d.mac.String() || e.Error.Target.IP != "192.168.0.10" {
		t.Fatalf("record read: %+v %+v %+v", e.Error, e.Error.Record, e.Error.Target)
	}
	// Inside the range, and without index ranges: read.
	n.ok(append(base, "--index", "0xF000", "--allow-operation", "read-implicit", "--allow-read-index", "0xF000-0xF0FF")...)
	n.ok(append(base, "--index", "0xAFF0", "--allow-operation", "read-implicit")...)
	n.ok(append(base, "--index", "0xAFF0", "--allow-list-file", writeFile(t, "a.json", []byte(`{"operations":["read-implicit"],"read_indexes":[{"first":"0xAFF0"}]}`)))...)
	// I&M0 refused: the fatal error keeps the refusal.
	e = n.refused("-i", "pn0", "im", "read", "-s", "dev-a", "--allow-operation", "read")
	if e.Error.Operation != "read-implicit" || e.Error.Record == nil || e.Error.Record.Index != 0xAFF0 || !strings.HasPrefix(e.Error.Message, "I&M0: ") {
		t.Fatalf("im read: %+v", e.Error)
	}
	// A write in a device access AR needs its Connect; nothing reaches the device.
	write := []string{"-i", "pn0", "record", "write", "-s", "dev-a", "--slot", "2", "--subslot", "1", "--index", "0x10", "--data", "0003"}
	if e = n.refused(append(write, "--allow-operation", "write")...); e.Error.Operation != "connect" {
		t.Fatalf("record write: %+v", e.Error)
	}
	if e = n.refused(append(write, "--allow-operation", "connect,write", "--allow-write-index", "0x11-0x20")...); e.Error.Operation != "write" || e.Error.Record.Index != 0x10 || e.Error.Record.Slot != 2 {
		t.Fatalf("record write range: %+v", e.Error)
	}
	if w := d.h.recordWrites(); len(w) != 0 {
		t.Fatalf("the device stored %v", w)
	}
	n.ok(append(write, "--allow-operation", "connect", "--allow-operation", "write", "--allow-write-index", "0x10")...)
	if w := d.h.recordWrites(); len(w) != 1 {
		t.Fatalf("the device stored %v", w)
	}
	// Text: one error line, exit 12.
	out, errOut, code := n.run(append(base, "--index", "0xAFF0", "--allow-nothing")...)
	if code != 12 || out != "" || !strings.HasPrefix(errOut, "error: read 0/0/0x0001 index 0xAFF0: ") || !strings.HasSuffix(errOut, "; nothing was sent\n") {
		t.Fatalf("text: %d %q %q", code, out, errOut)
	}
}

func TestAllowListRefusesDCPSets(t *testing.T) {
	t.Parallel()
	n := newTestNet(t)
	d := n.device("dev-a", "192.168.0.10")
	e := n.refused("-i", "pn0", "signal", "-s", "dev-a", "--allow-nothing")
	if e.Error.Operation != "dcp-set" || e.Error.Block != "Control/Signal" || e.Error.Target.MAC != d.mac.String() || e.Error.Target.Station != "dev-a" {
		t.Fatalf("signal: %+v %+v", e.Error, e.Error.Target)
	}
	e = n.refused("-i", "pn0", "name", "set", "renamed", "--mac", d.mac.String(), "--allow-operation", "dcp-set", "--allow-dcp-block", "Control/Signal")
	if e.Error.Block != "Device/NameOfStation" {
		t.Fatalf("name set: %+v", e.Error)
	}
	// Identify and Get are not covered.
	n.ok("-i", "pn0", "name", "get", "-s", "dev-a", "--allow-nothing")
	n.ok("-i", "pn0", "discover", "--wait", "200ms", "--allow-nothing")
	d.h.mu.Lock()
	signals := d.h.signals
	d.h.mu.Unlock()
	if signals != 0 {
		t.Fatalf("%d signals reached the device", signals)
	}
	n.ok("-i", "pn0", "signal", "-s", "dev-a", "--allow-operation", "dcp-set", "--allow-dcp-block", "Control/Signal")
	n.ok("-i", "pn0", "signal", "-s", "dev-a", "--allow-operation", "dcp-set")
	d.h.mu.Lock()
	signals = d.h.signals
	d.h.mu.Unlock()
	if signals != 2 {
		t.Fatalf("%d signals, want 2", signals)
	}
}

func TestAllowListRefusesTheAR(t *testing.T) {
	t.Parallel()
	synctest.Test(t, testAllowListRefusesTheAR)
}

func testAllowListRefusesTheAR(t *testing.T) {
	n := newTestNet(t)
	d := n.device("dev-a", "192.168.0.10")
	gf := gsdmlFile(t)
	e := n.refused("-i", "pn0", "ar", "-s", "dev-a", "--gsdml", gf, "--allow-operation", "read")
	if e.Error.Operation != "connect" || e.Error.Target == nil || e.Error.Target.Station != "dev-a" || e.Error.Target.MAC != d.mac.String() {
		t.Fatalf("ar: %+v %+v", e.Error, e.Error.Target)
	}
	e = n.refused("-i", "pn0", "connect", "-s", "dev-a", "--gsdml", gf, "--param", "2:1:0x10:0003", "--duration", "200ms",
		"--allow-operation", "connect,write,prm-end", "--allow-write-index", "0x11")
	if e.Error.Operation != "write" || e.Error.Record == nil || e.Error.Record.Index != 0x10 {
		t.Fatalf("connect: %+v", e.Error)
	}
	e = n.refused("-i", "pn0", "connect", "-s", "dev-a", "--gsdml", gf, "--duration", "200ms", "--assign-ip", "192.168.0.10/24",
		"--allow-operation", "connect,write,prm-end")
	if e.Error.Operation != "dcp-set" || e.Error.Block != "IP/Parameter" {
		t.Fatalf("assign-ip: %+v", e.Error)
	}
	out := n.ok("-i", "pn0", "connect", "-s", "dev-a", "--gsdml", gf, "--duration", "300ms", "--allow-operation", "connect,write,prm-end")
	if !strings.Contains(out, "summary") {
		t.Fatalf("connect:\n%s", out)
	}
}

// TestAllowListRefusesTheReparameterization: a --reparam the allow-list
// refuses (no prm-begin) is a reparameterized event with the refusal; the
// AR runs on, nothing of it reaches the device, and the refusal names the
// device. A --reparam it allows is written.
func TestAllowListRefusesTheReparameterization(t *testing.T) {
	t.Parallel()
	synctest.Test(t, testAllowListRefusesTheReparameterization)
}

func testAllowListRefusesTheReparameterization(t *testing.T) {
	n := newTestNet(t)
	d := n.device("dev-a", "192.168.0.10")
	gf := gsdmlFile(t)
	base := []string{"-i", "pn0", "connect", "-s", "dev-a", "--gsdml", gf, "--param", "2:1:0x10:0003",
		"--reparam", "2:1:0x10:0009", "--reparam-after", "200ms", "--duration", "1500ms", "--format", "json",
		"--allow-write-index", "0x10"}
	reparam := func(out string) (map[string]any, map[string]any) {
		t.Helper()
		var re, sum map[string]any
		for _, e := range jsonLines(t, out) {
			switch e["event"] {
			case "reparameterized":
				re = e
			case "summary":
				sum = e
			}
		}
		if re == nil || sum == nil {
			t.Fatalf("no reparameterized event or summary\n%s", out)
		}
		return re, sum
	}
	re, sum := reparam(n.ok(append(base, "--allow-operation", "connect,write,prm-end")...))
	msg, _ := re["error"].(string)
	if !strings.Contains(msg, "re-parameterize") || !strings.Contains(msg, "not allowed") || !strings.Contains(msg, "dev-a") {
		t.Fatalf("refused reparameterized event %v", re)
	}
	if sum["state"] != "Running" || sum["stats"].(map[string]any)["aborts"] != float64(0) {
		t.Fatalf("the AR did not run on: %v", sum)
	}
	if w := d.h.recordWrites(); !slices.Equal(w, []string{"2:1:16=0003"}) {
		t.Fatalf("the device stored %v", w)
	}
	re, _ = reparam(n.ok(append(base, "--allow-operation", "connect,write,prm-begin,prm-end")...))
	if re["error"] != nil {
		t.Fatalf("allowed reparameterized event %v", re)
	}
	if w := d.h.recordWrites(); !slices.Contains(w, "2:1:16=0009") {
		t.Fatalf("the device stored %v", w)
	}
}

func TestAllowListPartialResults(t *testing.T) {
	t.Parallel()
	n := newTestNet(t)
	n.device("dev-a", "192.168.0.10")
	n.device("dev-b", "192.168.0.11")
	// A refused part of a result with several parts is a failed part.
	out, _, code := n.run("-i", "pn0", "topology", "--wait", "200ms", "--lldp-wait", "0s", "--allow-nothing", "-o", "json")
	if code != 7 || !strings.Contains(out, "not allowed") {
		t.Fatalf("topology: %d\n%s", code, out)
	}
	out, _, code = n.run("-i", "pn0", "topology", "check", "--link", "dev-a/port-001=dev-b/port-001", "--allow-nothing", "-o", "json")
	if code != 7 || !strings.Contains(out, "unverified") {
		t.Fatalf("topology check: %d\n%s", code, out)
	}
}

// TestAllowFlagValidationBeforeSending: allow-list flags are checked
// before the interface is opened (eth9 does not exist).
func TestAllowFlagValidationBeforeSending(t *testing.T) {
	t.Parallel()
	n := newTestNet(t)
	sig := []string{"-i", "eth9", "signal", "-s", "dev-a"}
	n.fails(3, "invalid_input", append(sig, "--allow-operation", "release")...)
	n.fails(3, "invalid_input", append(sig, "--allow-operation", "read", "--allow-read-index", "0x10000")...)
	n.fails(2, "invalid_flag_combination", append(sig, "--allow-read-index", "1")...)
	n.fails(2, "invalid_flag_combination", append(sig, "--allow-nothing", "--allow-operation", "read")...)
	n.fails(3, "input_file_open_failed", append(sig, "--allow-list-file", t.TempDir()+"/none.json")...)
	n.fails(3, "invalid_input", append(sig, "--allow-list-file", "")...)
	n.fails(3, "invalid_input", append(sig, "--allow-operation", "dcp-set", "--allow-dcp-block", "")...)
	n.fails(3, "invalid_input", append(sig, "--allow-list-file", writeFile(t, "e.json", []byte(`{}`)))...)
	n.fails(3, "interface_open_failed", append(sig, "--allow-nothing")...)
}
