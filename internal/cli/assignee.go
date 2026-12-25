package cli

import (
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/agisilaos/todoist-cli/internal/api"
	appassignees "github.com/agisilaos/todoist-cli/internal/app/assignees"
)

func resolveAssigneeID(ctx *Context, assigneeRef, projectRef, taskID string) (string, error) {
	ref := strings.TrimSpace(assigneeRef)
	// Only explicit, non-fuzzy project references are stable for the invocation.
	// Task-derived projects and interactive project choices must be resolved again.
	key := assigneeRefKey{project: strings.TrimSpace(projectRef), ref: ref}
	cacheable := key.project != "" && !useFuzzy(ctx)
	if cacheable && ctx != nil && ctx.lookupCache != nil {
		if id, ok := ctx.lookupCache.assigneeIDs[key]; ok {
			return id, nil
		}
	}
	parsedRef := appassignees.ParseRef(ref)
	if ref == "" {
		return "", nil
	}
	if parsedRef.IsMe {
		reqCtx, cancel := requestContext(ctx)
		id, reqID, err := ctx.Client.SyncCurrentUserID(reqCtx)
		cancel()
		if err != nil {
			return "", err
		}
		setRequestID(ctx, reqID)
		return id, nil
	}
	if parsedRef.ID != "" {
		return parsedRef.ID, nil
	}

	projectID := ""
	if key.project != "" {
		id, err := resolveProjectID(ctx, projectRef)
		if err != nil {
			return "", err
		}
		projectID = id
	} else if strings.TrimSpace(taskID) != "" {
		reqCtx, cancel := requestContext(ctx)
		var task api.Task
		reqID, err := ctx.Client.Get(reqCtx, "/tasks/"+taskID, nil, &task)
		cancel()
		if err != nil {
			return "", err
		}
		setRequestID(ctx, reqID)
		projectID = task.ProjectID
	}
	if projectID == "" {
		return "", &CodeError{Code: exitUsage, Err: errors.New("--project is required when assignee is not an ID or \"me\"")}
	}

	collaborators, err := collaboratorSnapshot(ctx, projectID)
	if err != nil {
		return "", err
	}
	id, candidates, found := appassignees.MatchCollaboratorID(ref, collaborators)
	if found {
		if cacheable {
			ctx.cache().rememberAssignee(key, id)
		}
		return id, nil
	}
	if len(candidates) > 1 {
		if chosen, ok, err := promptAmbiguousChoice(ctx, "assignee", ref, candidates); err != nil {
			return "", err
		} else if ok {
			return chosen, nil
		}
		return "", ambiguousMatchCodeError("assignee", ref, candidates)
	}
	return "", &CodeError{Code: exitNotFound, Err: fmt.Errorf("assignee %q not found", ref)}
}

// collaboratorSnapshot returns read-only matching data for this project.
func collaboratorSnapshot(ctx *Context, projectID string) ([]appassignees.Collaborator, error) {
	if cache := ctx.cache(); cache != nil {
		if collaborators, ok := cache.collaboratorsByProject[projectID]; ok {
			return collaborators, nil
		}
	}
	query := url.Values{}
	query.Set("limit", "200")
	all, _, err := fetchPaginated[api.Collaborator](ctx, "/projects/"+projectID+"/collaborators", query, true)
	if err != nil {
		return nil, err
	}
	collaborators := make([]appassignees.Collaborator, len(all))
	for i, c := range all {
		collaborators[i] = appassignees.Collaborator{ID: c.ID, Name: c.Name, Email: c.Email}
	}
	if cache := ctx.cache(); cache != nil {
		cache.collaboratorsByProject[projectID] = collaborators
	}
	return collaborators, nil
}
