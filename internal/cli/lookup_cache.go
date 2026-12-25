package cli

import (
	"strings"

	"github.com/agisilaos/todoist-cli/internal/api"
	appassignees "github.com/agisilaos/todoist-cli/internal/app/assignees"
)

type lookupCache struct {
	projectsLoaded  bool
	exactProjectIDs map[string]string
	projects        []api.Project

	sectionsByProject map[string][]api.Section
	sectionIDs        sectionIDCache

	labelsLoaded bool
	labels       []api.Label

	activeTasksLoaded bool
	activeTasks       []api.Task

	filtersLoaded bool
	filters       []api.Filter

	assigneeIDs            map[assigneeRefKey]string
	collaboratorsByProject map[string][]appassignees.Collaborator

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
			collaboratorsByProject: map[string][]appassignees.Collaborator{},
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

type sectionRef struct{ project, name string }

// Keep the first match inline so a single lookup needs no map.
type sectionIDCache struct {
	first   sectionRef
	firstID string
	more    map[sectionRef]string
}

const (
	maxSectionRefs     = 64
	maxSectionRefBytes = 256
)

func (c *sectionIDCache) lookup(ref sectionRef) (string, bool) {
	if c.first.name != "" && c.first == ref {
		return c.firstID, true
	}
	id, ok := c.more[ref]
	return id, ok
}

func (c *sectionIDCache) remember(ref sectionRef, id string) {
	if len(c.more) >= maxSectionRefs-1 || len(ref.name) > maxSectionRefBytes || len(ref.project) > maxSectionRefBytes {
		return
	}
	// Bound retained input even if the caller passed substrings.
	ref.name = strings.Clone(ref.name)
	ref.project = strings.Clone(ref.project)
	if c.first.name == "" {
		c.first, c.firstID = ref, id
		return
	}
	if c.more == nil {
		c.more = make(map[sectionRef]string)
	}
	c.more[ref] = id
}

type assigneeRefKey struct{ project, ref string }

const (
	maxAssigneeRefs     = 64
	maxAssigneeRefBytes = 256
)

func (cache *lookupCache) rememberAssignee(key assigneeRefKey, id string) {
	if len(cache.assigneeIDs) >= maxAssigneeRefs || len(key.project) > maxAssigneeRefBytes || len(key.ref) > maxAssigneeRefBytes {
		return
	}
	if cache.assigneeIDs == nil {
		cache.assigneeIDs = make(map[assigneeRefKey]string)
	}
	key.project = strings.Clone(key.project)
	key.ref = strings.Clone(key.ref)
	cache.assigneeIDs[key] = id
}
