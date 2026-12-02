// Package prompt provides a TUI for selecting a prompt subdirectory.
package prompt

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var docStyle = lipgloss.NewStyle().Margin(1, 2)

type item struct {
	// title, desc string
	item string
}

// func (i item) Title() string { return i.title }
// func (i item) Description() string { return i.desc }
// func (i item) FilterValue() string { return i.title }
func (i item) FilterValue() string { return i.item }

// PromptModel holds the state for the prompt selection TUI.
type PromptModel struct {
	list list.Model
}

func (m PromptModel) Init() tea.Cmd {
	return nil
}

// Update handles incoming messages and returns an updated model and command.
func (m PromptModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "enter":
			err := applyPromptChange(m.list.Items()[m.list.Cursor()].FilterValue())
			if err != nil {
				fmt.Printf("Error applying prompt change: %v\n", err)
			}
		}
	case tea.WindowSizeMsg:
		h, v := docStyle.GetFrameSize()
		m.list.SetSize(msg.Width-h, msg.Height-v)
	}
	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

// View renders the prompt selection UI.
func (m PromptModel) View() tea.View {
	v := tea.NewView(docStyle.Render(m.list.View()))
	v.AltScreen = true

	return v
}

// RunPromptSelection runs the prompt selection UI and applies the selected prompt's change.
func RunPromptSelection() {
	subpaths, _ := findPromptSubdirs()

	items := make([]list.Item, len(subpaths))
	for i, subpath := range subpaths {
		subpathSplit := strings.Split(subpath, "/")
		subdir := subpathSplit[len(subpathSplit)-1]
		// items[i] = item{title: subdir, desc: subpath}
		items[i] = item{item: subdir}
	}

	m := PromptModel{
		list: list.New(items, list.NewDefaultDelegate(), 0, 0),
	}

	m.list.Title = "Select a prompt template for Crush"

	p := tea.NewProgram(m)
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error running program: %v\n", err)
		os.Exit(1)
	}
}

// applyPromptChange reads the crushrc, replaces the prompt path for the selected
// prompt directory, and writes it back.
func applyPromptChange(promptPath string) error {
	crushrcPath := os.Getenv("HOME") + "/.config/crush/crushrc"
	crushrcBytes, err := os.ReadFile(crushrcPath)
	if err != nil {
		return fmt.Errorf("error reading crushrc: %w", err)
	}
	crushrcContent := string(crushrcBytes)

	lines := strings.Split(crushrcContent, "\n")
	var newLines []string
	for _, line := range lines {
		if strings.Contains(line, "option prompt ") {
			replaced := replacePromptPath(line, promptPath)
			newLines = append(newLines, replaced)
		} else {
			newLines = append(newLines, line)
		}
	}

	newContent := strings.Join(newLines, "\n")

	return os.WriteFile(crushrcPath, []byte(newContent), 0o644)
}

func findPromptSubdirs() ([]string, error) {
	dir := os.Getenv("HOME") + "/.config/crush/prompts"
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var subdirs []string
	for _, e := range entries {
		if e.IsDir() {
			subdirs = append(subdirs, filepath.Join(dir, e.Name()))
		}
	}
	sort.Strings(subdirs)
	return subdirs, nil
}

func replacePromptPath(line string, selected string) string {
	isPromptPath := strings.Contains(line, "option prompt ")
	if !isPromptPath {
		return line
	}
	lineSplit := strings.Split(line, "/")
	lineSplit[len(lineSplit)-2] = selected
	newLine := strings.Join(lineSplit, "/")

	return newLine
}
