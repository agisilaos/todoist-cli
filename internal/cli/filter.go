package cli

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/agisilaos/todoist-cli/internal/api"
	appfilters "github.com/agisilaos/todoist-cli/internal/app/filters"
	"github.com/agisilaos/todoist-cli/internal/output"
)

func filterCommand(ctx *Context, args []string) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		printFilterHelp(ctx.Stdout)
		return nil
	}
	sub := canonicalSubcommand(args[0], map[string]string{
		"ls":  "list",
		"rm":  "delete",
		"del": "delete",
	})
	switch sub {
	case "list":
		return filterList(ctx, args[1:])
	case "show":
		return filterShow(ctx, args[1:])
	case "add":
		return filterAdd(ctx, args[1:])
	case "update":
		return filterUpdate(ctx, args[1:])
	case "delete":
		return filterDelete(ctx, args[1:])
	default:
		return unknownCommand("filter", args[0])
	}
}

func filterList(ctx *Context, args []string) error {
	fs := newFlagSet("filter list")
	var help bool
	bindHelpFlag(fs, &help)
	if err := parseFlagsOnly(fs, args); err != nil {
		return &CodeError{Code: exitUsage, Err: err}
	}
	if help {
		printFilterHelp(ctx.Stdout)
		return nil
	}
	if err := ensureClient(ctx); err != nil {
		return err
	}
	filters, reqID, err := listAllFilters(ctx)
	if err != nil {
		return err
	}
	setRequestID(ctx, reqID)
	return writeFilterList(ctx, filters)
}

func filterShow(ctx *Context, args []string) error {
	fs := newFlagSet("filter show")
	var sorting taskSortOptions
	sorting.bind(fs)
	var help bool
	bindHelpFlag(fs, &help)
	if err := parseFlagSetInterspersed(fs, args); err != nil {
		return &CodeError{Code: exitUsage, Err: err}
	}
	if help {
		printFilterHelp(ctx.Stdout)
		return nil
	}
	if err := sorting.validate(); err != nil {
		return err
	}
	ref := strings.TrimSpace(strings.Join(fs.Args(), " "))
	if ref == "" {
		return &CodeError{Code: exitUsage, Err: errors.New("filter show requires a filter reference")}
	}
	if err := ensureClient(ctx); err != nil {
		return err
	}
	filter, err := resolveFilterRef(ctx, ref)
	if err != nil {
		return err
	}
	tasks, _, err := listTasksByFilter(ctx, filter.Query, "", 50, true)
	if err != nil {
		return err
	}
	if err := sorting.apply(tasks); err != nil {
		return err
	}
	return writeTaskList(ctx, tasks, "", false)
}

func filterAdd(ctx *Context, args []string) error {
	fs := newFlagSet("filter add")
	var name string
	var queryStr string
	var color string
	var favorite bool
	var help bool
	fs.StringVar(&name, "name", "", "Filter name")
	fs.StringVar(&queryStr, "query", "", "Filter query")
	fs.StringVar(&color, "color", "", "Color")
	fs.BoolVar(&favorite, "favorite", false, "Favorite")
	bindHelpFlag(fs, &help)
	if err := parseFlagsOnly(fs, args); err != nil {
		return &CodeError{Code: exitUsage, Err: err}
	}
	if help {
		printFilterHelp(ctx.Stdout)
		return nil
	}
	body, err := appfilters.BuildAddPayload(appfilters.AddInput{
		Name:     name,
		Query:    queryStr,
		Color:    color,
		Favorite: favorite,
	})
	if err != nil {
		return &CodeError{Code: exitUsage, Err: err}
	}
	if err := ensureClient(ctx); err != nil {
		return err
	}
	if ctx.Global.DryRun {
		return writeDryRun(ctx, "filter add", body)
	}
	reqCtx, cancel := requestContext(ctx)
	filter, reqID, err := ctx.Client.AddFilter(reqCtx, body)
	cancel()
	if err != nil {
		return err
	}
	setRequestID(ctx, reqID)
	return writeFilterList(ctx, []api.Filter{filter})
}

