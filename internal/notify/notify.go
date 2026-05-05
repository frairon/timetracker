// ABOUTME: Cross-platform desktop notification interface and implementations.
// ABOUTME: macOS uses osascript; all other platforms use a no-op fallback.

package notify

// Notifier sends a desktop notification.
type Notifier interface {
	Notify(title, body string) error
}
