package prompts

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"time"
	"unicode/utf16"
)

// ClipboardCommand is the program that receives text on stdin and places it on the clipboard.
type ClipboardCommand struct {
	Path  string
	Args  []string
	UTF16 bool
}

// ResolveClipboard picks the clipboard program for the environment name used by tb
// ("windows", "linux-wsl", or "linux-native").
func ResolveClipboard(environment string, lookPath func(string) (string, error), getenv func(string) string) (ClipboardCommand, error) {
	candidates, err := ResolveClipboardCandidates(environment, lookPath, getenv)
	if err != nil {
		return ClipboardCommand{}, err
	}
	return candidates[0], nil
}

// ResolveClipboardCandidates lists every usable clipboard program in preference order.
func ResolveClipboardCandidates(environment string, lookPath func(string) (string, error), getenv func(string) string) ([]ClipboardCommand, error) {
	if environment == "windows" || environment == "linux-wsl" {
		path, err := lookPath("clip.exe")
		if err != nil {
			return nil, errors.New("clip.exe was not found on PATH")
		}
		return []ClipboardCommand{{Path: path, UTF16: true}}, nil
	}
	candidates := []ClipboardCommand{}
	if getenv("WAYLAND_DISPLAY") != "" {
		if path, err := lookPath("wl-copy"); err == nil {
			candidates = append(candidates, ClipboardCommand{Path: path})
		}
	}
	if getenv("DISPLAY") != "" {
		if path, err := lookPath("xclip"); err == nil {
			candidates = append(candidates, ClipboardCommand{Path: path, Args: []string{"-selection", "clipboard"}})
		}
		if path, err := lookPath("xsel"); err == nil {
			candidates = append(candidates, ClipboardCommand{Path: path, Args: []string{"--clipboard", "--input"}})
		}
	}
	if len(candidates) == 0 {
		return nil, errors.New("no clipboard tool found; install wl-clipboard (Wayland) or xclip (X11)")
	}
	return candidates, nil
}

// CopyWithFallback tries each clipboard program in order and returns the last error when all fail.
func CopyWithFallback(commands []ClipboardCommand, text string, run func(path string, args []string, stdin []byte) error) error {
	var last error
	for _, command := range commands {
		if last = CopyText(command, text, run); last == nil {
			return nil
		}
	}
	return last
}

// CopyText sends text to the clipboard command. It succeeds only when the command exits 0.
func CopyText(command ClipboardCommand, text string, run func(path string, args []string, stdin []byte) error) error {
	payload := []byte(text)
	if command.UTF16 {
		// clip.exe reads UTF-16LE with a byte order mark, so non-ASCII text survives.
		units := utf16.Encode([]rune(text))
		payload = make([]byte, 0, 2+2*len(units))
		payload = append(payload, 0xFF, 0xFE)
		for _, unit := range units {
			payload = append(payload, byte(unit), byte(unit>>8))
		}
	}
	if err := run(command.Path, command.Args, payload); err != nil {
		return fmt.Errorf("copy to clipboard with %s: %w", filepath.Base(command.Path), err)
	}
	return nil
}

// clipboardTimeout bounds how long a clipboard program may take, because wl-copy can hang
// on compositors that do not accept it.
var clipboardTimeout = 5 * time.Second

// RunClipboardProcess runs the clipboard program with text on stdin.
// Stdout and stderr stay nil because xclip and wl-copy leave a child holding inherited
// pipes, and capturing them would make Wait hang.
func RunClipboardProcess(path string, args []string, stdin []byte) error {
	ctx, cancel := context.WithTimeout(context.Background(), clipboardTimeout)
	defer cancel()
	command := exec.CommandContext(ctx, path, args...)
	command.Stdin = bytes.NewReader(stdin)
	if err := command.Run(); err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("%s did not respond within %s", filepath.Base(path), clipboardTimeout)
		}
		return err
	}
	return nil
}
