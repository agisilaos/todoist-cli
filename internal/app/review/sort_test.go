package review

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"slices"
	"sort"
	"testing"
	"time"
)

func reviewBatch(n int, rich bool) []Snapshot {
	tasks := make([]Snapshot, n)
	for j, i := range rand.New(rand.NewSource(42)).Perm(n) {
		date := fmt.Sprintf("2026-12-%02d", 1+i%28)
		due := fmt.Sprintf(`{"date":"%s"}`, date)
		id := fmt.Sprint(i)
		priority := 1 + i%4
		if rich {
			due = fmt.Sprintf(`{"date":"%s","is_recurring":false,"string":"today","timezone":null}`, date)
			id = fmt.Sprintf("task-%08d", i)
			priority = 1 + i/7%4
			if i%5 == 0 {
				due = "null"
			}
		}
		tasks[j] = Snapshot{"id": json.RawMessage(fmt.Sprintf("%q", id)), "due": json.RawMessage(due), "priority": json.RawMessage(fmt.Sprint(priority))}
	}
	return tasks
}

func TestSortAllocationBudget(t *testing.T) {
	input := reviewBatch(1000, false)
	tasks := slices.Clone(input)
	allocs := testing.AllocsPerRun(5, func() { copy(tasks, input); Sort(tasks) })
	if allocs > 10 {
		t.Fatalf("sorting 1000 date-only tasks made %.0f allocations, want at most 10", allocs)
	}
}

func BenchmarkSort(b *testing.B) {
	for _, tc := range []struct {
		name string
		n    int
		rich bool
	}{{"dates", 1000, false}, {"mixed", 1000, true}, {"small", 25, true}} {
		b.Run(tc.name, func(b *testing.B) {
			input := reviewBatch(tc.n, tc.rich)
			tasks := slices.Clone(input)
			b.ReportAllocs()
			for b.Loop() {
				b.StopTimer()
				copy(tasks, input)
				b.StartTimer()
				Sort(tasks)
			}
		})
	}
}

// Compare with the original JSON-based ordering, including the identity of
// snapshots that tie on every sort field.
func TestSortMatchesSnapshotOrder(t *testing.T) {
	for _, tc := range []struct {
		name    string
		n       int
		unusual bool
	}{
		{"empty", 0, false}, {"single", 1, false}, {"small", 25, false}, {"short IDs", 1000, false}, {"unusual fields", 500, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := rand.New(rand.NewSource(27))
			dates := []string{`{"date":"1969-12-31"}`, `{"date":"0000-01-01"}`, `{"date":"2026-12-31"}`, `{"date":"2026-12-31","datetime":"2025-01-01T00:00:00Z"}`, `{"date":"2026-12-31","is_recurring":true}`, `{"date":"9999-12-31"}`, `{"date":"2025-02-29"}`, `{"date":"2025-01-01T01:00:00.8+01:00"}`, `null`, `{`, `{}`}
			ids := []string{`"1"`, `"10"`, `"a"`, `"\u0061"`, `"é"`, `""`, `null`, `"x"`, `"100"`}
			priorities := []string{"1", "2", "4", "0", "255", "null", "bad"}
			if tc.unusual {
				ids = append(ids, `"a\u0000"`, `"abcdefghijk"`, `"\\s"`)
				priorities = append(priorities, "-1", "256", "99999999999999999999999999")
			}
			pick := func(values []string) json.RawMessage { return json.RawMessage(values[r.Intn(len(values))]) }
			tasks := make([]Snapshot, tc.n)
			for i := range tasks {
				tasks[i] = Snapshot{"id": pick(ids), "due": pick(dates), "priority": pick(priorities), "marker": json.RawMessage(fmt.Sprint(i))}
			}
			want := slices.Clone(tasks)
			sort.SliceStable(want, func(i, j int) bool {
				a, b := want[i], want[j]
				if x, y := referenceDue(a), referenceDue(b); x != y {
					return x < y
				}
				var x, y int
				_ = json.Unmarshal(a["priority"], &x)
				_ = json.Unmarshal(b["priority"], &y)
				if x != y {
					return x > y
				}
				return Text(a, "id") < Text(b, "id")
			})
			Sort(tasks)
			for i, task := range tasks {
				if string(task["marker"]) != string(want[i]["marker"]) {
					t.Fatalf("position %d: got snapshot %s, want %s", i, task["marker"], want[i]["marker"])
				}
			}
		})
	}
}

func referenceDue(task Snapshot) int64 {
	var value map[string]string
	_ = json.Unmarshal(task["due"], &value)
	raw := value["datetime"]
	if raw == "" {
		raw = value["date"]
	}
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02T15:04:05", "2006-01-02"} {
		parsed, err := time.ParseInLocation(layout, raw, time.Local)
		if err == nil {
			return parsed.Unix()
		}
	}
	return 1<<63 - 1
}
