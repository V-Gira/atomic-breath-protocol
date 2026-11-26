# AGENTS.md

## Project Overview

**`Atomic Breath Protocol`** is a yet to be built Go TUI application using the
charm.land` ecosystem:

- `bubbles/v2` – list component with delegate
- `bubbletea/v2` – framework (model/view pattern)
- `lipgloss/v2` – terminal styling

Its purpose is to provide a series of tools for system recovery and everyday tasks.

- update a ublue image
- copy and update distroboxes
- recover dotfiles

It's a WIP that currently only includes a barebone Bubbletea application with no
functionality.

We are at stage 0.

The following describes the project as it is **in its current state** and will be
updated as the project progresses.

## Directory Structure

```text
.
├── main.go
├── go.mod
├── go.sum
└── .crush/ (coding agent config, not codebase related)
```

No other config files exist (no Makefile, no `.gitignore`, no CI config).

## Build & Run

```bash
go build
go run main.go
```

No `go fmt` or `go vet` flags are configured; run them manually if needed.

## Architecture

The app follows the classic **bubbletea model/view** pattern:

- **`model`** struct implements `tea.Model` with three methods:
  - `Init() tea.Cmd` – initial command (returns `nil` here)
  - `Update(msg tea.Msg) (tea.Model, tea.Cmd)` – handles input and state transitions
  - `View() tea.View` – renders the current state

- **`item`** struct implements the `list.Item` interface (three methods:
`Title()`, `Description()`, `FilterValue()`).

- **`bubbles`** is used for a scrollable list with `NewDefaultDelegate`.

- The app renders a single list using `lipgloss` for styling and `bubbletea.NewProgram`.

## Key Conventions

- `model` is named `model` (lowercase). The struct wraps a `list.Model`.
- `item` implements the `list.Item` interface from `charm.land/bubbles/v2`.
- `FilterValue()` returns the `title`, not the description — this is used by
the delegate for filtering.
- The `docStyle` variable uses `lipgloss.NewStyle().Margin(1, 2)` for consistent
rendering.
- The app sets `v.AltScreen = true` on the view to ensure full-screen rendering.

## Gotchas

1. **No `go vet` or `gofmt` flags** — the project uses plain
`go build`/`go run`. Run these manually if you need to check for issues.
2. **The `bubbles` delegate** — `list.NewDefaultDelegate()` is used, and its
`FilterValue()` returns the item's title. Filtering behavior is tied to this method.
3. **No test files exist** — there are no `*_test.go` files in the repo.
4. **`bubbles/v2` is a subpackage** — `list.New(items, delegate, 0, 0)` is
used; the first two args are the items and delegate. The remaining two args are
`0, 0` (default scrolling and selection behavior).

## Dependencies

All dependencies are in `go.mod`. Key direct dependencies:

- `charm.land/bubbles/v2 v2.2.2` — list component
- `charm.land/bubbletea/v2 v2.1.3` — framework
- `charm.land/lipgloss/v2 v2.1.1` — styling

## How to Add Source Code

This repo has a single file (`main.go`). When adding new features, modify `main.go`
and ensure the code compiles with `go build`. No build config or test
infrastructure exists beyond the Go toolchain.

## Notes

- The project has a `.crush/` that should be ignored.
- No CI or pre-commit tooling is configured.
