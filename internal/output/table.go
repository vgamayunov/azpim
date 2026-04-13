package output

import (
	"fmt"
	"io"
	"os"
	"strings"
)

const (
	// ANSI color codes
	colorReset  = "\033[0m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorCyan   = "\033[36m"
	colorBold   = "\033[1m"
	colorDim    = "\033[2m"
)

// Table renders a formatted ASCII table to stdout.
type Table struct {
	headers []string
	rows    [][]string
	writer  io.Writer
}

// NewTable creates a new table with the given column headers.
func NewTable(headers ...string) *Table {
	return &Table{
		headers: headers,
		writer:  os.Stdout,
	}
}

// AddRow adds a row of values to the table.
func (t *Table) AddRow(values ...string) {
	t.rows = append(t.rows, values)
}

// Render prints the table to stdout.
func (t *Table) Render() {
	if len(t.rows) == 0 {
		fmt.Fprintln(t.writer, colorDim+"No results found."+colorReset)
		return
	}

	// Calculate column widths
	widths := make([]int, len(t.headers))
	for i, h := range t.headers {
		widths[i] = len(h)
	}
	for _, row := range t.rows {
		for i, cell := range row {
			if i < len(widths) && len(cell) > widths[i] {
				widths[i] = len(cell)
			}
		}
	}

	// Build separator line
	separatorParts := make([]string, len(widths))
	for i, w := range widths {
		separatorParts[i] = strings.Repeat("─", w+2)
	}
	separator := "├" + strings.Join(separatorParts, "┼") + "┤"
	topBorder := "┌" + strings.Join(separatorParts, "┬") + "┐"
	bottomBorder := "└" + strings.Join(separatorParts, "┴") + "┘"

	// Print top border
	fmt.Fprintln(t.writer, topBorder)

	// Print headers
	headerCells := make([]string, len(t.headers))
	for i, h := range t.headers {
		headerCells[i] = fmt.Sprintf(" %s%-*s%s ", colorBold, widths[i], h, colorReset)
	}
	fmt.Fprintln(t.writer, "│"+strings.Join(headerCells, "│")+"│")

	// Print separator
	fmt.Fprintln(t.writer, separator)

	// Print rows
	for _, row := range t.rows {
		cells := make([]string, len(t.headers))
		for i := range t.headers {
			val := ""
			if i < len(row) {
				val = row[i]
			}
			cells[i] = fmt.Sprintf(" %-*s ", widths[i], val)
		}
		fmt.Fprintln(t.writer, "│"+strings.Join(cells, "│")+"│")
	}

	// Print bottom border
	fmt.Fprintln(t.writer, bottomBorder)

	// Print count
	fmt.Fprintf(t.writer, "%s%d result(s)%s\n", colorDim, len(t.rows), colorReset)
}

// Success prints a green success message.
func Success(format string, args ...interface{}) {
	fmt.Printf(colorGreen+"✓ "+format+colorReset+"\n", args...)
}

// Info prints a cyan info message.
func Info(format string, args ...interface{}) {
	fmt.Printf(colorCyan+"ℹ "+format+colorReset+"\n", args...)
}

// Warn prints a yellow warning message.
func Warn(format string, args ...interface{}) {
	fmt.Printf(colorYellow+"⚠ "+format+colorReset+"\n", args...)
}

// Error prints a red error message to stderr.
func Error(format string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, "\033[31m✗ "+format+"\033[0m\n", args...)
}
