package cli

import (
	"strings"
	"testing"
	"time"

	"github.com/agisilaos/todoist-cli/internal/api"
)

func cachedReferenceContext(tasks []api.Task) *Context {
	now := time.Date(2027, 1, 1, 1, 0, 0, 0, time.FixedZone("UTC+2", 2*60*60))
	ctx := &Context{Now: func() time.Time { return now }}
	ctx.Global.NoInput = true
	ctx.cache().activeTasks = tasks
	ctx.cache().activeTasksLoaded = true
	return ctx
}

func TestNaturalTaskReferencePrecedence(t *testing.T) {
	ctx := cachedReferenceContext([]api.Task{
		{ID: "literal", Content: "milk today"},
		{ID: "current", Content: "Buy MİLK", Due: &api.Due{Date: "2026-12-31T12:00:00", Datetime: "2027-01-01T10:00:00Z"}},
		{ID: "next", Content: "Order milk", Due: &api.Due{Datetime: "2026-12-31T23:30:00-03:00"}},
		{ID: "late", Content: "Collect milk", Due: &api.Due{Date: "2026-12-30"}},
		{ID: "fallback", Content: "bread today", Due: &api.Due{Datetime: "invalid"}},
	})
	copyOfTasks, err := listAllActiveTasks(ctx)
	if err != nil {
		t.Fatal(err)
	}
	copyOfTasks[1].Content = "Changed"
	for _, tc := range []struct{ ref, want string }{
		{"milk today", "current"}, {"milk ToMoRrOw", "next"}, {"milk overdue", "late"}, {"bread today", "fallback"},
	} {
		got, err := resolveTaskRef(ctx, tc.ref)
		if err != nil || got.ID != tc.want {
			t.Errorf("%q got %q, %v, want %q", tc.ref, got.ID, err, tc.want)
		}
	}
}

func invoiceReferenceContext(title string, stride int) *Context {
	tasks := make([]api.Task, 1000)
	due := &api.Due{Date: "2026-12-31"}
	for i := range tasks {
		tasks[i].Content = title
		if stride > 0 && i%stride == 0 {
			tasks[i].Due = due
		}
	}
	tasks[len(tasks)-1] = api.Task{ID: "last", Content: "Send Invoice to client", Due: due}
	return cachedReferenceContext(tasks)
}

func TestNaturalTaskReferenceSparseAllocations(t *testing.T) {
	ctx := invoiceReferenceContext("Review project notes", 0)
	allocs := testing.AllocsPerRun(20, func() {
		task, err := resolveTaskRef(ctx, "invoice today")
		if err != nil || task.ID != "last" {
			t.Fatal(task, err)
		}
	})
	// Undated titles should not each require a lowercase copy.
	if allocs > 20 {
		t.Fatalf("got %.0f allocations per lookup, want <=20", allocs)
	}
}

func BenchmarkNaturalTaskReference(b *testing.B) {
	for _, tc := range []struct {
		name, title string
		stride      int
	}{
		{"short5pct", "Review project notes", 20},
		{"shortAll", "Review project notes", 1},
		{"longSparse", strings.Repeat("Επανέλεγχος τιμολογίου ", 4), 0},
	} {
		b.Run(tc.name, func(b *testing.B) {
			ctx := invoiceReferenceContext(tc.title, tc.stride)
			b.ReportAllocs()
			for b.Loop() {
				task, err := resolveTaskRef(ctx, "invoice today")
				if err != nil || task.ID != "last" {
					b.Fatal(task, err)
				}
			}
		})
	}
}
