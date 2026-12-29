package cli

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/agisilaos/todoist-cli/internal/api"
	"github.com/agisilaos/todoist-cli/internal/output"
)

func writeTaskView(ctx *Context, task api.Task, full bool) error {
	if ctx.Mode == output.ModeJSON || ctx.Mode == output.ModeNDJSON {
		if err := writeTaskResponseIssues(ctx, []api.Task{task}); err != nil {
			return err
		}
		return writeStructuredValue(ctx, taskResourceValue(ctx, task))
	}
	if ctx.Mode == output.ModeHuman {
		return writeTaskDetail(ctx, task, full)
	}
	out := &reportWriter{dest: ctx.Stdout}
	fmt.Fprintf(out, "ID: %s\n", task.ID)
	fmt.Fprintf(out, "Content: %s\n", task.Content)
	if task.Description != "" {
		fmt.Fprintf(out, "Description: %s\n", task.Description)
	}
	if task.ProjectID != "" {
		fmt.Fprintf(out, "Project: %s\n", task.ProjectID)
	}
	if task.SectionID != "" {
		fmt.Fprintf(out, "Section: %s\n", task.SectionID)
	}
	if len(task.Labels) > 0 {
		fmt.Fprintf(out, "Labels: %s\n", strings.Join(task.Labels, ", "))
	}
	if task.Due != nil {
		fmt.Fprintf(out, "Due: %s\n", formatDue(task.Due))
	}
	if full {
		fmt.Fprintf(out, "Priority: %d\n", task.Priority)
		fmt.Fprintf(out, "Completed: %v\n", task.Checked)
		fmt.Fprintf(out, "Added: %s\n", task.AddedAt)
		fmt.Fprintf(out, "Updated: %s\n", task.UpdatedAt)
		fmt.Fprintf(out, "CompletedAt: %s\n", task.CompletedAt)
		fmt.Fprintf(out, "NoteCount: %d\n", task.NoteCount)
	}
	return out.err
}

type taskTableConfig struct {
	ID       int
	Content  int
	Project  int
	Section  int
	Labels   int
	Due      int
	Priority int
	Status   int
}

func taskTableConfigFor(ctx *Context, wide bool) taskTableConfig {
	cfg := taskTableConfig{
		ID:       8,
		Content:  50,
		Project:  16,
		Section:  12,
		Labels:   12,
		Due:      12,
		Priority: 8,
		Status:   9,
	}
	if wide {
		cfg.ID = 12
		cfg.Content = 80
		cfg.Project = 24
		cfg.Section = 18
		cfg.Labels = 18
		cfg.Due = 16
	}
	columns := tableWidth(ctx)
	fixed := cfg.ID + cfg.Project + cfg.Section + cfg.Labels + cfg.Due + cfg.Priority + cfg.Status + 7
	available := columns - fixed
	if available < 20 {
		available = 20
	}
	maxContent := 80
	if wide {
		maxContent = 120
	}
	if available < cfg.Content {
		cfg.Content = available
	} else if available < maxContent {
		cfg.Content = available
	} else {
		cfg.Content = maxContent
	}
	return cfg
}

