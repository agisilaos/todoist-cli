package cli

import (
	"fmt"
	"math/rand"
	"reflect"
	"slices"
	"sort"
	"testing"
	"time"

	"github.com/agisilaos/todoist-cli/internal/api"
)

var upcomingStart = time.Date(2026, 12, 29, 0, 0, 0, 0, time.UTC)

func upcomingBatch(n int, kind string) []api.Task {
	tasks := make([]api.Task, n)
	r := rand.New(rand.NewSource(42))
	for i := range tasks {
		t := upcomingStart.Add(time.Duration(r.Intn(7*48)) * 30 * time.Minute)
		s := t.Format("2006-01-02T15:04:05")
		switch kind {
		case "mixed":
			if i%3 == 0 {
				s = s[:10]
			} else if i%3 == 1 {
				s += "Z"
			}
		case "date":
			s = s[:10]
		case "offset":
			s += "+01:00"
		case "utc":
			s += "Z"
		case "fraction":
			s += fmt.Sprintf(".%09d", r.Intn(1000000000))
		}
		tasks[i] = api.Task{ID: fmt.Sprint(i), Content: "Review notes", Due: &api.Due{Date: s}}
	}
	if kind == "sorted" {
		sortTasks(tasks, "due")
	}
	return tasks
}

func checkUpcomingOrder(t testing.TB, tasks []api.Task) {
	t.Helper()
	want := slices.Clone(tasks)
	sort.SliceStable(want, func(i, j int) bool { return parseDue(want[i].Due).Before(parseDue(want[j].Due)) })
	sortTasks(tasks, "due")
	for i := range tasks {
		if !reflect.DeepEqual(tasks[i], want[i]) {
			t.Fatalf("position %d: got %s (%+v), want %s (%+v)", i, tasks[i].ID, tasks[i].Due, want[i].ID, want[i].Due)
		}
	}
}

func TestUpcomingSort(t *testing.T) {
	for _, kind := range []string{"mixed", "date", "local", "utc", "fraction", "offset", "sorted"} {
		t.Run(kind, func(t *testing.T) {
			for _, n := range []int{0, 1, 2, 20, 200, 257, 1000} {
				checkUpcomingOrder(t, upcomingBatch(n, kind))
			}
		})
	}
}

func TestUpcomingSortEdgeCases(t *testing.T) {
	dates := []*api.Due{
		nil, {}, {Date: "0000-01-01"}, {Date: "9999-12-31"}, {Date: "1970-01-01"},
		{Date: "2024-02-29T23:59:59"}, {Date: "2023-02-29"}, {Date: "2025-01-01T24:00:00"},
		{Date: "2025-01-01T00:00:00Z"}, {Date: "2025-01-01T01:00:00+01:00"},
		{Date: "2025-01-01", Datetime: "bad"}, {Date: "bad", Datetime: "2025-01-01T00:00:00Z"},
		{Date: "2025-01-01T00:00:00.000000002Z"}, {Date: "2025-01-01T00:00:00.000000001Z"},
	}
	var tasks []api.Task
	for i, d := range dates {
		tasks = append(tasks, api.Task{ID: fmt.Sprint(i), Due: d})
	}
	checkUpcomingOrder(t, tasks)
}

func TestUpcomingSortAllocations(t *testing.T) {
	input := upcomingBatch(200, "local")
	tasks := slices.Clone(input)
	if n := testing.AllocsPerRun(10, func() { copy(tasks, input); sortTasks(tasks, "due") }); n != 0 {
		t.Fatalf("200 timed tasks allocated %.0f times, want zero", n)
	}
}

func BenchmarkUpcomingSort(b *testing.B) {
	for _, c := range []struct {
		kind   string
		n      int
		filter bool
	}{
		{"local", 20, false}, {"local", 200, false}, {"local", 1000, false},
		{"mixed", 200, false}, {"mixed", 1000, false}, {"date", 200, false},
		{"utc", 200, false}, {"offset", 200, false}, {"fraction", 200, false}, {"sorted", 200, false},
		{"local", 200, true}, {"mixed", 200, true},
	} {
		name := fmt.Sprintf("%s%d", c.kind, c.n)
		if c.filter {
			name += "-filter"
		}
		b.Run(name, func(b *testing.B) {
			x := upcomingBatch(c.n, c.kind)
			y := make([]api.Task, len(x))
			b.ReportAllocs()
			for b.Loop() {
				if c.filter {
					y = filterUpcomingTasks(x, upcomingStart, 7)
				} else {
					copy(y, x)
				}
				sortTasks(y, "due")
			}
		})
	}
}

func FuzzUpcomingInstant(f *testing.F) {
	for _, s := range []string{"2024-02-29", "2024-02-29T23:59:59", "2026-01-01T12:34:56Z", "2026-12-29T12:00:00.123", "2026-12-29T12:00:00.123+01:00", "2026-12-29T00:00:00-03:30", "2026-12-29T2x:12:34", ""} {
		f.Add(s, "")
	}
	f.Add("2024-01-01", "2024-01-02T03:04:05Z")
	f.Fuzz(func(t *testing.T, date, datetime string) {
		var days upcomingDays
		due := &api.Due{Date: date, Datetime: datetime}
		want := parseDue(due)
		seconds, nanos := days.instant(due)
		if seconds != want.Unix() || nanos != want.Nanosecond() {
			t.Fatalf("%+v: got %d,%d want %v", due, seconds, nanos, want)
		}
	})
}
