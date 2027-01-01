package builtins

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

// The tool packages do their own work, Run only has to hand the request over.
func TestRunHandsSuperpowersTheChosenAgents(t *testing.T) {
	var destination bytes.Buffer
	builtins := NewToolboxBuiltins(t.TempDir(), "linux-amd64", "1.0.0", &destination)
	err := builtins.Run("install-superpowers", []string{"cursor"})
	if err == nil || !strings.Contains(err.Error(), "cursor") || strings.Contains(destination.String(), "SUCCESS") {
		t.Fatalf("error = %v, output = %q", err, destination.String())
	}
}

func TestRunRejectsStressGPUArguments(t *testing.T) {
	builtins := NewToolboxBuiltins(t.TempDir(), "linux-amd64", "1.0.0", io.Discard)
	if err := builtins.Run("install-stress-gpu", []string{"unexpected"}); err == nil || !strings.Contains(err.Error(), "does not accept arguments") {
		t.Fatalf("argument error: %v", err)
	}
}
