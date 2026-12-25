package cli

import (
	"io"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/agisilaos/todoist-cli/internal/api"
)

func writeTaskDetail(ctx *Context, task api.Task, full bool) error {
	var b strings.Builder
	width := tableWidth(ctx)
	// Reserve room for the usual metadata alongside the variable-length text.
	metadata := 512
	if full {
		metadata = 1024
	}
	b.Grow(metadata + len(task.Content) + len(task.Description))
	field := func(label, value string) {
		// Field labels are fixed ASCII strings.
		prefix := label + ": "
		writeDetailLine(&b, value, prefix, "  ", max(1, width-len(prefix)), false, nil)
	}
	priority := task.Priority >= 1 && task.Priority <= 4
	ids := []string{task.ID, task.ProjectID, task.SectionID, task.ParentID}
	prefix := ""
	if priority {
		prefix = [...]string{"P4  ", "P3  ", "P2  ", "P1  "}[task.Priority-1]
	}
	writeDetailText(&b, returnedText(task.Content), prefix, "    ", width, true, ids...)
	b.WriteByte('\n')
	project, section := detailDestinations(ctx, task)
	field("Project", project)
	field("Section", section)
	if !priority {
		field("Priority", "Not returned")
	}
	state := "Not returned"
	if task.Returned.Checked {
		state = "Active"
		if task.Checked {
			state = "Completed"
		}
	}
	field("State", state)
	if task.CompletedAt != "" {
		field("Completed at", task.CompletedAt)
	}
	writeDetailDue(task, field)
	writeDetailTaskFacts(task, false, field)
	labels := "Not returned"
	if task.Labels != nil {
		labels = "None"
		if len(task.Labels) > 0 {
			quoted := make([]string, len(task.Labels))
			for i, label := range task.Labels {
				quoted[i] = strconv.Quote(label)
			}
			labels = strings.Join(quoted, ", ")
		}
	}
	field("Labels", labels)
	field("ID", returnedText(task.ID))
	b.WriteString("\nDescription:\n")
	description := task.Description
	if description == "" {
		description = detailAbsent(task.Returned.Description)
	}
	writeDetailText(&b, description, "  ", "  ", width, true, ids...)
	if full {
		b.WriteByte('\n')
		field("Project ID", returnedText(task.ProjectID))
		field("Section ID", detailID(task.SectionID, task.Returned.SectionID))
		field("Parent ID", detailID(task.ParentID, task.Returned.ParentID))
		field("Added", returnedText(task.AddedAt))
		field("Updated", returnedText(task.UpdatedAt))
		if task.CompletedAt == "" {
			field("Completed at", detailAbsent(task.Returned.CompletedAt))
		}
		comments := "Not returned"
		if task.Returned.NoteCount {
			comments = strconv.Itoa(task.NoteCount) + " (deprecated API value; not a reliable comment count)"
		}
		field("Comments", comments)
		writeDetailTaskFacts(task, true, field)
		if task.Due != nil && task.Due.String != "" && (task.Due.Date != "" || task.Due.Datetime != "") &&
			(task.Due.IsRecurring == nil || !*task.Due.IsRecurring) {
			field("Due expression", task.Due.String)
		}
	}
	_, err := io.WriteString(ctx.Stdout, b.String())
	return err
}

func detailAbsent(returned bool) string {
	if returned {
		return "None"
	}
	return "Not returned"
}

func detailID(id string, returned bool) string {
	if id != "" {
		return id
	}
	return detailAbsent(returned)
}

