// SPDX-License-Identifier: MIT

package cmd

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/otfabric/go-profinet/controller"
	"github.com/otfabric/go-profinet/dcp"
	"github.com/otfabric/go-profinet/ethernet"
	"github.com/otfabric/go-profinet/pnio"
	"github.com/otfabric/go-profinet/rpc"

	"github.com/otfabric/profinetctl/internal/errs"
)

// The allow-list of an invocation is go-profinet's: controller.Allowlist
// for what the controller and the record clients send (operation classes,
// record index ranges, DCP Set blocks) and, derived from it as go-profinet's
// controller derives it, dcp.SetAllowlist for the DCP Sets of the commands
// that set a name or an address, flash the LED or reset. profinetctl adds no
// rule of its own: it only builds the list from the command line.

// allowFlags are the flags of the allow-list.
type allowFlags struct {
	operations   []string
	readIndexes  []string
	writeIndexes []string
	dcpBlocks    []string
	nothing      bool
	file         string
	// fileGiven is set when --allow-list-file is on the command line, with
	// an empty value too.
	fileGiven bool
}

// The names of the allow-list flags.
const (
	flagAllowOperation  = "allow-operation"
	flagAllowReadIndex  = "allow-read-index"
	flagAllowWriteIndex = "allow-write-index"
	flagAllowDCPBlock   = "allow-dcp-block"
	flagAllowNothing    = "allow-nothing"
	flagAllowListFile   = "allow-list-file"
)

func addAllowFlags(pf *pflag.FlagSet, f *allowFlags) {
	pf.StringArrayVar(&f.operations, flagAllowOperation, nil, "Send only these classes of operation: "+strings.Join(operationNames(), ", ")+" (repeatable, or comma-separated)")
	pf.StringArrayVar(&f.readIndexes, flagAllowReadIndex, nil, "Restrict read and read-implicit to this record index or range FIRST-LAST, e.g. 0xAFF0-0xAFFF (repeatable)")
	pf.StringArrayVar(&f.writeIndexes, flagAllowWriteIndex, nil, "Restrict write to this record index or range FIRST-LAST (repeatable)")
	pf.StringArrayVar(&f.dcpBlocks, flagAllowDCPBlock, nil, "Restrict dcp-set to this DCP block, e.g. Device/NameOfStation, IP/Parameter or OPTION/SUBOPTION (repeatable)")
	pf.BoolVar(&f.nothing, flagAllowNothing, false, "Use an allow-list that allows nothing: every request it covers is refused")
	pf.StringVar(&f.file, flagAllowListFile, "", "Read the allow-list from this JSON file")
}

// operations are the classes of operation an allow-list names, in
// go-profinet's order.
var operations = []controller.Operation{
	controller.OpConnect, controller.OpRead, controller.OpReadImplicit, controller.OpWrite,
	controller.OpPrmBegin, controller.OpPrmEnd, controller.OpOtherControl, controller.OpDCPSet,
}

// operationNames are go-profinet's names of the operations.
func operationNames() []string {
	out := make([]string, len(operations))
	for i, o := range operations {
		out[i] = o.String()
	}
	return out
}

// parseOperation returns the operation go-profinet names s.
func parseOperation(s string) (controller.Operation, error) {
	v := strings.ToLower(strings.TrimSpace(s))
	for _, o := range operations {
		if o.String() == v {
			return o, nil
		}
	}
	return 0, fmt.Errorf("unknown operation %q (one of %s)", s, strings.Join(operationNames(), ", "))
}

// parseNumber parses a number of the command line: decimal, or hex with 0x.
// A leading zero does not make it octal.
func parseNumber(s string, bits int) (uint64, error) {
	s = strings.TrimSpace(s)
	if h, ok := strings.CutPrefix(strings.ToLower(s), "0x"); ok {
		return strconv.ParseUint(h, 16, bits)
	}
	return strconv.ParseUint(s, 10, bits)
}

// parseIndex parses a record index: decimal or 0x hex, 0 to 0xFFFF.
func parseIndex(s string) (pnio.Index, error) {
	v, err := parseNumber(s, 16)
	if err != nil {
		return 0, fmt.Errorf("record index %q: a number from 0 to 0xFFFF", s)
	}
	return pnio.Index(v), nil
}

