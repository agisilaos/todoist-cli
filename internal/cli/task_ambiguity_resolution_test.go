package cli

import (
	"errors"
	"fmt"
	"testing"

	"github.com/agisilaos/todoist-cli/internal/api"
)

func repeatedReviewTasks(n int) []api.Task {
	tasks := make([]api.Task, n)
	for i := range tasks {
		tasks[i] = api.Task{ID: fmt.Sprint(i + 1), Content: fmt.Sprintf("Review%*s", i%10, ""), Due: &api.Due{Date: "2026-12-31"}}
	}
	return tasks
}

func TestTaskAmbiguityChoiceLimit(t *testing.T) {
	tasks := repeatedReviewTasks(10)
	ctx := cachedReferenceContext(tasks)
	for _, ref := range []string{"review", "rev", "rev today"} {
		_, err := resolveTaskRef(ctx, ref)
		var ambiguous *AmbiguousMatchError
		if !errors.As(err, &ambiguous) || len(ambiguous.Matches) != 8 {
			t.Fatalf("%q: expected eight choices, got %v", ref, err)
		}
		for i, name := range ambiguous.Matches {
			if name != tasks[i].Content {
				t.Fatalf("%q choice %d: got %q, want %q", ref, i+1, name, tasks[i].Content)
			}
		}
	}
	tasks[9].Content = "Rev"
	if got, err := resolveTaskRef(ctx, "rev"); err != nil || got.ID != "10" {
		t.Fatalf("late exact match: %q, %v", got.ID, err)
	}
	tasks[9].Content = "Revs"
	ctx.Fuzzy = true
	_, err := resolveTaskRef(ctx, "rev")
	var ambiguous *AmbiguousMatchError
	if !errors.As(err, &ambiguous) || len(ambiguous.Matches) == 0 || ambiguous.Matches[0] != "Revs" {
		t.Fatalf("late fuzzy match: %v", err)
	}
}

func TestTaskAmbiguityBoundedAllocations(t *testing.T) {
	allocations := func(n int) float64 {
		ctx := cachedReferenceContext(repeatedReviewTasks(n))
		return testing.AllocsPerRun(20, func() { _, _ = resolveTaskRef(ctx, "rev today") })
	}
	small, large := allocations(8), allocations(1000)
	if large > small+1 {
		t.Fatalf("allocations grew past eight choices: %.0f to %.0f", small, large)
	}
}

func BenchmarkTaskAmbiguity(b *testing.B) {
	for _, n := range []int{1000, 5000} {
		ctx := cachedReferenceContext(repeatedReviewTasks(n))
		for _, ref := range []string{"review", "rev", "rev today", "missing"} {
			b.Run(fmt.Sprintf("%d/%s", n, ref), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					_, _ = resolveTaskRef(ctx, ref)
				}
			})
		}
	}
}