func writeTaskList(ctx *Context, tasks []api.Task, cursor string, wide bool) error {
	if ctx.Mode == output.ModeJSON || ctx.Mode == output.ModeNDJSON {
		if err := writeCursorNotice(ctx, cursor); err != nil {
			return err
		}
	}
	if ctx.Mode == output.ModeIDsOnly {
		return writeIDs(ctx, tasks, func(task api.Task) string { return task.ID }, cursor)
	}
	if tasks == nil {
		tasks = []api.Task{}
	}
	if ctx.Mode == output.ModeJSON {
		if ctx.Global.TaskOutputVersion == 2 {
			if err := writeTaskResponseIssues(ctx, tasks); err != nil {
				return err
			}
			items := make([]any, 0, len(tasks))
			for _, task := range tasks {
				items = append(items, taskResourceValue(ctx, task))
			}
			return output.WriteJSON(ctx.Stdout, items)
		}
		return output.WriteJSON(ctx.Stdout, tasks)
	}
	if ctx.Mode == output.ModeNDJSON {
		return writeTaskNDJSON(ctx, tasks)
	}
	var cfg taskTableConfig
	var projectNames, sectionNames map[string]string
	if ctx.Mode == output.ModeHuman && len(tasks) > 0 {
		cfg = taskTableConfigFor(ctx, wide)
		for i := range tasks {
			if tasks[i].ProjectID != "" {
				projectNames = projectNameMap(ctx)
				break
			}
		}
		for i := range tasks {
			if tasks[i].SectionID != "" {
				sectionNames = sectionNameMap(ctx)
				break
			}
		}
	}
	rows := make([][]string, 0, len(tasks))
	for _, task := range tasks {
		project := task.ProjectID
		if name, ok := projectNames[task.ProjectID]; ok {
			project = name
		}
		section := task.SectionID
		if name, ok := sectionNames[task.SectionID]; ok {
			section = name
		}
		labels := strings.Join(task.Labels, ",")
		content := task.Content
		id := task.ID
		due := formatDue(task.Due)
		due = accessibleDueValue(ctx, due)
		priority := accessiblePriorityValue(ctx, task.Priority)
		if ctx.Mode == output.ModeHuman {
			content = taskCell(content, cfg.Content)
			project = taskCell(project, cfg.Project)
			section = taskCell(section, cfg.Section)
			labels = taskCell(labels, cfg.Labels)
			if wide {
				id = cleanCell(id)
			} else {
				id = taskCell(id, cfg.ID)
			}
			due = truncateString(due, cfg.Due)
		} else {
			id, content, labels = cleanCell(id), cleanCell(content), cleanCell(labels)
		}
		rows = append(rows, []string{
			id,
			content,
			project,
			section,
			labels,
			due,
			priority,
			formatCompleted(task.Checked, task.CompletedAt),
		})
	}
	if ctx.Mode == output.ModePlain {
		return output.WritePlain(ctx.Stdout, rows)
	}
	return output.WriteTable(ctx.Stdout, []string{"ID", "Content", "Project", "Section", "Labels", "Due", "Priority", "Completed"}, rows)
}

func writeTaskNDJSON(ctx *Context, tasks []api.Task) error {
	if err := writeTaskResponseIssues(ctx, tasks); err != nil {
		return err
	}
	enc := json.NewEncoder(ctx.Stdout)
	for i := range tasks {
		if ctx.Global.TaskOutputVersion == 2 {
			if err := enc.Encode(tasks[i].FaithfulResource()); err != nil {
				return err
			}
		} else if err := enc.Encode(&tasks[i]); err != nil {
			return err
		}
	}
	return nil
}

func formatDue(due *api.Due) string {
	if due == nil {
		return ""
	}
	if due.Datetime != "" {
		return due.Datetime
	}
	if due.Date != "" {
		return due.Date
	}
	if due.String != "" {
		return due.String
	}
	return ""
}

func formatCompleted(checked bool, completedAt string) string {
	if checked || completedAt != "" {
		return "yes"
	}
	return "no"
}

func accessibleDueValue(ctx *Context, due string) string {
	if !useAccessible(ctx) || strings.TrimSpace(due) == "" {
		return due
	}
	return "due:" + due
}

func accessiblePriorityValue(ctx *Context, priority int) string {
	if !useAccessible(ctx) {
		return strconv.Itoa(priority)
	}
	if priority <= 0 {
		return ""
	}
	return "p" + strconv.Itoa(priority)
}

func sortTasks(tasks []api.Task, sortBy string) {
	switch sortBy {
	case "":
		return
	case "priority":
		sort.SliceStable(tasks, func(i, j int) bool {
			return tasks[i].Priority > tasks[j].Priority
		})
	case "due":
		sortUpcoming(tasks)
	default:
		// ignore unknown sort
	}
}

func parseDue(due *api.Due) time.Time {
	if due == nil {
		return time.Time{}
	}
	if due.Datetime != "" {
		if t, err := time.Parse(time.RFC3339, due.Datetime); err == nil {
			return t
		}
	}
	if due.Date != "" {
		for _, layout := range []string{"2006-01-02", time.RFC3339Nano, "2006-01-02T15:04:05"} {
			if t, err := time.Parse(layout, due.Date); err == nil {
				return t
			}
		}
	}
	return time.Time{}
}
