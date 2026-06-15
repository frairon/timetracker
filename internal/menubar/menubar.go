// ABOUTME: Menu bar integration interface and TimerState type shared across platforms.
// ABOUTME: Platform-specific implementations live in menubar_darwin.go and menubar_other.go.

package menubar

// TimerState describes what the menu bar item should display.
type TimerState struct {
	Running bool
	Project string
	Task    string
}

// Controller manages the menu bar item lifecycle.
type Controller interface {
	// Start launches the menu bar item. It blocks and must run on the main OS thread.
	// onFocus is called when the user clicks the menu bar item to request terminal focus.
	Start(onFocus func())

	// Update pushes a new timer state to the menu bar item.
	Update(state TimerState)

	// Stop tears down the menu bar item.
	Stop()
}
