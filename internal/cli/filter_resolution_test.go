package cli

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/agisilaos/todoist-cli/internal/api"
)

func filterResolutionContext(filters []api.Filter) *Context {
	ctx := &Context{Global: GlobalOptions{NoInput: true}}
	ctx.cache().filtersLoaded = true
	ctx.cache().filters = filters
	return ctx
}

func TestFilterResolutionPrecedence(t *testing.T) {
	ctx := filterResolutionContext([]api.Filter{
		{ID: "a", Name: "Kitchen"},
		{ID: "b", Name: "Kitchen"},
		{ID: "a", Name: "Last record", Query: "today", IsFavorite: true},
		{ID: "c", Name: "42"},
		{ID: "42", Name: "Inbox"},
	})
	copied, _, err := listAllFilters(ctx)
	if err != nil {
		t.Fatal(err)
	}
	copied[0].Name = "Changed"
	for range 2 {
		for _, tc := range []struct {
			ref   string
			index int
		}{
			{" Kitchen ", 2}, {"id:a", 2}, {"kitchen", 2}, {"42", 4}, {"https://app.todoist.com/app/filter/inbox-42", 4},
		} {
			got, err := resolveFilterRef(ctx, tc.ref)
			if err != nil || got != ctx.cache().filters[tc.index] {
				t.Fatalf("%q got %+v, %v", tc.ref, got, err)
			}
		}
	}
}

func TestFilterResolutionFuzzyAndErrors(t *testing.T) {
	ctx := filterResolutionContext([]api.Filter{{ID: "a", Name: "Plan A"}, {ID: "b", Name: "Plan B"}})
	ctx.Fuzzy = true
	if f, err := resolveFilterRef(ctx, "lan A"); err != nil || f.ID != "a" {
		t.Fatal(f, err)
	}
	for range 2 {
		_, err := resolveFilterRef(ctx, "Plan")
		var ambiguous *AmbiguousMatchError
		if !errors.As(err, &ambiguous) || !slices.Equal(ambiguous.Matches, []string{"Plan A", "Plan B"}) {
			t.Fatalf("unexpected ambiguity: %v", err)
		}
	}
	ctx.Fuzzy = false
	for _, tc := range []struct {
		ref  string
		code int
	}{{"lan A", exitNotFound}, {"id:", exitUsage}, {"https://app.todoist.com/app/task/abc-42", exitUsage}} {
		_, err := resolveFilterRef(ctx, tc.ref)
		var ce *CodeError
		if !errors.As(err, &ce) || ce.Code != tc.code {
			t.Fatalf("%q got %v, want code %d", tc.ref, err, tc.code)
		}
	}
}

func TestFilterResolutionVerboseCacheHit(t *testing.T) {
	ctx := filterResolutionContext([]api.Filter{{ID: "a", Name: "Home"}})
	var buf bytes.Buffer
	ctx.Stderr = &buf
	ctx.Global.Verbose = true
	for _, id := range []string{"first", "second"} {
		ctx.RequestID = id
		if _, err := resolveFilterRef(ctx, "Home"); err != nil {
			t.Fatal(err)
		}
	}
	if got := buf.String(); got != "request_id=first\nrequest_id=second\n" {
		t.Fatalf("unexpected diagnostics %q", got)
	}
}

func TestFilterResolutionRepeatedAllocations(t *testing.T) {
	ctx := filterResolutionContext([]api.Filter{{ID: "a", Name: "Home"}, {ID: "b", Name: "Work"}})
	allocs := testing.AllocsPerRun(100, func() {
		for _, ref := range []string{"Home", "Work"} {
			if f, err := resolveFilterRef(ctx, ref); err != nil || f.Name != ref {
				t.Fatal(f, err)
			}
		}
	})
	if allocs != 0 {
		t.Fatalf("two repeated lookups allocated %.2f times, want zero", allocs)
	}
}

func BenchmarkResolveFilterRef(b *testing.B) {
	filters := make([]api.Filter, 100)
	for i := range filters {
		filters[i] = api.Filter{ID: fmt.Sprint(i + 1), Name: fmt.Sprintf("Focus %03d", i)}
	}
	for _, mode := range []string{"first", "repeat", "rotate8"} {
		b.Run(mode, func(b *testing.B) {
			ctx := filterResolutionContext(filters)
			fresh := *ctx.cache()
			names := make([]string, 8)
			for i := range names {
				names[i] = fmt.Sprintf("focus %03d", 99-i)
			}
			i := 0
			b.ReportAllocs()
			for b.Loop() {
				if mode == "first" {
					*ctx.cache() = fresh
				}
				if f, err := resolveFilterRef(ctx, names[i]); err != nil || f != filters[99-i] {
					b.Fatal(f, err)
				}
				if mode == "rotate8" {
					i = (i + 1) % len(names)
				}
			}
		})
	}
}

func TestFilterResolutionCacheBounds(t *testing.T) {
	filters := make([]api.Filter, maxFilterRefs+1)
	for i := range filters {
		filters[i] = api.Filter{ID: fmt.Sprint(i + 1), Name: fmt.Sprintf("Queue %03d", i)}
	}
	ctx := filterResolutionContext(filters)
	padded := fmt.Sprintf("%*s", maxFilterRefBytes+1, filters[0].Name)
	if f, err := resolveFilterRef(ctx, padded); err != nil || f != filters[0] {
		t.Fatal(f, err)
	}
	if ctx.cache().filterLookup.firstRef != "" {
		t.Fatal("oversized reference retained")
	}
	for _, want := range filters {
		if got, err := resolveFilterRef(ctx, want.Name); err != nil || got != want {
			t.Fatal(got, err)
		}
	}
	if n := 1 + len(ctx.cache().filterLookup.more); n != maxFilterRefs {
		t.Fatalf("cached %d references, want %d", n, maxFilterRefs)
	}
}

func TestFilterResolutionEmptyList(t *testing.T) {
	ctx := filterResolutionContext([]api.Filter{})
	filters, _, err := listAllFilters(ctx)
	if err != nil || filters != nil {
		t.Fatalf("cached empty list got %#v, %v, want nil", filters, err)
	}
}