func filterUpdate(ctx *Context, args []string) error {
	fs := newFlagSet("filter update")
	var ref string
	var name string
	var queryStr string
	var color string
	var favorite bool
	var unfavorite bool
	var help bool
	fs.StringVar(&ref, "id", "", "Filter ID or name")
	fs.StringVar(&name, "name", "", "Filter name")
	fs.StringVar(&queryStr, "query", "", "Filter query")
	fs.StringVar(&color, "color", "", "Color")
	fs.BoolVar(&favorite, "favorite", false, "Favorite")
	fs.BoolVar(&unfavorite, "unfavorite", false, "Unfavorite")
	bindHelpFlag(fs, &help)
	if err := parseFlagSetInterspersed(fs, args); err != nil {
		return &CodeError{Code: exitUsage, Err: err}
	}
	if help {
		printFilterHelp(ctx.Stdout)
		return nil
	}
	if err := checkOperand(fs, "id", true); err != nil {
		return err
	}
	if ref == "" && len(fs.Args()) > 0 {
		ref = strings.Join(fs.Args(), " ")
	}
	var err error
	ref, body, err := appfilters.BuildUpdatePayload(appfilters.UpdateInput{
		Ref:        ref,
		Name:       name,
		Query:      queryStr,
		Color:      color,
		Favorite:   favorite,
		Unfavorite: unfavorite,
	})
	if err != nil {
		return &CodeError{Code: exitUsage, Err: err}
	}
	if err := ensureClient(ctx); err != nil {
		return err
	}
	filter, err := resolveFilterRef(ctx, ref)
	if err != nil {
		return err
	}
	if ctx.Global.DryRun {
		return writeDryRun(ctx, "filter update", map[string]any{"id": filter.ID, "payload": body})
	}
	reqCtx, cancel := requestContext(ctx)
	out, reqID, err := ctx.Client.UpdateFilter(reqCtx, filter.ID, body)
	cancel()
	if err != nil {
		return err
	}
	setRequestID(ctx, reqID)
	return writeFilterList(ctx, []api.Filter{out})
}

func filterDelete(ctx *Context, args []string) error {
	fs := newFlagSet("filter delete")
	var ref string
	var yes bool
	var help bool
	fs.StringVar(&ref, "id", "", "Filter ID or name")
	fs.BoolVar(&yes, "yes", false, "Skip confirmation")
	bindHelpFlag(fs, &help)
	if err := parseFlagSetInterspersed(fs, args); err != nil {
		return &CodeError{Code: exitUsage, Err: err}
	}
	if help {
		printFilterHelp(ctx.Stdout)
		return nil
	}
	if err := checkOperand(fs, "id", true); err != nil {
		return err
	}
	if ref == "" && len(fs.Args()) > 0 {
		ref = strings.Join(fs.Args(), " ")
	}
	var err error
	ref, err = appfilters.ValidateDelete(appfilters.DeleteInput{Ref: ref, Yes: yes, Force: ctx.Global.Force})
	if err != nil {
		return &CodeError{Code: exitUsage, Err: err}
	}
	if err := ensureClient(ctx); err != nil {
		return err
	}
	filter, err := resolveFilterRef(ctx, ref)
	if err != nil {
		return err
	}
	if ctx.Global.DryRun {
		return writeDryRun(ctx, "filter delete", map[string]any{"id": filter.ID})
	}
	reqCtx, cancel := requestContext(ctx)
	reqID, err := ctx.Client.DeleteFilter(reqCtx, filter.ID)
	cancel()
	if err != nil {
		return err
	}
	setRequestID(ctx, reqID)
	return writeSimpleResult(ctx, "deleted", filter.ID)
}

