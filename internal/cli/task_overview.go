package cli

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/agisilaos/todoist-cli/internal/api"
	"github.com/agisilaos/todoist-cli/internal/output"
)

// Only active list commands opt in. Other callers keep writeTaskList's contracts.
type taskOverview struct {
	Scope         string
	Empty         string
	Continued     bool
	ReferenceDate string
}

func writeTaskOverview(ctx *Context, tasks []api.Task, cursor string, wide bool, view taskOverview) error {
	if ctx.Mode != output.ModeHuman {
		return writeTaskList(ctx, tasks, cursor, wide)
	}
	if view.ReferenceDate == "" {
		now := time.Now()
		if ctx.Now != nil {
			now = ctx.Now()
		}
		view.ReferenceDate = now.UTC().Format("2006-01-02")
	}
	width := tableWidth(ctx)
	var b strings.Builder
	// Estimate room for metadata and visible title bytes. Cap the estimate
	// per title so hidden text cannot drive an oversized allocation.
	if !wide {
		size := 0
		for i := range tasks {
			size += 64 + min(len(tasks[i].Content), 256)
		}
		b.Grow(size)
	}
	line := func(parts ...string) {
		for _, part := range wrapOverviewParts(parts, width) {
			b.WriteString(part)
			b.WriteByte('\n')
		}
	}
	// Reuse the labels computed for the summary in the task rows.
	var dueLabels []string
	if !ctx.Global.Quiet {
		coverage := "All pages fetched"
		if cursor != "" {
			coverage = "More available"
		} else if view.Continued {
			coverage = "End of results"
		}
		if view.Continued {
			coverage = "Continuation · " + coverage
		}
		line(view.Scope, fmt.Sprintf("%d shown", len(tasks)), coverage)
		overdue, today := 0, 0
		if !wide {
			dueLabels = make([]string, len(tasks))
		}
		for i := range tasks {
			due, category := overviewDue(&tasks[i], view.ReferenceDate)
			if !wide {
				dueLabels[i] = due
			}
			switch category {
			case "overdue":
				overdue++
			case "today":
				today++
			}
		}
		line(fmt.Sprintf("Due labels: %s (UTC)", view.ReferenceDate), fmt.Sprintf("%d overdue", overdue), fmt.Sprintf("%d due today", today))
		if len(tasks) == 0 {
			empty := view.Empty
			if cursor != "" {
				empty = "No tasks on this page; more available."
			} else if view.Continued {
				empty = "No tasks returned in this continuation."
			}
			line(empty)
		} else {
			b.WriteByte('\n')
		}
	}
	if !wide && len(tasks) > 0 {
		var projects map[string]string
		for i := range tasks {
			if tasks[i].ProjectID != "" {
				projects = projectNameMap(ctx)
				break
			}
		}
		for i := range tasks {
			task := &tasks[i]
			if i > 0 {
				b.WriteByte('\n')
			}
			priority := "P?  "
			if task.Priority >= 1 && task.Priority <= 4 {
				priority = [...]string{"P4  ", "P3  ", "P2  ", "P1  "}[task.Priority-1]
			}
			title := overviewTitle(task.Content, width-4)
			for j, part := range title {
				prefix := "    "
				if j == 0 {
					prefix = priority
				}
				b.WriteString(prefix)
				b.WriteString(part)
				b.WriteByte('\n')
			}
			var due string
			if dueLabels != nil {
				due = dueLabels[i]
			} else {
				due, _ = overviewDue(task, view.ReferenceDate)
			}
			context := make([]string, 1, 4)
			context[0] = due
			if task.Due != nil && task.Due.IsRecurring != nil && *task.Due.IsRecurring {
				context = append(context, "Repeats")
			}
			project := "Project unavailable"
			if task.ProjectID != "" {
				project = captureDestination(task.ProjectID, projects)
			}
			context = append(context, project, "ID "+returnedText(task.ID))
			writeOverviewContext(&b, context, width-4)
		}
	}
	if _, err := fmt.Fprint(ctx.Stdout, b.String()); err != nil {
		return err
	}
	if wide && len(tasks) > 0 {
		if err := writeTaskList(ctx, tasks, "", true); err != nil {
			return err
		}
	}
	return writeCursorNotice(ctx, cursor)
}

