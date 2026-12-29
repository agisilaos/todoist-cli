package cli

import (
	"fmt"
	"io"
	"strings"
	"unicode"
)

// Eligibility is checked before loading configuration or dispatching commands:
// mutation commands also reuse list writers for their successful results.
func idsOnlyEligible(args []string, help bool) bool {
	if len(args) == 0 || help || args[0] == "help" {
		return true
	}
	switch args[0] {
	case "today", "upcoming", "completed", "activity":
		return true
	case "inbox":
		return len(args) == 1 || args[1] == "help" || strings.HasPrefix(args[1], "-")
	case "task", "project", "section", "label", "comment", "filter", "workspace", "reminder", "notification":
		// A bare resource command prints help.
		if len(args) == 1 {
			return true
		}
		return args[1] == "help" || args[1] == "list" || args[1] == "ls" ||
			(args[0] == "project" && args[1] == "collaborators") ||
			(args[0] == "filter" && args[1] == "show")
	}
	return false
}

func writeIDs[T any](ctx *Context, items []T, idOf func(T) string, cursor string) error {
	// Validate the entire fetched collection before emitting any IDs.
	ids := make([]string, len(items))
	for i := range items {
		id := idOf(items[i])
		ids[i] = id
		if id == "" || strings.ContainsFunc(id, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }) {
			return fmt.Errorf("invalid ID at result %d: expected a nonempty ID without whitespace or control characters", i+1)
		}
	}
	var line []byte
	for _, id := range ids {
		line = append(line[:0], id...)
		line = append(line, '\n')
		if n, err := ctx.Stdout.Write(line); err != nil {
			return err
		} else if n != len(line) {
			return io.ErrShortWrite
		}
	}
	return writeCursorNotice(ctx, cursor)
}