// parseIndexRange parses INDEX or FIRST-LAST.
func parseIndexRange(s string) (controller.IndexRange, error) {
	first, last, isRange := strings.Cut(s, "-")
	f, err := parseIndex(first)
	if err != nil {
		return controller.IndexRange{}, err
	}
	l := f
	if isRange {
		if l, err = parseIndex(last); err != nil {
			return controller.IndexRange{}, err
		}
	}
	if f > l {
		return controller.IndexRange{}, fmt.Errorf("record index range %q: the first index is after the last", s)
	}
	return controller.IndexRange{First: f, Last: l}, nil
}

// namedBlocks are the DCP blocks go-profinet names, by their name.
var namedBlocks = []dcp.BlockID{
	dcp.IPMAC, dcp.IPParameter, dcp.IPFullSuite,
	dcp.DeviceVendor, dcp.DeviceName, dcp.DeviceID, dcp.DeviceRole, dcp.DeviceOpts, dcp.DeviceAlias,
	dcp.DeviceInst, dcp.DeviceOEMID, dcp.DeviceGW, dcp.DeviceRSI,
	dcp.DHCPClientID, dcp.DHCPControl,
	dcp.CtrlStart, dcp.CtrlStop, dcp.CtrlSignal, dcp.CtrlResponse, dcp.CtrlFactory, dcp.CtrlReset,
	dcp.Initiative,
}

// optionNames are the DCP options go-profinet names in its block names.
var optionNames = map[string]dcp.Option{
	"ip": dcp.OptionIP, "device": dcp.OptionDeviceProperties, "dhcp": dcp.OptionDHCP, "control": dcp.OptionControl,
}

// parseBlock parses a DCP block: go-profinet's name of it
// ("Device/NameOfStation", case-insensitive), or OPTION/SUBOPTION with
// numbers (decimal or 0x hex) or an option name ("DHCP/12").
func parseBlock(s string) (dcp.BlockID, error) {
	v := strings.TrimSpace(s)
	for _, b := range namedBlocks {
		if strings.EqualFold(b.String(), v) {
			return b, nil
		}
	}
	opt, sub, ok := strings.Cut(v, "/")
	if ok {
		o, known := optionNames[strings.ToLower(opt)]
		if !known {
			n, err := parseNumber(opt, 8)
			o, known = dcp.Option(n), err == nil
		}
		n, err := parseNumber(sub, 8)
		if known && err == nil {
			return dcp.NewBlockID(o, uint8(n)), nil
		}
	}
	return 0, fmt.Errorf("DCP block %q: a name such as Device/NameOfStation, IP/Parameter, Control/Signal, or OPTION/SUBOPTION", s)
}

// splitValues splits the values of the repeatable flag name at commas. An
// empty value (a shell variable that is not set) is refused: left out, it
// would lift the restriction the flag asks for.
func splitValues(name string, vs []string) ([]string, error) {
	var out []string
	for _, v := range vs {
		for p := range strings.SplitSeq(v, ",") {
			if p = strings.TrimSpace(p); p == "" {
				return nil, errs.InvalidInput(errs.CodeInvalidInput, fmt.Sprintf("--%s: empty value in %q", name, v), nil)
			}
			out = append(out, p)
		}
	}
	return out, nil
}

// allowFile is the JSON form of an allow-list (--allow-list-file): the
// fields of go-profinet's controller.Allowlist.
type allowFile struct {
	Operations   []string    `json:"operations"`
	ReadIndexes  []fileRange `json:"read_indexes"`
	WriteIndexes []fileRange `json:"write_indexes"`
	DCPBlocks    []string    `json:"dcp_blocks"`
}

// fileRange is an IndexRange of the file; Last defaults to First.
type fileRange struct {
	First *fileIndex `json:"first"`
	Last  *fileIndex `json:"last"`
}

// fileIndex is a record index of the file: a number, or a string as the
// flags take it ("0xAFF0").
type fileIndex pnio.Index

func (i *fileIndex) UnmarshalJSON(b []byte) error {
	var n uint16
	if err := json.Unmarshal(b, &n); err == nil {
		*i = fileIndex(n)
		return nil
	}
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return fmt.Errorf("record index %s: a number from 0 to 65535 or a string such as \"0xAFF0\"", b)
	}
	v, err := parseIndex(s)
	*i = fileIndex(v)
	return err
}

