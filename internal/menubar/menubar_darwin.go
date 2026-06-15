// ABOUTME: macOS menu bar implementation using systray.
// ABOUTME: Shows live timer status in the macOS top bar.

//go:build darwin

package menubar

import (
	"fmt"
	"sync"

	"fyne.io/systray"
)

// DarwinController manages the macOS menu bar item.
type DarwinController struct {
	mu        sync.Mutex
	state     TimerState
	menuTitle *systray.MenuItem
	menuStop  *systray.MenuItem
	menuQuit  *systray.MenuItem
	readyCh   chan struct{}
}

// New returns a Controller for macOS.
func New() Controller {
	return &DarwinController{
		readyCh: make(chan struct{}),
	}
}

// Start launches the systray loop. Must be called from the main goroutine.
func (d *DarwinController) Start(onFocus func()) {
	systray.Run(d.onReady, d.onExit)
}

func (d *DarwinController) onReady() {
	systray.SetTitle("⏸ tt")
	systray.SetTooltip("tt — time tracker")

	d.menuTitle = systray.AddMenuItem("Idle", "Current timer status")
	d.menuTitle.Disable()
	systray.AddSeparator()
	d.menuStop = systray.AddMenuItem("Stop timer", "Stop the running timer")
	d.menuStop.Hide()
	systray.AddSeparator()
	d.menuQuit = systray.AddMenuItem("Quit tt", "Quit the application")

	close(d.readyCh)

	go func() {
		for range d.menuQuit.ClickedCh {
			systray.Quit()
		}
	}()
}

func (d *DarwinController) onExit() {}

// Update refreshes the menu bar title and submenu to reflect the current timer state.
func (d *DarwinController) Update(state TimerState) {
	// Wait until systray is ready before touching menu items.
	<-d.readyCh

	d.mu.Lock()
	d.state = state
	d.mu.Unlock()

	if state.Running {
		systray.SetTitle(fmt.Sprintf("⏱ %s", state.Task))
		d.menuTitle.SetTitle(fmt.Sprintf("%s — %s", state.Project, state.Task))
		d.menuStop.Show()
	} else {
		systray.SetTitle("⏸ tt")
		d.menuTitle.SetTitle("Idle")
		d.menuStop.Hide()
	}
}

// Stop tears down the systray item.
func (d *DarwinController) Stop() {
	systray.Quit()
}
