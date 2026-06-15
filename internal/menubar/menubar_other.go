// ABOUTME: No-op menu bar controller for non-macOS platforms.
// ABOUTME: Satisfies the Controller interface with empty implementations.

//go:build !darwin

package menubar

// NoopController does nothing on non-macOS platforms.
type NoopController struct{}

// New returns a no-op Controller.
func New() Controller {
	return &NoopController{}
}

func (n *NoopController) Start(onFocus func())    {}
func (n *NoopController) Update(state TimerState) {}
func (n *NoopController) Stop()                   {}
