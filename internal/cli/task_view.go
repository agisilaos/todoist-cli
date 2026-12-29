package cli

import (
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/agisilaos/todoist-cli/internal/api"
	apprefs "github.com/agisilaos/todoist-cli/internal/app/refs"
)

func taskView(ctx *Context, args []string) error {
	fs := newFlagSet("task view")
	var id string
	var full bool
	var children bool
	var sorting taskSortOptions
	sorting.bind(fs)
	var help bool
	fs.StringVar(&id, "id", "", "Task ID")
	fs.BoolVar(&children, "include-children", false, "Fetch every direct active child page")
	fs.BoolVar(&full, "full", false, "Show full task fields")
	bindHelpFlag(fs, &help)
	if err := parseFlagSetInterspersed(fs, args); err != nil {
		return &CodeError{Code: exitUsage, Err: err}
	}
	if help {
		printTaskHelp(ctx.Stdout)
		return nil
	}
	if err := sorting.validate(); err != nil {
		return err
	}
	if !children && (sorting.key != "" || sorting.direction != "") {
		return &CodeError{Code: exitUsage, Err: errors.New("task view sorting requires --include-children")}
	}
	if len(fs.Args()) > 0 && supplied(fs, "id") {
		return &CodeError{Code: exitUsage, Err: errors.New("conflicting task selectors")}
	}
	ref := id
	if id != "" {
		normalized, err := normalizeTaskInputID(id)
		if err != nil {
			return &CodeError{Code: exitUsage, Err: err}
		}
		ref = "id:" + normalized
	}
	if ref == "" && len(fs.Args()) > 0 {
		ref = strings.Join(fs.Args(), " ")
	}
	if ref == "" {
		if !humanCommandHints(ctx.Global) {
			printTaskHelp(ctx.Stderr)
		}
		return &CodeError{Code: exitUsage, Err: errMissingTaskViewRef}
	}
	if err := ensureClient(ctx); err != nil {
		return err
	}
	task, err := resolveTaskRef(ctx, ref)
	if err != nil {
		return err
	}
	if children {
		return writeExpandedTaskView(ctx, task, full, sorting)
	}
	return writeTaskView(ctx, task, full)
}

func resolveTaskRef(ctx *Context, ref string) (api.Task, error) {
	ref, directID, err := apprefs.NormalizeEntityRef(ref, "task")
	if err != nil {
		return api.Task{}, &CodeError{Code: exitUsage, Err: err}
	}
	if directID {
		if strings.TrimSpace(ref) == "" {
			return api.Task{}, &CodeError{Code: exitUsage, Err: errors.New("task ID cannot be empty")}
		}
		var task api.Task
		reqCtx, cancel := requestContext(ctx)
		reqID, err := ctx.Client.Get(reqCtx, taskPath(ref), nil, &task)
		cancel()
		if err != nil {
			if isLegacyV1IDError(err) {
				return api.Task{}, &CodeError{Code: exitUsage, Err: errors.New("legacy numeric task IDs are not supported by Todoist API v1; use a current task ID from `todoist task list --json` or use text reference")}
			}
			return api.Task{}, err
		}
		setRequestID(ctx, reqID)
		if task.ID != ref {
			return api.Task{}, errors.New("exact task response identity mismatch")
		}
		return task, nil
	}
	tasks, err := activeTaskSnapshot(ctx)
	if err != nil {
		return api.Task{}, err
	}
	if contentRef, dueHint, ok := parseNaturalTaskReference(ref); ok {
		matches := matchTasksWithDueHint(tasks, contentRef, dueHint, ctx.Now())
		if matches.count > 0 {
			return matches.resolve(ctx, ref, tasks)
		}
	}

	var matches taskMatches
	for i := range tasks {
		if strings.EqualFold(strings.TrimSpace(tasks[i].Content), ref) && matches.add(&tasks[i]) {
			break
		}
	}
	if matches.count > 0 {
		return matches.resolve(ctx, ref, tasks)
	}

	lower := strings.ToLower(ref)
	fuzzy := useFuzzy(ctx)
	for i := range tasks {
		if strings.Contains(strings.ToLower(tasks[i].Content), lower) {
			// A second partial match sends fuzzy resolution to the full snapshot.
			if matches.add(&tasks[i]) || (fuzzy && matches.count == 2) {
				break
			}
		}
	}
	if matches.count == 1 || (matches.count > 1 && !fuzzy) {
		return matches.resolve(ctx, ref, tasks)
	}
	if !fuzzy {
		return api.Task{}, &CodeError{Code: exitNotFound, Err: fmt.Errorf("task %q not found", ref)}
	}

	candidates := fuzzyCandidates(ref, tasks, func(t api.Task) string { return t.Content }, func(t api.Task) string { return t.ID })
	if len(candidates) == 1 {
		for _, task := range tasks {
			if task.ID == candidates[0].ID {
				return task, nil
			}
		}
	}
	if len(candidates) > 1 {
		if chosen, ok, err := promptAmbiguousTaskChoice(ctx, ref, candidates, tasks); err != nil {
			return api.Task{}, err
		} else if ok {
			for _, task := range tasks {
				if task.ID == chosen {
					return task, nil
				}
			}
		}
		return api.Task{}, ambiguousMatchCodeError("task", ref, candidates)
	}
	return api.Task{}, &CodeError{Code: exitNotFound, Err: fmt.Errorf("task %q not found", ref)}
}

