package cli

import (
	"errors"
	"fmt"
	"github.com/agisilaos/todoist-cli/internal/api"
	apptasks "github.com/agisilaos/todoist-cli/internal/app/tasks"
	"github.com/agisilaos/todoist-cli/internal/output"
	"net/url"
)

func writeExpandedTaskView(ctx *Context, task api.Task, full bool, sorting taskSortOptions) error {
	if !apptasks.ValidTaskID(task.ID) {
		return errors.New("expanded parent identity unavailable")
	}
	query := url.Values{"parent_id": {task.ID}, "limit": {"200"}}
	children, _, err := fetchPaginated[api.Task](ctx, "/tasks", query, true, true)
	if err != nil {
		return err
	}
	seen := make(map[string]bool, len(children)+1)
	seen[task.ID] = true
	for i := range children {
		child := &children[i]
		if !apptasks.ValidTaskID(child.ID) || seen[child.ID] {
			return errors.New("expanded children missing or duplicate identity")
		}
		seen[child.ID] = true
		for _, field := range []string{"checked", "is_deleted"} {
			if value, ok := child.ResponseFact(field).Bool(); ok && value {
				return errors.New("expanded child contradicts active collection")
			}
		}
		parentFact := child.ResponseFact("parent_id")
		if parent, ok := parentFact.Text(); ok && parent != task.ID {
			return errors.New("expanded child returned contradictory parent")
		}
		if parentFact.State == api.ResponseNull || parentFact.State == api.ResponseInvalid {
			return errors.New("expanded child returned no parent")
		}
	}
	if err := sorting.apply(children); err != nil {
		return err
	}
	if ctx.Mode == output.ModeJSON || ctx.Mode == output.ModeNDJSON {
		if err := writeTaskResponseIssues(ctx, []api.Task{task}, children); err != nil {
			return err
		}
		var values any = children
		if ctx.Global.TaskOutputVersion == 2 {
			values = faithfulTasks(children)
		}
		return writeStructuredValue(ctx, map[string]any{"task": taskResourceValue(ctx, task), "children": values, "children_complete": true})
	}
	if err := writeTaskView(ctx, task, full); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(ctx.Stdout, "\nDirect active children: %d (all pages fetched)\n", len(children)); err != nil {
		return err
	}
	return writeTaskList(ctx, children, "", false)
}
