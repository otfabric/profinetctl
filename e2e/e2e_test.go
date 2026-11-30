// SPDX-License-Identifier: MIT

//go:build e2e

package e2e

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// run executes the binary named by PROFINETCTL_E2E_BIN (set by make e2e).
func run(t *testing.T, args ...string) (output string, exitCode int) {
	t.Helper()
	bin := os.Getenv("PROFINETCTL_E2E_BIN")
	if bin == "" {
		t.Fatal("PROFINETCTL_E2E_BIN is not set; run make e2e")
	}
	var out bytes.Buffer
	cmd := exec.Command(bin, args...)
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	var exit *exec.ExitError
	switch {
	case err == nil:
		return out.String(), 0
	case errors.As(err, &exit):
		return out.String(), exit.ExitCode()
	default:
		t.Fatalf("run %s: %v", bin, err)
		return "", -1
	}
}

func TestVersionPrintsTheBuiltVersion(t *testing.T) {
	output, code := run(t, "version")
	if code != 0 {
		t.Fatalf("exit code %d, want 0\n%s", code, output)
	}
	// make e2e sets the variable to the tag of HEAD, empty when HEAD has none: then dev.
	want, ok := os.LookupEnv("PROFINETCTL_E2E_VERSION")
	if !ok {
		t.Fatal("PROFINETCTL_E2E_VERSION is not set; run make e2e")
	}
	if want = strings.TrimPrefix(want, "v"); want == "" {
		want = "dev"
	}
	if !strings.HasPrefix(output, "profinetctl "+want+" (") || strings.Count(output, "\n") != 1 ||
		!strings.Contains(output, ", go-profinet ") {
		t.Fatalf("output is not the line of profinetctl %s:\n%s", want, output)
	}
	output, code = run(t, "version", "--json")
	if code != 0 || !strings.HasPrefix(output, `{"name":"profinetctl","version":"`+want+`","tag":`) {
		t.Fatalf("version --json: exit %d\n%s", code, output)
	}
}

// An unknown command is a usage error: exit code 2 in docs/exitcodes.md.
func TestUnknownCommandIsAUsageError(t *testing.T) {
	output, code := run(t, "nosuchcommand")
	if code != 2 {
		t.Fatalf("exit code %d, want 2\n%s", code, output)
	}
	if !strings.Contains(output, `unknown command "nosuchcommand"`) {
		t.Fatalf("output does not name the unknown command:\n%s", output)
	}
}

// The allow-list flags are checked before anything is opened: a malformed
// one is invalid input (3), a combination they exclude a usage error (2),
// both rendered as the JSON error with --format json (docs/exitcodes.md).
func TestAllowListFlagErrors(t *testing.T) {
	dir := t.TempDir()
	for _, c := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"--allow-operation", "release"}, 3, `"code": "invalid_input"`},
		{[]string{"--allow-operation", "read", "--allow-read-index", "0xAFFF-0xAFF0"}, 3, `"code": "invalid_input"`},
		{[]string{"--allow-operation", "dcp-set", "--allow-dcp-block", "Device/Nope"}, 3, `"code": "invalid_input"`},
		{[]string{"--allow-read-index", "0xAFF0"}, 2, `"code": "invalid_flag_combination"`},
		{[]string{"--allow-nothing", "--allow-operation", "read"}, 2, `"code": "invalid_flag_combination"`},
		{[]string{"--allow-list-file", dir + "/none.json"}, 3, `"code": "input_file_open_failed"`},
	} {
		args := append([]string{"-i", "profinetctl-e2e-none", "signal", "-s", "dev-a", "-o", "json"}, c.args...)
		output, code := run(t, args...)
		if code != c.code || !strings.Contains(output, c.want) {
			t.Fatalf("%v: exit %d, want %d with %s\n%s", c.args, code, c.code, c.want, output)
		}
	}
	// A valid allow-list passes the check: the next step, opening the
	// interface that does not exist, is what fails.
	output, code := run(t, "-i", "profinetctl-e2e-none", "signal", "-s", "dev-a", "-o", "json", "--allow-nothing")
	if code != 3 || !strings.Contains(output, `"code": "interface_open_failed"`) {
		t.Fatalf("--allow-nothing: exit %d\n%s", code, output)
	}
}

// --help lists the allow-list flags and the exit code of a refusal.
func TestHelpNamesTheAllowList(t *testing.T) {
	output, code := run(t, "--help")
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, output)
	}
	for _, f := range []string{"--allow-operation", "--allow-read-index", "--allow-write-index", "--allow-dcp-block", "--allow-list-file", "--allow-nothing", "exit code 12"} {
		if !strings.Contains(output, f) {
			t.Fatalf("--help does not name %s:\n%s", f, output)
		}
	}
}
