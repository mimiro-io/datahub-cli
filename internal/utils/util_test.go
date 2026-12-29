// SPDX-License-Identifier: Apache-2.0

package utils

import (
	"errors"
	"os"
	"os/exec"
	"testing"

	"github.com/pterm/pterm"
)

func TestHandleErrorWithOutputDisabled(t *testing.T) {
	const message = "parsing error: empty value not allowed"
	if os.Getenv("MIM_TEST_HANDLE_ERROR") == "1" {
		pterm.DisableOutput()
		HandleError(errors.New(message))
		return
	}

	// HandleError exits the process. Check both streams in a separate invocation.
	cmd := exec.Command(os.Args[0], "-test.run=^TestHandleErrorWithOutputDisabled$")
	cmd.Env = append(os.Environ(), "MIM_TEST_HANDLE_ERROR=1")
	stdout, err := cmd.Output()
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) || exitErr.ExitCode() != 1 {
		t.Fatalf("expected exit code 1, got %v", err)
	}
	if len(stdout) != 0 {
		t.Errorf("unexpected data on stdout: %q", stdout)
	}
	if got := string(exitErr.Stderr); got != message+"\n" {
		t.Errorf("stderr = %q, want %q", got, message+"\n")
	}
}
