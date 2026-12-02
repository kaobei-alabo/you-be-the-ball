package party

import (
	"bytes"
	"errors"
	"os/exec"
	"runtime"
	"strings"
)

// Ebitengine has no clipboard, and invites are too long to type, so the app
// uses the system's own commands rather than a new dependency.

// Clipboard copies and pastes text. Tests replace it.
type Clipboard interface {
	Copy(text string) error
	Paste() (string, error)
}

// SystemClipboard is the computer's clipboard.
type SystemClipboard struct{}

var errNoClipboard = errors.New("party: no clipboard command on this system")

// Copy puts text on the clipboard.
func (SystemClipboard) Copy(text string) error {
	name, args := copyCommand()
	if name == "" {
		return errNoClipboard
	}
	cmd := exec.Command(name, args...)
	cmd.Stdin = strings.NewReader(text)
	return cmd.Run()
}

// Paste is the clipboard's text.
func (SystemClipboard) Paste() (string, error) {
	name, args := pasteCommand()
	if name == "" {
		return "", errNoClipboard
	}
	var out bytes.Buffer
	cmd := exec.Command(name, args...)
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return "", err
	}
	return strings.TrimSpace(out.String()), nil
}

func copyCommand() (string, []string) {
	switch runtime.GOOS {
	case "darwin":
		return "pbcopy", nil
	case "windows":
		return "clip", nil
	}
	if _, err := exec.LookPath("wl-copy"); err == nil {
		return "wl-copy", nil
	}
	if _, err := exec.LookPath("xclip"); err == nil {
		return "xclip", []string{"-selection", "clipboard"}
	}
	return "", nil
}

func pasteCommand() (string, []string) {
	switch runtime.GOOS {
	case "darwin":
		return "pbpaste", nil
	case "windows":
		return "powershell", []string{"-NoProfile", "-Command", "Get-Clipboard"}
	}
	if _, err := exec.LookPath("wl-paste"); err == nil {
		return "wl-paste", []string{"--no-newline"}
	}
	if _, err := exec.LookPath("xclip"); err == nil {
		return "xclip", []string{"-selection", "clipboard", "-o"}
	}
	return "", nil
}