func detailDestinations(ctx *Context, task api.Task) (string, string) {
	project := "Not returned"
	section := detailID(task.SectionID, task.Returned.SectionID)
	if task.ProjectID == "" {
		if task.SectionID != "" {
			section += " (name unavailable)"
		}
		return project, section
	}
	projects, err := listAllProjects(ctx)
	project = captureDestination(task.ProjectID, nil)
	if err != nil {
		project = task.ProjectID + " (name unavailable; lookup failed)"
	} else {
		for _, item := range projects {
			if item.ID == task.ProjectID && item.Name != "" {
				project = item.Name
				break
			}
		}
	}
	if task.SectionID != "" {
		// The returned project ID scopes sections even if project-name lookup failed.
		sections, err := detailSections(ctx, task.ProjectID)
		section = captureDestination(task.SectionID, nil)
		if err != nil {
			section = task.SectionID + " (name unavailable; lookup failed)"
		} else {
			for _, item := range sections {
				if item.ID == task.SectionID && item.ProjectID == task.ProjectID && item.Name != "" {
					section = item.Name
					break
				}
			}
		}
	}
	return project, section
}

func detailSections(ctx *Context, projectID string) ([]api.Section, error) {
	if cache := ctx.lookupCache; cache != nil {
		// A present global entry is complete, including a successful empty load.
		if sections, loaded := cache.sectionsByProject[""]; loaded {
			return cloneSlice(sections), nil
		}
	}
	return listAllSections(ctx, "id:"+projectID)
}

func writeDetailDue(task api.Task, field func(string, string)) {
	due := task.Due
	if due == nil {
		if task.DueReturned {
			field("Due", "No due date")
			field("Recurrence", "None")
		} else {
			field("Due", "Not returned")
			field("Recurrence", "Not returned")
		}
		return
	}
	value := due.Datetime
	if value == "" {
		value = due.Date
	}
	_, calendarDateError := time.Parse("2006-01-02", due.Date)
	sameDue := due.Date == due.Datetime || (calendarDateError == nil && strings.HasPrefix(due.Datetime, due.Date))
	if due.Date != "" && due.Datetime != "" && !sameDue {
		field("Due date", due.Date)
		field("Due time", due.Datetime)
	} else {
		field("Due", returnedText(value))
	}
	if due.ResponseFact("timezone").State == api.ResponseNull {
		field("Timezone", "None (date-only or floating time)")
	} else if due.ResponseFact("timezone").State == api.ResponseInvalid {
		field("Timezone", "Unavailable (invalid returned type)")
	} else if timezone, ok := due.ResponseFact("timezone").Text(); ok {
		if timezone == "" {
			timezone = "(empty returned value)"
		}
		field("Timezone", timezone)
	} else if due.Timezone != nil && *due.Timezone != "" {
		field("Timezone", *due.Timezone)
	} else {
		for _, timestamp := range []string{due.Date, due.Datetime} {
			if strings.Contains(timestamp, "T") {
				if _, err := time.Parse(time.RFC3339Nano, timestamp); err != nil {
					field("Timezone", "Not returned (time shown as returned)")
					break
				}
			}
		}
	}
	recurrence := "Not returned"
	expressionShown := false
	if due.ResponseFact("is_recurring").State == api.ResponseInvalid {
		recurrence = "Unavailable (invalid returned type)"
	} else if due.ResponseFact("is_recurring").State == api.ResponseNull {
		recurrence = "Unavailable (returned null)"
	} else if due.IsRecurring != nil {
		recurrence = "None"
		if *due.IsRecurring {
			recurrence = "Yes"
			if due.String != "" {
				recurrence += " (" + due.String + ")"
				expressionShown = true
			}
		}
	}
	field("Recurrence", recurrence)
	if due.String != "" && !expressionShown && value == "" {
		field("Due expression", due.String)
	}
}

// Hard breaks in titles and descriptions start a new indented line.
// Field values instead go directly to writeDetailLine so embedded newlines
// are escaped like other terminal controls.
func writeDetailText(b *strings.Builder, text, first, continuation string, width int, splitWords bool, ids ...string) {
	cells := max(1, width-max(overviewTextWidth(first), overviewTextWidth(continuation)))
	if b.Len() == 0 {
		b.Grow(len(first) + len(text) + 1 + len(text)/cells*(len(continuation)+1))
	}
	prefix := first
	for line := range strings.SplitSeq(text, "\n") {
		writeDetailLine(b, line, prefix, continuation, cells, splitWords, ids)
		prefix = continuation
	}
}