func resolveFilterRef(ctx *Context, ref string) (api.Filter, error) {
	filters, reqID, err := filterSnapshot(ctx)
	if err != nil {
		return api.Filter{}, err
	}
	setRequestID(ctx, reqID)
	lookup := &ctx.cache().filterLookup
	fuzzy := useFuzzy(ctx)
	if i, ok := lookup.lookup(ref, fuzzy); ok {
		return filters[i], nil
	}
	if lookup.references == nil {
		lookup.references = make([]appfilters.Reference, len(filters))
		for i := range filters {
			lookup.references[i] = appfilters.Reference{ID: filters[i].ID, Name: filters[i].Name}
		}
	}
	result, err := appfilters.ResolveReference(appfilters.ResolveReferenceInput{
		Ref:         ref,
		References:  lookup.references,
		EnableFuzzy: fuzzy,
	})
	if err != nil {
		return api.Filter{}, &CodeError{Code: exitUsage, Err: err}
	}
	if result.ResolvedID != "" {
		if i := lastFilterIndex(filters, result.ResolvedID); i >= 0 {
			lookup.remember(ref, fuzzy, i)
			return filters[i], nil
		}
	}
	if len(result.Ambiguous) > 1 {
		if chosen, ok, err := promptAmbiguousChoice(ctx, "filter", result.Normalized, result.Ambiguous); err != nil {
			return api.Filter{}, err
		} else if ok {
			if i := lastFilterIndex(filters, chosen); i >= 0 {
				return filters[i], nil
			}
		}
		return api.Filter{}, ambiguousMatchCodeError("filter", result.Normalized, result.Ambiguous)
	}
	return api.Filter{}, &CodeError{Code: exitNotFound, Err: fmt.Errorf("filter %q not found", result.Normalized)}
}

// Preserve the last-record-wins behavior of the original ID map.
func lastFilterIndex(filters []api.Filter, id string) int {
	for i := len(filters) - 1; i >= 0; i-- {
		if filters[i].ID == id {
			return i
		}
	}
	return -1
}

func listAllFilters(ctx *Context) ([]api.Filter, string, error) {
	filters, reqID, err := filterSnapshot(ctx)
	return slices.Clone(filters), reqID, err
}

// filterSnapshot borrows the read-only list behind the cached indices.
func filterSnapshot(ctx *Context) ([]api.Filter, string, error) {
	if cache := ctx.cache(); cache != nil && cache.filtersLoaded {
		// Cached empty lists historically serialize as null, fresh ones as [].
		if len(cache.filters) == 0 {
			return nil, ctx.RequestID, nil
		}
		return cache.filters, ctx.RequestID, nil
	}
	reqCtx, cancel := requestContext(ctx)
	filters, reqID, err := ctx.Client.FetchFilters(reqCtx)
	cancel()
	if err != nil {
		return nil, reqID, err
	}
	if cache := ctx.cache(); cache != nil {
		cache.filters = filters
		cache.filterLookup = filterLookup{}
		cache.filtersLoaded = true
	}
	return filters, reqID, nil
}

func writeFilterList(ctx *Context, filters []api.Filter) error {
	if ctx.Mode == output.ModeIDsOnly {
		return writeIDs(ctx, filters, func(item api.Filter) string { return item.ID }, "")
	}
	if ctx.Mode == output.ModeJSON {
		return output.WriteJSON(ctx.Stdout, filters)
	}
	if ctx.Mode == output.ModeNDJSON {
		return output.WriteNDJSON(ctx.Stdout, filters)
	}
	rows := make([][]string, 0, len(filters))
	for _, f := range filters {
		fav := ""
		if f.IsFavorite {
			fav = "yes"
		}
		rows = append(rows, []string{f.ID, f.Name, f.Query, f.Color, fav})
	}
	if ctx.Mode == output.ModePlain {
		return output.WritePlain(ctx.Stdout, rows)
	}
	return output.WriteTable(ctx.Stdout, []string{"ID", "Name", "Query", "Color", "Favorite"}, rows)
}
