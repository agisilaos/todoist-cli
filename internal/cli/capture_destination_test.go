package cli

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/agisilaos/todoist-cli/internal/api"
)

func TestReceiptDestinationPrecedence(t *testing.T) {
	ctx, out := captureTestContext(t, func(w http.ResponseWriter, r *http.Request) { t.Errorf("unexpected lookup %s", r.URL) })
	cache := ctx.cache()
	cache.projectsLoaded = true
	cache.projects = []api.Project{{ID: "p", Name: "Old"}, {ID: "p", Name: "New\nProject"}, {ID: "q", Name: "Other"}}
	cache.sectionsByProject["p"] = []api.Section{{ID: "s", Name: "Scoped"}}
	cache.sectionsByProject[""] = []api.Section{{ID: "s", Name: "Old"}, {ID: "s", Name: "Σπίτι"}, {ID: "t", Name: "Other"}}
	task := api.Task{ID: "task", ProjectID: "p", SectionID: "s"}
	if err := writeCaptureReceipt(ctx, task); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Project: New\\nProject\nSection: Σπίτι\n") {
		t.Fatal(out.String())
	}
	cache.projects[1].Name = ""
	cache.sectionsByProject[""][1].Name = ""
	out.Reset()
	if err := writeCaptureReceipt(ctx, task); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Project: p (name unavailable)\nSection: s (name unavailable)\n") {
		t.Fatal(out.String())
	}
}

func TestReceiptDestinationLookupFailure(t *testing.T) {
	ctx, out := captureTestContext(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/projects":
			http.NotFound(w, r)
		case "/sections":
			fmt.Fprint(w, `{"results":[{"id":"s","name":"Ready"}]}`)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
		}
	})
	if err := writeCaptureReceipt(ctx, api.Task{ID: "task", ProjectID: "p", SectionID: "s"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Project: p (name unavailable)\nSection: Ready\n") {
		t.Fatal(out.String())
	}
}

func receiptDestinationFixture(n int) *Context {
	ctx := &Context{}
	cache := ctx.cache()
	cache.projectsLoaded = true
	cache.projects = make([]api.Project, n)
	sections := make([]api.Section, n)
	for i := range n {
		cache.projects[i] = api.Project{ID: fmt.Sprintf("p%04d", i), Name: "Client"}
		sections[i] = api.Section{ID: fmt.Sprintf("s%04d", i), Name: "Sprint"}
	}
	cache.sectionsByProject[""] = sections
	return ctx
}

func TestReceiptDestinationAllocations(t *testing.T) {
	ctx := receiptDestinationFixture(200)
	allocs := testing.AllocsPerRun(30, func() {
		if receiptProject(ctx, "p0100") != "Client" || receiptSection(ctx, "s0100") != "Sprint" {
			t.Fatal("unexpected destination")
		}
	})
	if allocs != 0 {
		t.Fatalf("cached name lookups allocated %.0f times, want zero", allocs)
	}
}

func BenchmarkReceiptDestination(b *testing.B) {
	ctx := receiptDestinationFixture(500)
	for _, tc := range []struct{ name, project, section string }{
		{"first", "p0000", "s0000"}, {"middle", "p0250", "s0250"}, {"last", "p0499", "s0499"},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if receiptProject(ctx, tc.project) != "Client" || receiptSection(ctx, tc.section) != "Sprint" {
					b.Fatal("unexpected destination")
				}
			}
		})
	}
}