func writeDetailLine(b *strings.Builder, text, prefix, continuation string, width int, splitWords bool, ids []string) {
	// Plain text uses one byte per cell. Preserve authored whitespace by
	// leaving indented lines and repeated spaces to the general wrapper.
	plain := true
	for i := 0; i < len(text); i++ {
		c := text[i]
		if c < ' ' || c > '~' || c == ' ' && (i == 0 || i == len(text)-1 || text[i-1] == ' ') {
			plain = false
			break
		}
	}
	if plain {
		for len(text) > width {
			cut := strings.LastIndexByte(text[:width+1], ' ')
			if cut < 0 {
				break
			}
			b.WriteString(prefix)
			b.WriteString(text[:cut])
			b.WriteByte('\n')
			prefix = continuation
			text = text[cut+1:]
		}
	} else {
		for _, r := range text {
			if r >= ' ' && r <= '~' {
				continue
			}
			if r == utf8.RuneError || captureControl(r) {
				text = captureText(text)
				break
			}
		}
	}
	// UTF-8 byte length bounds the terminal width even for wide runes.
	if len(text) <= width {
		b.WriteString(prefix)
		b.WriteString(text)
		b.WriteByte('\n')
		return
	}
	for _, line := range wrapDetailLine(text, width, splitWords, ids...) {
		b.WriteString(prefix)
		b.WriteString(line)
		b.WriteByte('\n')
		prefix = continuation
	}
}

// Track a contiguous span of the escaped input. Only a single separator
// at a soft break may be discarded, never an authored indentation run.
func wrapDetailLine(text string, width int, splitWords bool, ids ...string) []string {
	width = max(width, 1)
	var lines []string
	lineStart, cells := 0, 0
	hasWord := false
	for start := 0; start < len(text); {
		r, n := utf8.DecodeRuneInString(text[start:])
		space := unicode.IsSpace(r)
		end := start + n
		wordWidth := overviewRuneWidth(r)
		for end < len(text) {
			r, n = utf8.DecodeRuneInString(text[end:])
			if unicode.IsSpace(r) != space {
				break
			}
			end += n
			wordWidth += overviewRuneWidth(r)
		}
		word := text[start:end]
		if space && word == " " && end < len(text) && cells >= width {
			lines = append(lines, text[lineStart:start])
			lineStart, cells, hasWord = end, 0, false
			start = end
			continue
		}
		if !space && hasWord && cells+wordWidth > width {
			line := text[lineStart:start]
			if !strings.HasSuffix(line, "  ") {
				line = strings.TrimSuffix(line, " ")
			}
			lines = append(lines, line)
			lineStart, cells = start, 0
		}
		if cells+wordWidth <= width || !space && (!splitWords || detailAtomicWord(word, ids)) {
			cells += wordWidth
		} else {
			for i, r := range word {
				size := overviewRuneWidth(r)
				if start+i > lineStart && cells+size > width {
					lines = append(lines, text[lineStart:start+i])
					lineStart, cells, hasWord = start+i, 0, false
				}
				cells += size
			}
		}
		if !space {
			hasWord = true
		}
		start = end
	}
	return append(lines, text[lineStart:])
}

func detailAtomicWord(word string, ids []string) bool {
	if strings.Contains(word, "://") {
		lower := strings.ToLower(word)
		if strings.Contains(lower, "https://") || strings.Contains(lower, "http://") {
			return true
		}
	}
	value := strings.Trim(word, "\"'()[]{}.,;!?")
	for _, id := range ids {
		if id != "" && (value == id || value == "id:"+id) {
			return true
		}
	}
	if len(value) < 18 || value[10] != 'T' {
		return false
	}
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02T15:04:05"} {
		if _, err := time.Parse(layout, value); err == nil {
			return true
		}
	}
	return false
}
