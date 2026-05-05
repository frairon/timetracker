// ABOUTME: macOS desktop notification implementation using osascript.
// ABOUTME: Sends a native macOS notification via the display notification AppleScript command.

//go:build darwin

package notify

import (
	"fmt"
	"os/exec"
	"strings"
)

// MacOS sends notifications via osascript on Darwin systems.
type MacOS struct{}

// New returns a MacOS notifier.
func New() Notifier {
	return &MacOS{}
}

// Notify sends a desktop notification using osascript.
func (n *MacOS) Notify(title, body string) error {
	script := fmt.Sprintf(
		`display notification %q with title %q`,
		sanitize(body),
		sanitize(title),
	)
	cmd := exec.Command("osascript", "-e", script)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("osascript: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func sanitize(s string) string {
	return strings.ReplaceAll(s, `"`, `'`)
}
