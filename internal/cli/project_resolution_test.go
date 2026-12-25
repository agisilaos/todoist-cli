package cli

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/agisilaos/todoist-cli/internal/api"
)

func projectResolutionContext(projects []api.Project) *Context {
	ctx := &Context{Global: GlobalOptions{NoInput: true}}
	ctx.cache().projects = projects
	ctx.cache().projectsLoaded = true
	return ctx
}

func TestResolveProjectIDExactNames(t *testing.T) {
	ctx := projectResolutionContext([]api.Project{
		{ID: "first", Name: "Σπίτι"}, {ID: "second", Name: "ΣΠΊΤΙ"},
		{ID: "k", Name: "Kitchen"}, {ID: "numeric", Name: "123"},
	})
	projects, err := listAllProjects(ctx)
	if err != nil {
		t.Fatal(err)
	}
	projects[0].Name = "Changed"
	for range 2 {
		for _, tc := range []struct{ ref, want string }{
			{"ΣΠΊΤΙ", "first"}, {"  σπίτι ", "first"}, {"Kitchen", "k"}, {"123", "123"}, {"id:Kitchen", "Kitchen"}, {" unknown ", "unknown"},
		} {
			got, err := resolveProjectID(ctx, tc.ref)
			if err != nil || got != tc.want {
				t.Fatalf("%q got %q, %v, want %q", tc.ref, got, err, tc.want)
			}
		}
	}
	ctx.lookupCache = nil
	ctx.cache().projects = []api.Project{{ID: "new", Name: "Kitchen"}}
	ctx.cache().projectsLoaded = true
	if got, err := resolveProjectID(ctx, "Kitchen"); err != nil || got != "new" {
		t.Fatalf("after cache reset got %q, %v", got, err)
	}
}

func TestResolveProjectIDFuzzyPolicy(t *testing.T) {
	ctx := projectResolutionContext([]api.Project{{ID: "a", Name: "Plan A"}, {ID: "b", Name: "Plan B"}})
	ctx.Fuzzy = true
	if got, err := resolveProjectID(ctx, "lan A"); err != nil || got != "a" {
		t.Fatalf("fuzzy match got %q, %v", got, err)
	}
	_, err := resolveProjectID(ctx, "Plan")
	var ambiguous *AmbiguousMatchError
	if !errors.As(err, &ambiguous) || !slices.Equal(ambiguous.Matches, []string{"Plan A", "Plan B"}) {
		t.Fatalf("unexpected ambiguity: %v", err)
	}
	ctx.Fuzzy = false
	for _, ref := range []string{"lan A", "Plan"} {
		if got, err := resolveProjectID(ctx, ref); err != nil || got != ref {
			t.Fatalf("with fuzzy off got %q, %v", got, err)
		}
	}
}

func TestResolveProjectIDRepeatedAllocations(t *testing.T) {
	ctx := projectResolutionContext([]api.Project{{ID: "p", Name: "Client"}})
	allocs := testing.AllocsPerRun(100, func() {
		if got, err := resolveProjectID(ctx, "client"); err != nil || got != "p" {
			t.Fatal(got, err)
		}
	})
	if allocs != 0 {
		t.Fatalf("repeated exact lookup allocated %.2f times, want zero", allocs)
	}
}

func BenchmarkResolveProjectID(b *testing.B) {
	projects := make([]api.Project, 200)
	for i := range projects {
		projects[i] = api.Project{ID: fmt.Sprint(i), Name: fmt.Sprintf("Client %03d", i)}
	}
	for _, mode := range []string{"first", "repeated", "rotating"} {
		b.Run(mode, func(b *testing.B) {
			ctx := projectResolutionContext(projects)
			fresh := *ctx.cache()
			names := []string{"client 199", "client 000", "client 099", "client 149"}
			ids := []string{"199", "0", "99", "149"}
			i := 0
			b.ReportAllocs()
			for b.Loop() {
				if mode == "first" {
					*ctx.cache() = fresh
				}
				if got, err := resolveProjectID(ctx, names[i]); err != nil || got != ids[i] {
					b.Fatal(got, err)
				}
				if mode == "rotating" {
					i = (i + 1) % len(names)
				}
			}
		})
	}
}

func TestResolveProjectIDCacheBounds(t *testing.T) {
	projects := make([]api.Project, maxProjectRefs+1)
	for i := range projects {
		projects[i] = api.Project{ID: fmt.Sprint(i), Name: fmt.Sprintf("Client %03d", i)}
	}
	ctx := projectResolutionContext(projects)
	padded := fmt.Sprintf("%*s", maxProjectRefBytes+1, projects[0].Name)
	if got, err := resolveProjectID(ctx, padded); err != nil || got != "0" || len(ctx.cache().exactProjectIDs) != 0 {
		t.Fatalf("oversized reference got %q, %v, cache size %d", got, err, len(ctx.cache().exactProjectIDs))
	}
	for _, p := range projects {
		if got, err := resolveProjectID(ctx, p.Name); err != nil || got != p.ID {
			t.Fatal(got, err)
		}
	}
	if n := len(ctx.cache().exactProjectIDs); n != maxProjectRefs {
		t.Fatalf("cached %d references, want %d", n, maxProjectRefs)
	}
}
