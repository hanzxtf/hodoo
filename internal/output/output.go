package output

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
	"github.com/mattn/go-isatty"
)

// Mode selects table (human) or json (script) output.
type Mode int

const (
	ModeTable Mode = iota
	ModeJSON
)

// DetectMode resolves output mode from flags and HODOO_OUTPUT.
func DetectMode(jsonFlag bool, outputFlag string) Mode {
	if jsonFlag || outputFlag == "json" {
		return ModeJSON
	}
	if outputFlag == "table" {
		return ModeTable
	}
	if os.Getenv("HODOO_OUTPUT") == "json" {
		return ModeJSON
	}
	return ModeTable
}

// IsTTY reports whether f is a terminal.
func IsTTY(f *os.File) bool {
	return isatty.IsTerminal(f.Fd()) || isatty.IsCygwinTerminal(f.Fd())
}

// PrintJSON writes v as compact JSON to w.
func PrintJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	return enc.Encode(v)
}

// PrintTable renders headers and rows using lipgloss/table.
// Colors are disabled automatically when stdout is not a TTY or NO_COLOR is set.
func PrintTable(w io.Writer, headers []string, rows [][]string, noHeaders bool) {
	t := table.New().
		Border(lipgloss.NormalBorder()).
		BorderTop(false).
		BorderBottom(false).
		BorderLeft(false).
		BorderRight(false).
		BorderColumn(false).
		BorderHeader(!noHeaders)

	if !noHeaders {
		t.Headers(headers...)
	}
	t.Rows(rows...)

	tty := IsTTY(os.Stdout) && os.Getenv("NO_COLOR") == ""
	headerStyle := lipgloss.NewStyle().Padding(0, 1)
	if tty {
		headerStyle = headerStyle.Bold(true).Foreground(lipgloss.Color("12"))
	}
	cellStyle := lipgloss.NewStyle().Padding(0, 1)
	t.StyleFunc(func(row, col int) lipgloss.Style {
		if row == table.HeaderRow {
			return headerStyle
		}
		return cellStyle
	})
	fmt.Fprintln(w, t.Render())
}
