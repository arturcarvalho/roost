package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	styleSelected   = lipgloss.NewStyle().Foreground(lipgloss.Color("2")).Bold(true)
	styleUnselected = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	styleCursor     = lipgloss.NewStyle().Foreground(lipgloss.Color("3")).Bold(true)
	styleTitle      = lipgloss.NewStyle().Bold(true).MarginBottom(1)
)

type Item struct {
	Label    string
	SubLabel string // e.g. platform tag
}

type model struct {
	items    []Item
	cursor   int
	selected map[int]bool
	done     bool
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			m.selected = nil
			m.done = true
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.items)-1 {
				m.cursor++
			}
		case " ":
			m.selected[m.cursor] = !m.selected[m.cursor]
		case "enter":
			m.done = true
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m model) View() string {
	if m.done {
		return ""
	}
	s := styleTitle.Render("Select configs to install") + "\n"
	s += styleUnselected.Render("space: toggle  ·  enter: confirm  ·  q: quit") + "\n\n"

	for i, item := range m.items {
		cursor := "  "
		if m.cursor == i {
			cursor = styleCursor.Render("▶ ")
		}

		check := styleUnselected.Render("○")
		label := styleUnselected.Render(item.Label)
		if m.selected[i] {
			check = styleSelected.Render("●")
			label = styleSelected.Render(item.Label)
		}

		tag := styleUnselected.Render(fmt.Sprintf(" [%s]", item.SubLabel))
		s += fmt.Sprintf("%s%s %s%s\n", cursor, check, label, tag)
	}
	return s
}

func Run(items []Item) ([]int, error) {
	m := model{
		items:    items,
		selected: make(map[int]bool),
	}
	result, err := tea.NewProgram(m).Run()
	if err != nil {
		return nil, err
	}
	final := result.(model)
	if final.selected == nil {
		return nil, nil
	}
	var chosen []int
	for i := range final.selected {
		if final.selected[i] {
			chosen = append(chosen, i)
		}
	}
	return chosen, nil
}