// ranges converts the ranges of the file.
func ranges(rs []fileRange, field string) ([]controller.IndexRange, error) {
	out := make([]controller.IndexRange, 0, len(rs))
	for n, r := range rs {
		if r.First == nil {
			return nil, fmt.Errorf("%s[%d]: no \"first\"", field, n)
		}
		last := r.First
		if r.Last != nil {
			last = r.Last
		}
		if *r.First > *last {
			return nil, fmt.Errorf("%s[%d]: the first index is after the last", field, n)
		}
		out = append(out, controller.IndexRange{First: pnio.Index(*r.First), Last: pnio.Index(*last)})
	}
	return out, nil
}

// listFlags returns the flags of the lists that were given.
func (f *allowFlags) listFlags() []string {
	var out []string
	for _, x := range []struct {
		name string
		vs   []string
	}{{flagAllowOperation, f.operations}, {flagAllowReadIndex, f.readIndexes}, {flagAllowWriteIndex, f.writeIndexes}, {flagAllowDCPBlock, f.dcpBlocks}} {
		if len(x.vs) > 0 {
			out = append(out, "--"+x.name)
		}
	}
	return out
}

// build returns the allow-list of the flags: nil without any (profinetctl
// sends what it sent before). It sends nothing; every error is a usage
// error or invalid input.
func (f *allowFlags) build() (*controller.Allowlist, error) {
	lists := f.listFlags()
	switch {
	case f.fileGiven && f.file == "":
		return nil, errs.InvalidInput(errs.CodeInvalidInput, "--"+flagAllowListFile+": empty file name", nil)
	case f.nothing && (f.file != "" || len(lists) > 0):
		return nil, errs.New(errs.KindUsage, errs.CodeInvalidFlagCombination,
			fmt.Sprintf("--%s cannot be combined with another allow-list flag", flagAllowNothing), nil)
	case f.nothing:
		return &controller.Allowlist{}, nil
	case f.file != "" && len(lists) > 0:
		return nil, errs.New(errs.KindUsage, errs.CodeInvalidFlagCombination,
			fmt.Sprintf("--%s cannot be combined with %s: put the whole allow-list in the file", flagAllowListFile, strings.Join(lists, ", ")), nil)
	case f.file != "":
		return readAllowFile(f.file)
	case len(lists) == 0:
		return nil, nil
	}
	l := &controller.Allowlist{}
	ops, err := splitValues(flagAllowOperation, f.operations)
	if err != nil {
		return nil, err
	}
	for _, s := range ops {
		o, err := parseOperation(s)
		if err != nil {
			return nil, errs.InvalidInput(errs.CodeInvalidInput, "--"+flagAllowOperation+": "+err.Error(), err)
		}
		l.Operations = append(l.Operations, o)
	}
	for _, x := range []struct {
		name string
		vs   []string
		dst  *[]controller.IndexRange
	}{{flagAllowReadIndex, f.readIndexes, &l.ReadIndexes}, {flagAllowWriteIndex, f.writeIndexes, &l.WriteIndexes}} {
		vs, err := splitValues(x.name, x.vs)
		if err != nil {
			return nil, err
		}
		for _, s := range vs {
			r, err := parseIndexRange(s)
			if err != nil {
				return nil, errs.InvalidInput(errs.CodeInvalidInput, "--"+x.name+": "+err.Error(), err)
			}
			*x.dst = append(*x.dst, r)
		}
	}
	blocks, err := splitValues(flagAllowDCPBlock, f.dcpBlocks)
	if err != nil {
		return nil, err
	}
	for _, s := range blocks {
		b, err := parseBlock(s)
		if err != nil {
			return nil, errs.InvalidInput(errs.CodeInvalidInput, "--"+flagAllowDCPBlock+": "+err.Error(), err)
		}
		l.DCPBlocks = append(l.DCPBlocks, b)
	}
	if err := narrowsAllowed(l); err != nil {
		return nil, errs.New(errs.KindUsage, errs.CodeInvalidFlagCombination,
			err.Error()+": give --"+flagAllowOperation+" with it (--"+flagAllowNothing+" allows nothing)", nil)
	}
	return l, nil
}

