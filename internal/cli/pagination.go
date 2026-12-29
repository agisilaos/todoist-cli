package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
)

type resultPage[T any] struct {
	Results    []T    `json:"results"`
	NextCursor string `json:"next_cursor"`
}
type completedPage[T any] struct {
	Items      []T    `json:"items"`
	NextCursor string `json:"next_cursor"`
}

func fetchPaginated[T any](ctx *Context, path string, query url.Values, all bool, strict ...bool) ([]T, string, error) {
	q := query
	var seen map[string]bool
	items := make([]T, 0)
	var next string
	completedPath := path == "/tasks/completed/by_completion_date" || path == "/tasks/completed/by_due_date"
	validate := len(strict) > 0 && strict[0]
	for {
		var results []T
		var response any
		switch {
		case validate:
			response = new(map[string]json.RawMessage)
		case completedPath:
			response = new(completedPage[T])
		default:
			response = new(resultPage[T])
		}
		reqCtx, cancel := requestContext(ctx)
		reqID, err := ctx.Client.Get(reqCtx, path, q, response)
		cancel()
		if err != nil {
			return nil, "", err
		}
		setRequestID(ctx, reqID)
		switch page := response.(type) {
		case *resultPage[T]:
			results, next = page.Results, page.NextCursor
		case *completedPage[T]:
			results, next = page.Items, page.NextCursor
		case *map[string]json.RawMessage:
			raw := *page
			next = ""
			field := "results"
			if completedPath {
				field = "items"
			}
			collection, ok := raw[field]
			if !ok || string(collection) == "null" || json.Unmarshal(collection, &results) != nil || results == nil {
				return nil, "", errors.New("task page missing a valid collection")
			}
			cursor, ok := raw["next_cursor"]
			if !ok {
				return nil, "", errors.New("task page missing cursor evidence")
			}
			if string(cursor) != "null" {
				if json.Unmarshal(cursor, &next) != nil || next == "" {
					return nil, "", errors.New("task page invalid cursor evidence")
				}
			}
		}
		if len(items) == 0 && results != nil {
			items = results
		} else {
			items = append(items, results...)
		}
		if !all || next == "" {
			break
		}
		if seen == nil {
			q = cloneQuery(query)
			seen = map[string]bool{q.Get("cursor"): true}
		}
		if seen[next] {
			return nil, "", errors.New("pagination cursor cycle")
		}
		seen[next] = true
		q.Set("cursor", next)
	}
	return items, next, nil
}

func cloneQuery(in url.Values) url.Values {
	if in == nil {
		return url.Values{}
	}
	out := make(url.Values, len(in))
	for k, vs := range in {
		cp := make([]string, len(vs))
		copy(cp, vs)
		out[k] = cp
	}
	return out
}

func writeCursorNotice(ctx *Context, cursor string) error {
	if cursor == "" {
		return nil
	}
	_, err := fmt.Fprintf(ctx.Stderr, "More available. Use --cursor %q\n", cursor)
	return err
}
