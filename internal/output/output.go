package output

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode/utf8"

	"golang.org/x/term"
)

type Mode string

const (
	ModeHuman   Mode = "human"
	ModePlain   Mode = "plain"
	ModeJSON    Mode = "json"
	ModeNDJSON  Mode = "ndjson"
	ModeIDsOnly Mode = "ids-only"
)

func DetectMode(jsonFlag, plainFlag, ndjsonFlag, idsOnlyFlag bool, stdoutIsTTY bool) (Mode, error) {
	if idsOnlyFlag {
		if jsonFlag || plainFlag || ndjsonFlag {
			return "", fmt.Errorf("--ids-only, --json, --plain, and --ndjson are mutually exclusive")
		}
		return ModeIDsOnly, nil
	}
	if (jsonFlag && plainFlag) || (jsonFlag && ndjsonFlag) || (plainFlag && ndjsonFlag) {
		return "", fmt.Errorf("--json, --plain, and --ndjson are mutually exclusive")
	}
	if ndjsonFlag {
		return ModeNDJSON, nil
	}
	if jsonFlag {
		return ModeJSON, nil
	}
	if plainFlag || !stdoutIsTTY {
		return ModePlain, nil
	}
	return ModeHuman, nil
}

func IsTTY(f *os.File) bool {
	if f == nil {
		return false
	}
	return term.IsTerminal(int(f.Fd()))
}

func WriteJSON(out io.Writer, data any) error {
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	return enc.Encode(data)
}

// WriteRows streams plain rows and stores table cells together for width measurement.
// appendRow appends the fields for one record to the supplied empty slice.
func WriteRows(out io.Writer, mode Mode, headers []string, count int, appendRow func([]string, int) []string) error {
	if mode == ModePlain {
		row := make([]string, 0, len(headers))
		return writePlainRows(out, count, func(i int) []string {
			row = appendRow(row[:0], i)
			return row
		})
	}
	width := len(headers)
	cells := make([]string, count*width)
	rows := make([][]string, count)
	for i := range rows {
		start := i * width
		rows[i] = appendRow(cells[start:start:start+width], i)
	}
	return WriteTable(out, headers, rows)
}

func WritePlain(out io.Writer, rows [][]string) error {
	return writePlainRows(out, len(rows), func(i int) []string { return rows[i] })
}

func writePlainRows(out io.Writer, count int, row func(int) []string) error {
	var line []byte
	for n := range count {
		line = line[:0]
		for i, cell := range row(n) {
			if i > 0 {
				line = append(line, '\t')
			}
			line = append(line, cell...)
		}
		line = append(line, '\n')
		if n, err := out.Write(line); err != nil {
			return err
		} else if n != len(line) {
			return io.ErrShortWrite
		}
	}
	return nil
}

func WriteNDJSON[T any](out io.Writer, items []T) error {
	enc := json.NewEncoder(out)
	for _, item := range items {
		if err := enc.Encode(item); err != nil {
			return err
		}
	}
	return nil
}

// WriteNDJSONRecords avoids copying each record into an interface. Use only
// for types whose pointer and value JSON representations are identical.
func WriteNDJSONRecords[T any](out io.Writer, items []T) error {
	enc := json.NewEncoder(out)
	for i := range items {
		if err := enc.Encode(&items[i]); err != nil {
			return err
		}
	}
	return nil
}

func WriteTable(out io.Writer, headers []string, rows [][]string) error {
	cols := tableColumns(headers, rows)
	if cols == 0 {
		return nil
	}
	widths := make([]int, cols)
	updateWidths(widths, headers)
	for _, row := range rows {
		updateWidths(widths, row)
	}
	var line bytes.Buffer
	if len(headers) > 0 {
		if err := writeTableRow(out, &line, headers, widths); err != nil {
			return err
		}
		if err := writeTableSeparator(out, &line, widths); err != nil {
			return err
		}
	}
	for _, row := range rows {
		if err := writeTableRow(out, &line, row, widths); err != nil {
			return err
		}
	}
	return nil
}

func tableColumns(headers []string, rows [][]string) int {
	cols := len(headers)
	for _, row := range rows {
		if len(row) > cols {
			cols = len(row)
		}
	}
	return cols
}

func updateWidths(widths []int, row []string) {
	// Each control character sanitized on write becomes one space.
	// Only trimming changes the measured width.
	for i, cell := range row {
		if size := utf8.RuneCountInString(strings.TrimSpace(cell)); size > widths[i] {
			widths[i] = size
		}
	}
}

func writeTableRow(out io.Writer, b *bytes.Buffer, row []string, widths []int) error {
	b.Reset()
	for i := 0; i < len(widths); i++ {
		if i > 0 {
			b.WriteString("  ")
		}
		cell := ""
		if i < len(row) {
			cell = sanitizeCell(row[i])
		}
		b.WriteString(cell)
		if padding := widths[i] - utf8.RuneCountInString(cell); padding > 0 {
			for range padding {
				b.WriteByte(' ')
			}
		}
	}
	b.WriteByte('\n')
	_, err := b.WriteTo(out)
	return err
}

func writeTableSeparator(out io.Writer, b *bytes.Buffer, widths []int) error {
	b.Reset()
	for i, width := range widths {
		if i > 0 {
			b.WriteString("  ")
		}
		if width > 0 {
			for range width {
				b.WriteByte('-')
			}
		}
	}
	b.WriteByte('\n')
	_, err := b.WriteTo(out)
	return err
}

var cellControls = strings.NewReplacer("\n", " ", "\r", " ", "\t", " ")

func sanitizeCell(value string) string {
	return cellControls.Replace(strings.TrimSpace(value))
}
