package cli

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"github.com/agisilaos/todoist-cli/internal/api"
	"github.com/agisilaos/todoist-cli/internal/authorization"
	"github.com/agisilaos/todoist-cli/internal/config"
)

func TestResolveSectionIDScopeAndPrecedence(t *testing.T) {
	ctx := &Context{Global: GlobalOptions{NoInput: true}}
	sections := ctx.cache().sectionsByProject
	sections[""] = []api.Section{{ID: "first", Name: "Kitchen"}, {ID: "second", Name: "Kitchen"}, {ID: "numeric", Name: "123"}}
	sections["p"] = []api.Section{{ID: "local", Name: "Kitchen"}, {ID: "greek", Name: "Σπίτι"}}
	copyOfSections, err := listAllSections(ctx, "p")
	if err != nil {
		t.Fatal(err)
	}
	copyOfSections[0].Name = "Changed"
	for range 2 {
		for _, tc := range []struct{ scope, ref, want string }{
			{"", "Kitchen", "first"}, {"p", "Kitchen", "local"}, {" p ", " kitchen ", "local"}, {"p", "ΣΠΊΤΙ", "greek"}, {"", "123", "123"}, {"", "id:Kitchen", "Kitchen"}, {"", " unknown ", "unknown"},
		} {
			got, err := resolveSectionID(ctx, tc.ref, tc.scope)
			if err != nil || got != tc.want {
				t.Fatalf("%q in %q got %q, %v, want %q", tc.ref, tc.scope, got, err, tc.want)
			}
		}
	}
}

func TestResolveSectionIDAliasRefresh(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/sections" || r.URL.Query().Get("project_id") != "42" {
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, `{"results":[{"id":"new","name":"Ready"}],"next_cursor":""}`)
	}))
	defer server.Close()
	ctx := &Context{Token: "token", Client: api.NewClient(server.URL, "token", time.Second, authorization.Resolve(nil, "credentials", true)), Config: config.Config{TimeoutSeconds: 2}}
	ctx.cache().projectsLoaded = true
	ctx.cache().projects = []api.Project{{Name: "Work", ID: "42"}}
	ctx.cache().sectionsByProject["42"] = []api.Section{{Name: "Ready", ID: "old"}}
	if got, err := resolveSectionID(ctx, "Ready", "42"); err != nil || got != "old" {
		t.Fatal(got, err)
	}
	if _, err := listAllSections(ctx, "Work"); err != nil {
		t.Fatal(err)
	}
	for _, scope := range []string{"42", "Work"} {
		if got, err := resolveSectionID(ctx, "Ready", scope); err != nil || got != "new" {
			t.Fatal(scope, got, err)
		}
	}
}

func TestResolveSectionIDFuzzyPolicy(t *testing.T) {
	ctx := &Context{Fuzzy: true, Global: GlobalOptions{NoInput: true}}
	ctx.cache().sectionsByProject[""] = []api.Section{{ID: "a", Name: "Plan A"}, {ID: "b", Name: "Plan B"}}
	if got, err := resolveSectionID(ctx, "lan A", ""); err != nil || got != "a" {
		t.Fatal(got, err)
	}
	_, err := resolveSectionID(ctx, "Plan", "")
	var ambiguous *AmbiguousMatchError
	if !errors.As(err, &ambiguous) || !slices.Equal(ambiguous.Matches, []string{"Plan A", "Plan B"}) {
		t.Fatalf("unexpected ambiguity: %v", err)
	}
	ctx.Fuzzy = false
	for _, ref := range []string{"lan A", "Plan"} {
		if got, err := resolveSectionID(ctx, ref, ""); err != nil || got != ref {
			t.Fatal(got, err)
		}
	}
}

func TestResolveSectionIDRepeatedAllocations(t *testing.T) {
	ctx := &Context{}
	ctx.cache().sectionsByProject["p"] = []api.Section{{ID: "a", Name: "Ready"}, {ID: "b", Name: "Done"}}
	allocs := testing.AllocsPerRun(100, func() {
		for _, ref := range []string{"ready", "done"} {
			if got, err := resolveSectionID(ctx, ref, "p"); err != nil || got == ref {
				t.Fatal(got, err)
			}
		}
	})
	if allocs != 0 {
		t.Fatalf("repeated exact lookups allocated %.2f times, want zero", allocs)
	}
}

func TestResolveSectionIDCacheBounds(t *testing.T) {
	ctx := &Context{}
	sections := make([]api.Section, maxSectionRefs+1)
	for i := range sections {
		sections[i] = api.Section{ID: fmt.Sprint(i), Name: fmt.Sprintf("Queue %03d", i)}
	}
	ctx.cache().sectionsByProject[""] = sections
	padded := fmt.Sprintf("%*s", maxSectionRefBytes+1, sections[0].Name)
	if got, err := resolveSectionID(ctx, padded, ""); err != nil || got != "0" {
		t.Fatal(got, err)
	}
	if ctx.cache().sectionIDs.first.name != "" {
		t.Fatal("oversized input retained")
	}
	for _, s := range sections {
		if got, err := resolveSectionID(ctx, s.Name, ""); err != nil || got != s.ID {
			t.Fatal(got, err)
		}
	}
	if n := 1 + len(ctx.cache().sectionIDs.more); n != maxSectionRefs {
		t.Fatalf("cached %d references, want %d", n, maxSectionRefs)
	}
}

func BenchmarkResolveSectionID(b *testing.B) {
	for _, n := range []int{20, 500} {
		sections := make([]api.Section, n)
		for i := range sections {
			sections[i] = api.Section{ID: fmt.Sprint(i), Name: fmt.Sprintf("Queue %03d", i)}
		}
		for _, mode := range []string{"first", "repeat", "rotate8"} {
			b.Run(fmt.Sprintf("%d-%s", n, mode), func(b *testing.B) {
				ctx := &Context{}
				scope := ""
				if n == 20 {
					scope = "p"
				}
				ctx.cache().sectionsByProject[scope] = sections
				refs := make([]string, 8)
				for i := range refs {
					refs[i] = fmt.Sprintf("queue %03d", n-1-i)
				}
				i := 0
				b.ReportAllocs()
				for b.Loop() {
					if mode == "first" {
						ctx.cache().sectionIDs = sectionIDCache{}
					}
					if got, err := resolveSectionID(ctx, refs[i], scope); err != nil || got != sections[n-1-i].ID {
						b.Fatal(got, err)
					}
					if mode == "rotate8" {
						i = (i + 1) % len(refs)
					}
				}
			})
		}
	}
}
