// ABOUTME: No-op notification fallback for non-Darwin platforms.
// ABOUTME: Implements the Notifier interface without sending any actual notification.

//go:build !darwin

package notify

// Noop silently discards notifications on unsupported platforms.
type Noop struct{}

// New returns a no-op notifier on non-macOS platforms.
func New() Notifier {
	return &Noop{}
}

// Notify does nothing and always succeeds.
func (n *Noop) Notify(_, _ string) error {
	return nil
}
