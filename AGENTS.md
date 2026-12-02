# AGENTS.md — Agent Knowledge for Atomic Breath Protocol

## Project Overview

A Go TUI application using the `charm.land` ecosystem:

- `bubbles/v2` – scrollable list component with delegate
- `bubbletea/v2` – model/view framework
- `lipgloss/v2` – terminal styling

The app aims to provide tools for system recovery and everyday tasks:

- updating a ublue image
- copying and updating distroboxes
- recovering dotfiles

It's a WIP that currently includes a barebone Bubbletea application with no functionality. A first functionality is the process of being implemented — a tool to selectively change a word in a config file. It is not currently wired to the main bubbletea application.

## Directory Structure

```text
.
├── cmd/
│   ├── ABP/
│   │   └── main.go
│   └── subcommands/
│       └── <empty>
├── internal/
│   └── prompt/
│       └── prompt.go
├── go.mod
├── go.sum
└── .crush/ (coding agent config, not codebase related)
```

No other config files exist (no Makefile, no `.gitignore`, no CI config).

## Build & Run

- do not run any commands, ask the user.

## Architecture

See Bubbletea's documentation here: <https://pkg.go.dev/charm.land/bubbletea/v2>

## Dependencies

All dependencies are in `go.mod`. Key direct dependencies:

- `charm.land/bubbles/v2 v2.2.2` — list component
- `charm.land/bubbletea/v2 v2.1.3` — framework
- `charm.land/lipgloss/v2 v2.1.1` — styling

## How Components Fit Together

Entry point: `cmd/ABP/main.go`, minimal entry point, creates bubbletea program.

Packages: `internal/<package-name>`/`<file-name>.go`, where the logic and model view for the feature is implemented.

Commands: `cmd/ABP/subcommands/<package-name>/main.go`, where the CLI commands are implemented.

## When Adding New Features

When adding new features to this project

- If you're adding functionality, create a new package in `internal/<package-name>`
- If you're adding a new feature, create a new package in `cmd/ABP/subcommands/<package-name>`
- wire the new package to the root `cmd/ABP/main.go`

## Notes

- The project has a `.crush/` directory that should be ignored.
- No CI or pre-commit tooling is configured.

## DOCUMENTATION

- [Bubbletea Readme](https://raw.githubusercontent.com/charmbracelet/bubbletea/refs/heads/main/README.md)
- [Bubbles component library Readme](https://raw.githubusercontent.com/charmbracelet/bubbles/refs/heads/main/README.md)