// Unranked choices use snapshot order. Only the first eight can be shown
// or selected, so borrow those tasks instead of copying every match.
const taskChoiceLimit = 8

type taskMatches struct {
	items [taskChoiceLimit]*api.Task
	count int
}

// add reports whether the choice list is full.
func (m *taskMatches) add(task *api.Task) bool {
	m.items[m.count] = task
	m.count++
	return m.count == len(m.items)
}

func (m *taskMatches) resolve(ctx *Context, ref string, tasks []api.Task) (api.Task, error) {
	if m.count == 1 {
		return *m.items[0], nil
	}
	var choices [taskChoiceLimit]fuzzyCandidate
	for i, task := range m.items[:m.count] {
		choices[i] = fuzzyCandidate{ID: task.ID, Name: task.Content}
	}
	candidates := choices[:m.count]
	chosen, ok, err := promptAmbiguousTaskChoice(ctx, ref, candidates, tasks)
	if err != nil {
		return api.Task{}, err
	}
	if ok {
		for _, task := range m.items[:m.count] {
			if task.ID == chosen {
				return *task, nil
			}
		}
	}
	return api.Task{}, ambiguousMatchCodeError("task", ref, candidates)
}

func isLegacyV1IDError(err error) bool {
	var apiErr *api.APIError
	if !errors.As(err, &apiErr) {
		return false
	}
	return strings.Contains(apiErr.Message, "V1_ID_CANNOT_BE_USED")
}

func listAllActiveTasks(ctx *Context) ([]api.Task, error) {
	tasks, err := activeTaskSnapshot(ctx)
	return slices.Clone(tasks), err
}

// activeTaskSnapshot borrows the context's task list. Use listAllActiveTasks
// when the caller needs to reorder or modify the slice.
func activeTaskSnapshot(ctx *Context) ([]api.Task, error) {
	if cache := ctx.cache(); cache != nil && cache.activeTasksLoaded {
		return cache.activeTasks, nil
	}
	query := url.Values{}
	query.Set("limit", "200")
	all, _, err := fetchPaginated[api.Task](ctx, "/tasks", query, true)
	if err != nil {
		return nil, err
	}
	if cache := ctx.cache(); cache != nil {
		cache.activeTasks = all
		cache.activeTasksLoaded = true
	}
	return all, nil
}

func parseNaturalTaskReference(ref string) (content string, dueHint string, ok bool) {
	trimmed := strings.TrimSpace(ref)
	if trimmed == "" {
		return "", "", false
	}
	lower := strings.ToLower(trimmed)
	for _, hint := range []string{"today", "tomorrow", "overdue"} {
		suffix := " " + hint
		if !strings.HasSuffix(lower, suffix) {
			continue
		}
		content = strings.TrimSpace(trimmed[:len(trimmed)-len(suffix)])
		if content == "" {
			return "", "", false
		}
		return content, hint, true
	}
	return "", "", false
}

// matchTasksWithDueHint receives a canonical hint from parseNaturalTaskReference.
func matchTasksWithDueHint(tasks []api.Task, ref, hint string, now time.Time) taskMatches {
	now = now.UTC()
	if hint == "tomorrow" {
		now = now.AddDate(0, 0, 1)
	}
	target := now.Format(time.DateOnly)
	ref = strings.ToLower(ref)
	var matches taskMatches
	for i := range tasks {
		task := &tasks[i]
		if task.Due == nil {
			continue
		}
		// Check cheap date prefixes first, but defer legacy timestamp parsing
		// until we know the title matches.
		legacy := len(task.Due.Date) < len(time.DateOnly)
		if !legacy && !matchesDueDate(taskDueDate(*task), hint, target) {
			continue
		}
		if !strings.Contains(strings.ToLower(task.Content), ref) {
			continue
		}
		if legacy && !matchesDueDate(taskDueDate(*task), hint, target) {
			continue
		}
		if matches.add(task) {
			break
		}
	}
	return matches
}

func matchesDueDate(date, hint, target string) bool {
	if hint == "overdue" {
		return date != "" && date < target
	}
	return date == target
}

func taskDueDate(task api.Task) string {
	if task.Due == nil {
		return ""
	}
	if len(task.Due.Date) >= 10 {
		return task.Due.Date[:10]
	}
	if task.Due.Datetime != "" {
		if t, err := time.Parse(time.RFC3339, task.Due.Datetime); err == nil {
			return t.UTC().Format("2006-01-02")
		}
	}
	return ""
}
