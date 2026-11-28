package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/hanzxtf/hodoo/internal/odoo"
)

type column struct {
	name  string
	tasks []odoo.Task
}

// BoardModel is a Bubble Tea Kanban board for Odoo tasks.
type BoardModel struct {
	cols   []column
	colIdx int
	rowIdx int
	width  int
	height int
}

// NewBoardModel groups tasks by stage name into Kanban columns.
func NewBoardModel(tasks []odoo.Task) BoardModel {
	colMap := map[string]int{}
	var cols []column
	for _, t := range tasks {
		stage := t.StageID.Name
		if stage == "" {
			stage = "Unstaged"
		}
		idx, ok := colMap[stage]
		if !ok {
			idx = len(cols)
			colMap[stage] = idx
			cols = append(cols, column{name: stage})
		}
		cols[idx].tasks = append(cols[idx].tasks, t)
	}
	return BoardModel{cols: cols}
}

func (m BoardModel) Init() tea.Cmd { return nil }

func (m BoardModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c", "esc":
			return m, tea.Quit
		case "left", "h":
			if m.colIdx > 0 {
				m.colIdx--
				m.clampRow()
			}
		case "right", "l":
			if m.colIdx < len(m.cols)-1 {
				m.colIdx++
				m.clampRow()
			}
		case "up", "k":
			if m.rowIdx > 0 {
				m.rowIdx--
			}
		case "down", "j":
			if len(m.cols) > 0 && m.rowIdx < len(m.cols[m.colIdx].tasks)-1 {
				m.rowIdx++
			}
		}
	}
	return m, nil
}

func (m *BoardModel) clampRow() {
	if len(m.cols) == 0 {
		m.rowIdx = 0
		return
	}
	n := len(m.cols[m.colIdx].tasks)
	if m.rowIdx >= n {
		if n > 0 {
			m.rowIdx = n - 1
		} else {
			m.rowIdx = 0
		}
	}
}

func (m BoardModel) View() string {
	if len(m.cols) == 0 {
		return "No open tasks.\n(q to quit)\n"
	}
	colStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		Padding(0, 1).
		Width(28)
	activeColStyle := colStyle.BorderForeground(lipgloss.Color("12"))
	selectedStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("11"))

	var rendered []string
	for ci, col := range m.cols {
		var b strings.Builder
		b.WriteString(lipgloss.NewStyle().Bold(true).Render(fmt.Sprintf("%s (%d)", col.name, len(col.tasks))))
		b.WriteString("\n\n")
		for ri, t := range col.tasks {
			line := fmt.Sprintf("#%d %s", t.ID, t.Name)
			if len(line) > 24 {
				line = line[:21] + "..."
			}
			if ci == m.colIdx && ri == m.rowIdx {
				line = selectedStyle.Render("> " + line)
			} else {
				line = "  " + line
			}
			b.WriteString(line + "\n")
		}
		st := colStyle
		if ci == m.colIdx {
			st = activeColStyle
		}
		rendered = append(rendered, st.Render(b.String()))
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, rendered...) + "\n\nh/j/k/l: navigate  q: quit\n"
}

// RunBoard launches the Bubble Tea Kanban board.
func RunBoard(tasks []odoo.Task) error {
	p := tea.NewProgram(NewBoardModel(tasks), tea.WithAltScreen())
	_, err := p.Run()
	return err
}
