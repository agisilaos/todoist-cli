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
	if id != "" && len(fs.Args()) > 0 {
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
		dueMatched := matchTasksWithDueHint(tasks, contentRef, dueHint, ctx.Now())
		if len(dueMatched) == 1 {
			return dueMatched[0], nil
		}
		if len(dueMatched) > 1 {
			candidates := taskCandidates(dueMatched)
			if chosen, ok, err := promptAmbiguousTaskChoice(ctx, ref, candidates, tasks); err != nil {
				return api.Task{}, err
			} else if ok {
				for _, task := range dueMatched {
					if task.ID == chosen {
						return task, nil
					}
				}
			}
			return api.Task{}, ambiguousMatchCodeError("task", ref, candidates)
		}
	}

	var exactMatches []api.Task
	for _, task := range tasks {
		if strings.EqualFold(strings.TrimSpace(task.Content), ref) {
			exactMatches = append(exactMatches, task)
		}
	}
	if len(exactMatches) == 1 {
		return exactMatches[0], nil
	}
	if len(exactMatches) > 1 {
		candidates := taskCandidates(exactMatches)
		if chosen, ok, err := promptAmbiguousTaskChoice(ctx, ref, candidates, tasks); err != nil {
			return api.Task{}, err
		} else if ok {
			for _, task := range exactMatches {
				if task.ID == chosen {
					return task, nil
				}
			}
		}
		return api.Task{}, ambiguousMatchCodeError("task", ref, candidates)
	}

	contains := matchTasksByContent(tasks, ref)
	if len(contains) == 1 {
		return contains[0], nil
	}
	if len(contains) > 1 && !useFuzzy(ctx) {
		candidates := taskCandidates(contains)
		if chosen, ok, err := promptAmbiguousTaskChoice(ctx, ref, candidates, tasks); err != nil {
			return api.Task{}, err
		} else if ok {
			for _, task := range contains {
				if task.ID == chosen {
					return task, nil
				}
			}
		}
		return api.Task{}, ambiguousMatchCodeError("task", ref, candidates)
	}

	if !useFuzzy(ctx) {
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

func taskCandidates(tasks []api.Task) []fuzzyCandidate {
	candidates := make([]fuzzyCandidate, 0, len(tasks))
	for _, task := range tasks {
		candidates = append(candidates, fuzzyCandidate{
			ID:   task.ID,
			Name: task.Content,
		})
	}
	if len(candidates) > 8 {
		candidates = candidates[:8]
	}
	return candidates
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

func matchTasksByContent(tasks []api.Task, ref string) []api.Task {
	refLower := strings.ToLower(ref)
	var matches []api.Task
	for _, task := range tasks {
		if strings.Contains(strings.ToLower(task.Content), refLower) {
			matches = append(matches, task)
		}
	}
	return matches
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
func matchTasksWithDueHint(tasks []api.Task, ref, hint string, now time.Time) []api.Task {
	now = now.UTC()
	if hint == "tomorrow" {
		now = now.AddDate(0, 0, 1)
	}
	target := now.Format(time.DateOnly)
	ref = strings.ToLower(ref)
	var matches []api.Task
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
		matches = append(matches, *task)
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