// narrowsAllowed refuses a restriction of an operation the list does not
// allow: it would restrict nothing, and the list would allow nothing of
// what it seems to allow.
func narrowsAllowed(l *controller.Allowlist) error {
	has := func(ops ...controller.Operation) bool {
		for _, o := range ops {
			for _, x := range l.Operations {
				if x == o {
					return true
				}
			}
		}
		return false
	}
	switch {
	case len(l.ReadIndexes) > 0 && !has(controller.OpRead, controller.OpReadImplicit):
		return errors.New("read index ranges restrict read and read-implicit, which the allow-list does not allow")
	case len(l.WriteIndexes) > 0 && !has(controller.OpWrite):
		return errors.New("write index ranges restrict write, which the allow-list does not allow")
	case len(l.DCPBlocks) > 0 && !has(controller.OpDCPSet):
		return errors.New("DCP blocks restrict dcp-set, which the allow-list does not allow")
	}
	return nil
}

// repeatedKey returns an error when an object of the JSON document names a
// field twice, in any case: the decoder would merge the two or take the
// last one, and the list would not be the one a reader sees.
func repeatedKey(dec *json.Decoder) error {
	tok, err := dec.Token()
	if err != nil {
		return err
	}
	d, ok := tok.(json.Delim)
	if !ok {
		return nil
	}
	seen := map[string]bool{}
	for dec.More() {
		if d == '{' {
			k, err := dec.Token()
			if err != nil {
				return err
			}
			name := strings.ToLower(fmt.Sprint(k))
			if seen[name] {
				return fmt.Errorf("field %q given twice", k)
			}
			seen[name] = true
		}
		if err := repeatedKey(dec); err != nil {
			return err
		}
	}
	_, err = dec.Token()
	return err
}

