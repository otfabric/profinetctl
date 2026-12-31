// SPDX-License-Identifier: MIT

package cmd

import "testing"

// TestParseNumber: decimal or 0x hex, as the README says; a leading zero
// is no octal number.
func TestParseNumber(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]uint64{"0": 0, "0100": 100, "09": 9, "0x10": 16, " 0XfF ": 255, "65535": 65535} {
		if got, err := parseNumber(in, 16); err != nil || got != want {
			t.Errorf("%q: %d %v, want %d", in, got, err, want)
		}
	}
	for _, in := range []string{"", "0x", "-1", "65536", "0x10000", "0b1", "0o7", "1_0", "ff"} {
		if got, err := parseNumber(in, 16); err == nil {
			t.Errorf("%q accepted as %d", in, got)
		}
	}
	if r, err := parseIndexRange("0100-0x65"); err != nil || r.First != 100 || r.Last != 101 {
		t.Errorf("range: %+v %v", r, err)
	}
	if v, err := parseUint16("0100"); err != nil || v != 100 {
		t.Errorf("record index flag: %d %v", v, err)
	}
}
