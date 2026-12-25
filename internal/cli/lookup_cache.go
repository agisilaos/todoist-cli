package cli

import (
	"strings"

	"github.com/agisilaos/todoist-cli/internal/api"
)

type lookupCache struct {
	projectsLoaded  bool
	exactProjectIDs map[string]string
	projects        []api.Project

	sectionsByProject map[string][]api.Section

	labelsLoaded bool
	labels       []api.Label

	activeTasksLoaded bool
	activeTasks       []api.Task

	filtersLoaded bool
	filters       []api.Filter

	collaboratorsByProject map[string][]api.Collaborator

	workspacesLoaded bool
	workspaces       []api.Workspace
}

func (ctx *Context) cache() *lookupCache {
	if ctx == nil {
		return nil
	}
	if ctx.lookupCache == nil {
		ctx.lookupCache = &lookupCache{
			sectionsByProject:      map[string][]api.Section{},
			collaboratorsByProject: map[string][]api.Collaborator{},
		}
	}
	return ctx.lookupCache
}

// Bound retained input even when a batch uses many spellings of one name.
const (
	maxProjectRefs     = 64
	maxProjectRefBytes = 256
)

func (cache *lookupCache) rememberProjectID(ref, id string) {
	if cache == nil || len(cache.exactProjectIDs) >= maxProjectRefs || len(ref) > maxProjectRefBytes {
		return
	}
	if cache.exactProjectIDs == nil {
		cache.exactProjectIDs = make(map[string]string)
	}
	// Avoid retaining a larger input buffer through a substring.
	cache.exactProjectIDs[strings.Clone(ref)] = id
}

func cloneSlice[T any](in []T) []T {
	if len(in) == 0 {
		return nil
	}
	out := make([]T, len(in))
	copy(out, in)
	return out
}
