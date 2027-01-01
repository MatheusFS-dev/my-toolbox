package builtins

import (
	"os"
	"strings"
	"testing"
)

// The local installers must write the wrapper that uninstall and update accept.
func TestLocalInstallersWriteTheOwnedWrapper(t *testing.T) {
	read := func(path string) string {
		content, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return strings.ReplaceAll(string(content), "\r\n", "\n")
	}

	_, shell, found := strings.Cut(read("../../../install-local.sh"), "<<'SH'\n")
	shell, _, closed := strings.Cut(shell, "\nSH\n")
	if !found || !closed || shell+"\n" != linuxToolboxWrapper {
		t.Errorf("install-local.sh wrapper = %q, want %q", shell+"\n", linuxToolboxWrapper)
	}

	_, windows, found := strings.Cut(read("../../../install-local.ps1"), "$WrapperText = \"")
	windows, _, closed = strings.Cut(windows, "\"\n")
	windows = strings.NewReplacer("`r`n", "\n", "`\"", "\"").Replace(windows)
	if !found || !closed || windows != windowsToolboxWrapper {
		t.Errorf("install-local.ps1 wrapper = %q, want %q", windows, windowsToolboxWrapper)
	}
}
