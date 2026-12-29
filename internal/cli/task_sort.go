package cli

import (
	"cmp"
	"errors"
	"flag"
	"math/big"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/agisilaos/todoist-cli/internal/api"
	apptasks "github.com/agisilaos/todoist-cli/internal/app/tasks"
)

type taskSortOptions struct {
	key, direction string
	flags          *flag.FlagSet
}

func (s *taskSortOptions) bind(fs *flag.FlagSet) {
	s.flags = fs
	fs.StringVar(&s.key, "sort", "", "due|deadline|priority|added|updated|completed|content|order|none")
	fs.StringVar(&s.direction, "sort-order", "", "asc|desc")
}
func (s taskSortOptions) validate() error {
	fail := func(text string) error { return &CodeError{Code: exitUsage, Err: errors.New(text)} }
	if s.flags != nil {
		var empty string
		s.flags.Visit(func(f *flag.Flag) {
			if (f.Name == "sort" || f.Name == "sort-order") && f.Value.String() == "" {
				empty = f.Name
			}
		})
		if empty != "" {
			return fail("--" + empty + " cannot be empty")
		}
	}
	if s.direction != "" && s.direction != "asc" && s.direction != "desc" {
		return fail("--sort-order must be asc or desc")
	}
	if s.key == "" {
		if s.direction != "" {
			return fail("--sort-order requires --sort")
		}
		return nil
	}
	switch s.key {
	case "due", "deadline", "priority", "added", "updated", "completed", "content", "order":
	case "none":
		if s.direction != "" {
			return fail("--sort none cannot have --sort-order")
		}
	default:
		return fail("unknown task sort key")
	}
	return nil
}

type taskSortKey struct {
	available bool
	text      string
	instant   time.Time
	integer   int
	number    *big.Rat
}

func explicitTaskSortKey(task api.Task, key string) taskSortKey {
	result := taskSortKey{}
	switch key {
	case "due":
		evidence, err := apptasks.DueFacts(task, false)
		if err != nil {
			return result
		}
		layout := time.DateOnly
		if evidence.Character != apptasks.DateOnly {
			layout = "2006-01-02T15:04:05.999999999"
		}
		result.text = evidence.Value.Format(layout)
		result.available = true
	case "deadline":
		value, ok := task.ResponseFact("deadline.date").Text()
		if !ok {
			return result
		}
		_, err := time.Parse(time.DateOnly, value)
		if err == nil {
			result.available = true
			result.text = value
		}
	case "added", "updated", "completed":
		value, ok := task.ResponseFact(key + "_at").Text()
		if !ok {
			return result
		}
		t, err := apptasks.ParseInstant(value)
		if err == nil {
			result.available = true
			result.instant = t
		}
	case "content":
		result.text, result.available = task.ResponseFact("content").Text()
	case "priority", "order":
		field := key
		if key == "order" {
			field = "child_order"
		}
		fact := task.ResponseFact(field)
		if fact.State != api.ResponseValue {
			return result
		}
		raw := string(fact.JSON())
		if n, err := strconv.Atoi(raw); err == nil {
			result.integer = n
			result.available = true
			return result
		}
		result.number = new(big.Rat)
		_, result.available = result.number.SetString(raw)
	}
	return result
}
func (s taskSortOptions) apply(tasks []api.Task) error {
	if s.key == "" || s.key == "none" {
		return nil
	}

	for i := range tasks {
		if !apptasks.ValidTaskID(tasks[i].ID) {
			return errors.New("sorting requires returned task IDs")
		}
	}
	if len(tasks) < 2 {
		return nil
	}
	direction := s.direction
	if direction == "" {
		direction = "asc"
		if s.key == "priority" || s.key == "added" || s.key == "updated" || s.key == "completed" {
			direction = "desc"
		}
	}
	// Key by position because duplicate IDs can have different returned facts.
	// The original position breaks ties to preserve stable order.
	type entry struct {
		source int
		key    taskSortKey
	}
	entries := make([]entry, len(tasks))
	promote := false
	for i := range tasks {
		key := explicitTaskSortKey(tasks[i], s.key)
		entries[i] = entry{i, key}
		promote = promote || key.number != nil
	}
	// Mixed integer spellings and out-of-range values require exact comparisons.
	if promote {
		for i := range entries {
			key := &entries[i].key
			if key.available && key.number == nil {
				key.number = big.NewRat(int64(key.integer), 1)
			}
		}
	}
	sort.Slice(entries, func(i, j int) bool {
		a, b := entries[i].key, entries[j].key
		if a.available != b.available {
			return a.available
		}
		comparison := 0
		if a.available {
			if a.number != nil {
				comparison = a.number.Cmp(b.number)
			} else if s.key == "priority" || s.key == "order" {
				comparison = cmp.Compare(a.integer, b.integer)
			} else if !a.instant.IsZero() || !b.instant.IsZero() {
				if a.instant.Before(b.instant) {
					comparison = -1
				} else if a.instant.After(b.instant) {
					comparison = 1
				}
			} else {
				comparison = strings.Compare(a.text, b.text)
			}
		}
		if comparison == 0 {
			left, right := entries[i].source, entries[j].source
			if tasks[left].ID == tasks[right].ID {
				return left < right
			}
			return tasks[left].ID < tasks[right].ID
		}
		if direction == "desc" {
			return comparison > 0
		}
		return comparison < 0
	})
	// Move each task once along its permutation cycle. Mark each visited
	// position as fixed so duplicate IDs need no special handling.
	for i := range entries {
		if entries[i].source == i {
			continue
		}
		saved := tasks[i]
		j := i
		for entries[j].source != i {
			k := entries[j].source
			tasks[j] = tasks[k]
			entries[j].source = j
			j = k
		}
		tasks[j] = saved
		entries[j].source = j
	}
	return nil
}
