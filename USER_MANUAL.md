# tt User Manual

`tt` is a terminal-based time tracker for managing projects, logging manual time entries, and running a live timer with a required task.

## What the Tool Does

`tt` lets you:

- create and delete projects
- add manual time entries to a project
- start and stop a live timer for a project
- review entry history and total tracked time per project

The interface runs in the terminal and uses keyboard navigation throughout.

## Requirements

- Go installed if you want to run or build from source
- A terminal that supports interactive full-screen applications
- macOS users get a desktop notification when a running timer is stopped

## Starting the Application

From the repository root:

```bash
make run
```

or:

```bash
go run cmd/tt/main.go
```

To build a standalone binary:

```bash
make build
./tt
```

When the app starts, it opens in the `Projects` view.

## Data Storage

By default, `tt` stores its data in:

```text
~/.timetracker
```

You can override the storage location with the `TT_DATA_DIR` environment variable:

```bash
TT_DATA_DIR=/path/to/data ./tt
```

The application stores data as JSON files:

- `projects.json`
- `entries.json`
- `active_timer.json`

## Main Screens

### Projects View

This is the default screen.

It shows:

- project name
- number of entries for each project
- total tracked time per project
- project creation date

If a project has a running timer, it is marked with a timer indicator.

### Entries View

Open a project to see its time entries.

This view shows:

- entry date and time
- task
- duration
- total tracked time for the selected project

If the selected project has a running timer, the current task and live elapsed time are displayed at the top of the screen.

### Forms

Forms are used to create:

- a new project
- a manual time entry

Use `Tab` and `Shift+Tab` to move between fields.

### Confirmation Dialog

Delete actions require confirmation.

### Help Screen

Press `?` to open the built-in keybinding reference.

## Keyboard Controls

### Global Controls

- `q`: quit
- `Ctrl+C`: quit immediately

### Navigation

- `Up` or `k`: move up
- `Down` or `j`: move down
- `Enter`: open the selected project or confirm certain actions
- `Esc`: go back or cancel
- `?`: open help

### Projects View

- `n`: create a new project
- `d`: delete the selected project

### Entries View

- `n`: add a manual time entry
- `r`: generate an HTML report for the selected project and open it in your browser
- `s`: start a timer for the selected project by entering a task
- `Space`: stop the running timer
- `d`: delete the selected entry
- `Esc`: return to the projects list

### Confirmation Dialog

- `y` or `Enter`: confirm deletion
- `n` or `Esc`: cancel

## Common Workflows

### Create a Project

1. Start `tt`.
2. Press `n` in the `Projects` view.
3. Enter the project name.
4. Press `Enter` to save.

The new project will appear in the list.

### Track Time with the Live Timer

1. Select a project in the `Projects` view.
2. Press `Enter` to open it.
3. Press `s`.
4. Enter the task.
5. Press `Enter` to start the timer.
6. Work normally while the timer runs.
7. Return to the app and press `Space` to stop the timer.

When you stop the timer, `tt` creates a new entry automatically.

On macOS, the app also sends a desktop notification when the timer stops.

### Add a Manual Entry

1. Open a project.
2. Press `n`.
3. Enter the task.
4. Enter a duration.
5. Press `Enter` to save.

### Generate a Project Report

1. Open a project.
2. Press `r`.
3. Wait for the report to be generated.
4. Your default browser opens the generated static HTML page automatically.

Reports are written to the application's data directory under:

```text
reports/
```

Each report is a single self-contained HTML file for the currently selected project.

### Delete a Project

1. Select a project in the `Projects` view.
2. Press `d`.
3. Press `y` to confirm.

Deleting a project also deletes all time entries attached to that project.

### Delete an Entry

1. Open a project.
2. Select the entry.
3. Press `d`.
4. Press `y` to confirm.

## Duration Format

Manual entry durations must be positive, and every entry must include a task.

Examples of valid values:

- `45m`
- `1h`
- `1h30m`
- `2h15m30s`
- `90s`
- `90m`

Invalid examples:

- empty value
- `abc`
- `0m`
- negative durations such as `-1h`

## Status Messages

The footer shows short-lived status messages for successful actions and errors.

Typical examples:

- project created
- entry saved
- timer started
- timer stopped
- invalid duration
- no timer is running

## Troubleshooting

### The app does not start

Check that Go is installed and the project dependencies have been downloaded.

Try:

```bash
go test ./...
```

If this succeeds, run the app again with `make run` or `go run cmd/tt/main.go`.

### My data is not where I expected

Check whether `TT_DATA_DIR` is set in your shell:

```bash
echo "$TT_DATA_DIR"
```

If it is empty, `tt` uses `~/.timetracker`.

### I cannot stop a timer

`Space` only works when a timer is currently running. If no timer is active, the app shows an error in the footer.

### I cannot start a timer

Starting a timer requires a non-empty task. Enter a task and submit the timer form again.

### I entered an invalid manual duration

Use a positive duration such as `30m`, `1h`, or `1h30m`.

## Summary

Use `tt` as a keyboard-driven workflow:

1. Create a project.
2. Open it.
3. Start a timer or add manual entries.
4. Review totals in the project and entry lists.
5. Use `?` whenever you need the keybinding reference.
