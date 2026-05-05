// ABOUTME: Opens generated artifacts in the user's default browser.
// ABOUTME: Uses the platform-standard shell command for file and URL opening.

package browser

import (
	"fmt"
	"os/exec"
	"runtime"
)

// Opener opens a path or URL in the user's browser.
type Opener interface {
	Open(path string) error
}

// SystemOpener opens paths using the current operating system's default mechanism.
type SystemOpener struct{}

// Open launches the system browser for the provided path.
func (SystemOpener) Open(path string) error {
	cmd, err := openCommand(path)
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("open browser: %w", err)
	}
	return nil
}

func openCommand(path string) (*exec.Cmd, error) {
	switch runtime.GOOS {
	case "darwin":
		return exec.Command("open", path), nil
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", path), nil
	case "linux":
		return exec.Command("xdg-open", path), nil
	default:
		return nil, fmt.Errorf("unsupported platform for browser open: %s", runtime.GOOS)
	}
}