func activeTaskScope(project, section, parent, label, ids string) string {
	parts := []string{}
	for _, field := range []struct{ name, value string }{
		{"Project", project}, {"Section", section}, {"Parent", parent}, {"Label", label}, {"IDs", ids},
	} {
		if field.value != "" {
			parts = append(parts, field.name+": "+strconv.Quote(field.value))
		}
	}
	if len(parts) == 0 {
		return "All projects · Active tasks"
	}
	return "Active tasks · " + strings.Join(parts, " · ")
}

func overviewDue(task *api.Task, today string) (string, string) {
	if task.Due == nil {
		if task.DueReturned {
			return "No due date", ""
		}
		return "Due unavailable", ""
	}
	value := formatDue(task.Due)
	if task.Due.Date != "" && task.Due.Datetime != "" && !strings.HasPrefix(task.Due.Datetime, task.Due.Date) {
		// Retain the calendar date that explains the label when the timestamp
		// represents it with a different offset or returned value.
		value = task.Due.Date + " · " + task.Due.Datetime
	}
	if value == "" {
		return "Due unavailable", ""
	}
	date := ""
	// Match existing calendar-date precedence, but don't classify malformed dates.
	if task.Due.Date != "" {
		for _, layout := range []string{time.DateOnly, time.RFC3339, "2006-01-02T15:04:05"} {
			if parsed, err := time.Parse(layout, task.Due.Date); err == nil {
				if layout == time.DateOnly {
					date = task.Due.Date
				} else {
					date = parsed.Format(time.DateOnly)
				}
				break
			}
		}
	} else if parsed, err := time.Parse(time.RFC3339, task.Due.Datetime); err == nil {
		date = parsed.UTC().Format("2006-01-02")
	}
	if task.Due.Timezone != nil && *task.Due.Timezone != "" {
		value += " (" + *task.Due.Timezone + ")"
	}
	switch {
	case date == "":
		return "Due " + value + " (date unavailable)", ""
	case date < today:
		return "Overdue · " + value, "overdue"
	case date == today:
		return "Today · " + value, "today"
	default:
		return "Due " + value, "future"
	}
}

func overviewTitle(text string, width int) []string {
	return wrapOverviewText(text, width, true)
}

// A task has at most four context fields. If the normalized bytes fit,
// the display cells fit too, and we can write directly without joining
// or wrapping intermediate strings.
func writeOverviewContext(b *strings.Builder, parts []string, width int) {
	var fields [4]string
	if len(parts) <= len(fields) {
		size := len(" · ") * (len(parts) - 1)
		for i, part := range parts {
			fields[i], _ = overviewDisplayText(part)
			size += len(fields[i])
		}
		if size <= width {
			b.WriteString("    ")
			for i, field := range fields[:len(parts)] {
				if i > 0 {
					b.WriteString(" · ")
				}
				b.WriteString(field)
			}
			b.WriteByte('\n')
			return
		}
	}
	for _, part := range wrapOverviewParts(parts, width) {
		b.WriteString("    ")
		b.WriteString(part)
		b.WriteByte('\n')
	}
}

// Keep related metadata (such as "ID <value>") together whenever it fits.
// Separators belong between fields on a line, never alone at a wrapped edge.
func wrapOverviewParts(parts []string, width int) []string {
	lines := []string{}
	lastWidth := 0
	for _, part := range parts {
		wrapped := wrapOverviewText(part, width, false)
		for i, line := range wrapped {
			cells := overviewTextWidth(line)
			if i == 0 && len(lines) > 0 && lastWidth+3+cells <= width {
				lines[len(lines)-1] += " · " + line
				lastWidth += 3 + cells
			} else {
				lines = append(lines, line)
				lastWidth = cells
			}
		}
	}
	return lines
}