// readAllowFile reads the allow-list of --allow-list-file.
func readAllowFile(path string) (*controller.Allowlist, error) {
	b, err := readInputFile(path)
	if err != nil {
		return nil, errs.InvalidInput(errs.CodeInputFileOpenFailed, fmt.Sprintf("--%s: %v", flagAllowListFile, err), err)
	}
	bad := func(err error) error {
		return errs.InvalidInput(errs.CodeInvalidInput, fmt.Sprintf("--%s %s: %v", flagAllowListFile, path, err), err)
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	var f allowFile
	if err := dec.Decode(&f); err != nil {
		return nil, bad(err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, bad(errors.New("data after the allow-list"))
	}
	if err := repeatedKey(json.NewDecoder(bytes.NewReader(b))); err != nil {
		return nil, bad(err)
	}
	// A field that is there and names nothing restricts nothing, as if it
	// were left out: refused, since the file seems to restrict.
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(b, &fields); err != nil {
		return nil, bad(err)
	}
	for _, name := range slices.Sorted(maps.Keys(fields)) {
		var values []json.RawMessage
		if err := json.Unmarshal(fields[name], &values); err == nil && len(values) == 0 && !strings.EqualFold(name, "operations") {
			return nil, bad(fmt.Errorf("%s is empty: leave it out to restrict nothing", name))
		}
	}
	l := &controller.Allowlist{}
	for _, s := range f.Operations {
		o, err := parseOperation(s)
		if err != nil {
			return nil, bad(err)
		}
		l.Operations = append(l.Operations, o)
	}
	if l.ReadIndexes, err = ranges(f.ReadIndexes, "read_indexes"); err != nil {
		return nil, bad(err)
	}
	if l.WriteIndexes, err = ranges(f.WriteIndexes, "write_indexes"); err != nil {
		return nil, bad(err)
	}
	for _, s := range f.DCPBlocks {
		b, err := parseBlock(s)
		if err != nil {
			return nil, bad(err)
		}
		l.DCPBlocks = append(l.DCPBlocks, b)
	}
	if err := narrowsAllowed(l); err != nil {
		return nil, bad(err)
	}
	if len(l.Operations) == 0 {
		return nil, bad(fmt.Errorf("no operation: an allow-list that allows nothing is --%s, not a file", flagAllowNothing))
	}
	return l, nil
}

// policy is the allow-list of an invocation and the last refusal it
// reported, for the target of the error.
type policy struct {
	list *controller.Allowlist
	mu   sync.Mutex
	last *errs.PolicyTarget
	// resolved is the device the command resolved (station name, MAC,
	// IP address), the target of a refusal that reported none.
	resolved errs.PolicyTarget
}

// setList sets the allow-list of the invocation, with its refusals
// recorded.
func (p *policy) setList(l *controller.Allowlist) {
	if l != nil {
		l.Refused = p.refused
	}
	p.list = l
}

// refused records the target of a refusal of the controller or of a
// record client.
func (p *policy) refused(r controller.Refusal) {
	t := errs.PolicyTarget{Station: r.Station}
	if r.MAC != (ethernet.MAC{}) {
		t.MAC = r.MAC.String()
	}
	if u, ok := r.Addr.(*net.UDPAddr); ok && u != nil {
		t.IP = u.IP.String()
	}
	p.mu.Lock()
	p.last = &t
	p.mu.Unlock()
}

// dcpRefused records the target of a refusal of the DCP requester.
func (p *policy) dcpRefused(r dcp.SetRefusal) {
	p.refused(controller.Refusal{Op: controller.OpDCPSet, MAC: r.Dst, Block: r.Block, Err: r.Err})
}

// resolve records the device a command resolved.
func (p *policy) resolve(id dcp.Identity) {
	t := errs.PolicyTarget{Station: id.NameOfStation, MAC: id.MAC.String()}
	if id.IP.Addr.IsValid() && !id.IP.Addr.IsUnspecified() {
		t.IP = id.IP.Addr.String()
	}
	p.mu.Lock()
	p.resolved = t
	p.mu.Unlock()
}

// dcpList is the SetAllowlist of the DCP requester for the allow-list, as
// go-profinet's controller derives it: nil (every block) when dcp-set is
// allowed without blocks, the blocks when it is allowed with blocks, and
// no Set when it is not allowed.
func (p *policy) dcpList() *dcp.SetAllowlist {
	l := p.list
	if l == nil {
		return nil
	}
	for _, o := range l.Operations {
		if o == controller.OpDCPSet && len(l.DCPBlocks) == 0 {
			return nil
		}
	}
	s := &dcp.SetAllowlist{Refused: p.dcpRefused}
	for _, o := range l.Operations {
		if o == controller.OpDCPSet {
			s.Blocks = append(s.Blocks, l.DCPBlocks...)
			break
		}
	}
	return s
}

// recordClient returns a record client with the allow-list. go-profinet
// refuses only an allow-list with an unknown operation or a range whose
// first index is after its last, which build never makes.
func (p *policy) recordClient(a *app, cli *rpc.Client, addr net.Addr, object rpc.UUID) *controller.RecordClient {
	rc, err := controller.NewRecordClientWith(cli, addr, object, controller.RecordClientOptions{Allowed: p.list, Logger: a.logger()})
	if err != nil {
		panic(fmt.Sprintf("profinetctl: allow-list: %v", err))
	}
	return rc
}

// complete fills the target of a policy_denied error: the device of the
// refusal, else the device the command resolved.
func (p *policy) complete(err error) error {
	e, ok := errs.As(err)
	if !ok || e.Policy == nil {
		return err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	t := &e.Policy.Target
	for _, src := range []*errs.PolicyTarget{p.last, &p.resolved} {
		if src == nil {
			continue
		}
		if t.Station == "" {
			t.Station = src.Station
		}
		if t.MAC == "" {
			t.MAC = src.MAC
		}
		if t.IP == "" {
			t.IP = src.IP
		}
	}
	return err
}

// wrapPolicy completes the policy_denied errors of every command of root.
func (p *policy) wrapPolicy(root *cobra.Command) {
	for _, c := range root.Commands() {
		p.wrapPolicy(c)
	}
	if run := root.RunE; run != nil {
		root.RunE = func(c *cobra.Command, args []string) error { return p.complete(run(c, args)) }
	}
}

// policyDenied is the typed error of a request the allow-list refused.
func policyDenied(msg string, err error) *errs.Error {
	pol := &errs.Policy{}
	if ce, ok := errors.AsType[*controller.NotAllowedError](err); ok {
		pol.Operation = ce.Op.String()
		if ce.Op == controller.OpRead || ce.Op == controller.OpReadImplicit || ce.Op == controller.OpWrite {
			r := ce.Record
			pol.Record = &errs.PolicyRecord{API: r.API, Slot: r.Slot, Subslot: r.Subslot, Index: uint16(r.Index)}
		}
	}
	if de, ok := errors.AsType[*dcp.NotAllowedError](err); ok {
		pol.Operation, pol.Block = controller.OpDCPSet.String(), de.Block.String()
	}
	e := errs.New(errs.KindPolicyDenied, errs.CodePolicyDenied, msg+"; nothing was sent", err)
	e.Policy = pol
	return e
}
