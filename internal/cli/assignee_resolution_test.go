package cli

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/agisilaos/todoist-cli/internal/api"
	appassignees "github.com/agisilaos/todoist-cli/internal/app/assignees"
	"github.com/agisilaos/todoist-cli/internal/authorization"
	"github.com/agisilaos/todoist-cli/internal/config"
)

func TestAssigneeResolutionScope(t *testing.T) {
	var taskCalls, meCalls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/tasks/t":
			fmt.Fprintf(w, `{"project_id":"%d"}`, taskCalls.Add(1))
		case "/sync":
			fmt.Fprintf(w, `{"user":{"id":"me%d"}}`, meCalls.Add(1))
		case "/projects/1/collaborators":
			fmt.Fprint(w, `{"results":[{"id":"one","name":"Alex"}]}`)
		case "/projects/2/collaborators":
			fmt.Fprint(w, `{"results":[{"id":"two","name":"Alex"}]}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	ctx := &Context{Token: "token", Client: api.NewClient(server.URL, "token", time.Second, authorization.Resolve(nil, "credentials", true)), Config: config.Config{TimeoutSeconds: 2}}
	for _, tc := range []struct{ ref, project, task, want string }{
		{"Alex", "1", "", "one"}, {"Alex", "2", "", "two"}, {"Alex", "1", "", "one"},
		{"Alex", "", "t", "one"}, {"Alex", "", "t", "two"}, {"me", "1", "", "me1"}, {"me", "1", "", "me2"},
	} {
		got, err := resolveAssigneeID(ctx, tc.ref, tc.project, tc.task)
		if err != nil || got != tc.want {
			t.Fatalf("%+v got %q, %v", tc, got, err)
		}
	}
}

func TestAssigneeRepeatedAllocations(t *testing.T) {
	ctx := &Context{}
	ctx.cache().collaboratorsByProject["42"] = []appassignees.Collaborator{{ID: "a", Name: "Ada Lovelace", Email: "ada@example.com"}}
	allocs := testing.AllocsPerRun(100, func() {
		for _, ref := range []string{"Ada Lovelace", "ada@example.com"} {
			if got, err := resolveAssigneeID(ctx, ref, "42", ""); err != nil || got != "a" {
				t.Fatal(got, err)
			}
		}
	})
	if allocs != 0 {
		t.Fatalf("two repeated lookups allocated %.2f times, want zero", allocs)
	}
}

func TestAssigneeCacheRespectsFuzzyProjectPolicy(t *testing.T) {
	ctx := &Context{Global: GlobalOptions{NoInput: true}}
	ctx.cache().projectsLoaded = true
	ctx.cache().projects = []api.Project{{ID: "42", Name: "Work tasks"}}
	ctx.cache().collaboratorsByProject["Work"] = []appassignees.Collaborator{{ID: "literal", Name: "Alex"}}
	ctx.cache().collaboratorsByProject["42"] = []appassignees.Collaborator{{ID: "fuzzy", Name: "Alex"}}
	for _, tc := range []struct {
		fuzzy bool
		want  string
	}{{false, "literal"}, {true, "fuzzy"}, {false, "literal"}} {
		ctx.Fuzzy = tc.fuzzy
		if got, err := resolveAssigneeID(ctx, "Alex", "Work", ""); err != nil || got != tc.want {
			t.Fatalf("fuzzy %v got %q, %v, want %q", tc.fuzzy, got, err, tc.want)
		}
	}
}

func assigneeFixture(n int) *Context {
	ctx := &Context{}
	people := make([]appassignees.Collaborator, n)
	for i := range people {
		people[i] = appassignees.Collaborator{ID: fmt.Sprint(i), Name: fmt.Sprintf("Alex Lee %03d", i), Email: fmt.Sprintf("alex%03d@example.com", i)}
	}
	ctx.cache().collaboratorsByProject["42"] = people
	return ctx
}

func TestAssigneeCacheBounds(t *testing.T) {
	ctx := assigneeFixture(maxAssigneeRefs + 1)
	people := ctx.cache().collaboratorsByProject["42"]
	people[0].Name = fmt.Sprintf("%0*dX", maxAssigneeRefBytes, 1)
	for _, p := range people {
		if got, err := resolveAssigneeID(ctx, p.Name, "42", ""); err != nil || got != p.ID {
			t.Fatal(got, err)
		}
	}
	if _, ok := ctx.cache().assigneeIDs[assigneeRefKey{project: "42", ref: people[0].Name}]; ok {
		t.Fatal("oversized input retained")
	}
	if got, err := resolveAssigneeID(ctx, people[0].Email, "42", ""); err != nil || got != "0" {
		t.Fatal(got, err)
	}
	if n := len(ctx.cache().assigneeIDs); n != maxAssigneeRefs {
		t.Fatalf("cached %d references, want %d", n, maxAssigneeRefs)
	}
}

func BenchmarkResolveAssigneeID(b *testing.B) {
	for _, n := range []int{10, 50, 200} {
		for _, mode := range []string{"first", "repeat", "rotate8"} {
			b.Run(fmt.Sprintf("%d-%s", n, mode), func(b *testing.B) {
				ctx := assigneeFixture(n)
				people := ctx.cache().collaboratorsByProject["42"]
				i := 0
				b.ReportAllocs()
				for b.Loop() {
					if mode == "first" {
						ctx.cache().assigneeIDs = nil
					}
					p := people[n-1-i]
					if got, err := resolveAssigneeID(ctx, p.Name, "42", ""); err != nil || got != p.ID {
						b.Fatal(got, err)
					}
					if mode == "rotate8" {
						i = (i + 1) % 8
					}
				}
			})
		}
	}
}