// Escape terminal controls before collapsing whitespace. Printable ASCII
// with single spaces is already normalized and uses one cell per byte.
func overviewDisplayText(text string) (string, bool) {
	for i := 0; i < len(text); i++ {
		c := text[i]
		if c < ' ' || c > '~' || c == ' ' && (i == 0 || i == len(text)-1 || text[i-1] == ' ') {
			return normalizeOverviewText(text), false
		}
	}
	return text, true
}

func normalizeOverviewText(text string) string {
	collapseSpaces := false
	for i, r := range text {
		switch {
		case r == ' ':
			if i == 0 || i == len(text)-1 || text[i-1] == ' ' {
				collapseSpaces = true
			}
		case r > ' ' && r <= '~':
			continue
		case r == utf8.RuneError || captureControl(r):
			return strings.Join(strings.Fields(captureText(text)), " ")
		case unicode.IsSpace(r):
			collapseSpaces = true
		}
	}
	if collapseSpaces {
		return strings.Join(strings.Fields(text), " ")
	}
	return text
}

// Metadata keeps indivisible values (especially IDs and timestamps) intact.
// Titles may split long words and display at most three lines.
func wrapOverviewText(raw string, width int, splitWords bool) []string {
	text, ascii := overviewDisplayText(raw)
	// No rune here occupies more cells than its UTF-8 byte length.
	if len(text) <= width {
		return []string{text}
	}
	limit := max(1, width)
	lines := make([]string, 0, 3)
	for {
		cut := overviewBreak(text, limit, ascii, splitWords)
		if cut == len(text) {
			return append(lines, text)
		}
		if splitWords && len(lines) == 2 {
			return append(lines, overviewEllipsis(text[:cut], width))
		}
		lines = append(lines, text[:cut])
		text = strings.TrimPrefix(text[cut:], " ")
	}
}

// Prefer a space at or before the limit, otherwise split titles at a
// rune boundary. A single wide rune always advances even in a one-cell line.
func overviewBreak(text string, width int, ascii, splitWords bool) int {
	if len(text) <= width {
		return len(text)
	}
	cut := width
	if !ascii {
		cut = len(text)
		cells := 0
		for i, r := range text {
			cells += overviewRuneWidth(r)
			if cells > width && i > 0 {
				cut = i
				break
			}
		}
		if cut == len(text) {
			return cut
		}
	}
	// A separator exactly at the limit belongs to neither line.
	if space := strings.LastIndexByte(text[:cut+1], ' '); space >= 0 {
		return space
	}
	if splitWords {
		return cut
	}
	if space := strings.IndexByte(text, ' '); space >= 0 {
		return space
	}
	return len(text)
}

func overviewEllipsis(text string, width int) string {
	cells := 0
	for i, r := range text {
		cells += overviewRuneWidth(r)
		if cells >= width {
			text = text[:i]
			break
		}
	}
	return strings.TrimRightFunc(text, unicode.IsSpace) + "…"
}

func overviewTextWidth(text string) int {
	width := 0
	for _, r := range text {
		width += overviewRuneWidth(r)
	}
	return width
}

// Conservative terminal-cell widths without adding a rendering dependency.
// Ambiguous-width characters use one cell, as in typical Western terminals.
func overviewRuneWidth(r rune) int {
	if r < utf8.RuneSelf {
		return 1
	}
	if unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Me, r) {
		return 0
	}
	if r >= 0x1100 && (r <= 0x115f || r == 0x2329 || r == 0x232a ||
		(r >= 0x2e80 && r <= 0xa4cf && r != 0x303f) ||
		(r >= 0xac00 && r <= 0xd7a3) || (r >= 0xf900 && r <= 0xfaff) ||
		(r >= 0xfe10 && r <= 0xfe19) || (r >= 0xfe30 && r <= 0xfe6f) ||
		(r >= 0xff00 && r <= 0xff60) || (r >= 0xffe0 && r <= 0xffe6) ||
		(r >= 0x1f300 && r <= 0x1faff) || (r >= 0x20000 && r <= 0x3fffd)) {
		return 2
	}
	return 1
}
