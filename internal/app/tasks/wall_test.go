package tasks

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/agisilaos/todoist-cli/internal/api"
)

func TestWallResolutionAllocations(t *testing.T) {
	for _, name := range []string{"UTC", "Asia/Tokyo", "Europe/Berlin", "America/New_York"} {
		t.Run(name, func(t *testing.T) {
			zone, err := time.LoadLocation(name)
			if err != nil {
				t.Fatal(err)
			}
			wall := time.Date(2026, 11, 3, 9, 15, 30, 123456789, time.UTC)
			var got time.Time
			allocs := testing.AllocsPerRun(1000, func() { got, err = uniqueWallInstant(wall, zone) })
			if err != nil || got.In(zone).Format("2006-01-02T15:04:05.999999999") != "2026-11-03T09:15:30.123456789" || allocs != 0 {
				t.Fatalf("got %v, %v, %.0f allocations; want the same local clock with zero allocations", got, err, allocs)
			}
		})
	}
}

func BenchmarkWallResolution(b *testing.B) {
	for _, tc := range []struct {
		name, zone, wall string
		invalid          bool
	}{
		{"UTC", "UTC", "2026-11-03T09:15:30", false},
		{"Tokyo", "Asia/Tokyo", "2026-11-03T09:15:30", false},
		{"Berlin", "Europe/Berlin", "2026-11-03T09:15:30", false},
		{"Sydney", "Australia/Sydney", "2027-07-05T09:15:30", false},
		{"nearTransition", "America/New_York", "2026-11-03T09:15:30", false},
		{"gap", "Europe/Berlin", "2026-03-29T02:30:00", true},
		{"fold", "Europe/Berlin", "2026-10-25T02:30:00", true},
	} {
		b.Run(tc.name, func(b *testing.B) {
			zone, err := time.LoadLocation(tc.zone)
			if err != nil {
				b.Fatal(err)
			}
			wall, err := time.Parse("2006-01-02T15:04:05", tc.wall)
			if err != nil {
				b.Fatal(err)
			}
			b.ReportAllocs()
			for b.Loop() {
				_, err = uniqueWallInstant(wall, zone)
			}
			if (err != nil) != tc.invalid {
				b.Fatal(err)
			}
		})
	}
}

func BenchmarkRescheduleDate(b *testing.B) {
	for _, zone := range []string{"UTC", "Europe/Berlin"} {
		b.Run(zone, func(b *testing.B) {
			var task api.Task
			raw := fmt.Sprintf(`{"id":"t","due":{"date":"2026-10-01T07:15:30Z","timezone":%q,"is_recurring":false}}`, zone)
			if err := json.Unmarshal([]byte(raw), &task); err != nil {
				b.Fatal(err)
			}
			b.ReportAllocs()
			var out map[string]any
			var err error
			for b.Loop() {
				out, err = RescheduleDue(task, "2026-11-03", "", "")
			}
			want := "2026-11-03T07:15:30Z"
			if zone == "Europe/Berlin" {
				want = "2026-11-03T08:15:30Z"
			}
			if err != nil || out["date"] != want {
				b.Fatal(out, err)
			}
		})
	}
}

func TestWallTransitionBoundaries(t *testing.T) {
	// Empty UTC results are nonexistent or ambiguous local clocks.
	for _, tc := range []struct{ zone, clock, utc string }{
		{"Europe/Berlin", "2026-03-29T01:59:59.999999999", "2026-03-29T00:59:59.999999999Z"},
		{"Europe/Berlin", "2026-03-29T02:00:00", ""},
		{"Europe/Berlin", "2026-03-29T03:00:00", "2026-03-29T01:00:00Z"},
		{"Europe/Berlin", "2026-10-25T02:00:00", ""},
		{"Europe/Berlin", "2026-10-25T02:59:59.999999999", ""},
		{"Europe/Berlin", "2026-10-25T03:00:00", "2026-10-25T02:00:00Z"},
		{"Australia/Lord_Howe", "2026-04-05T01:45:00", ""},
		{"Australia/Lord_Howe", "2026-10-04T02:30:00", "2026-10-03T15:30:00Z"},
		{"Pacific/Apia", "2011-12-30T12:00:00", ""},
		{"Pacific/Apia", "2011-12-31T00:00:00", "2011-12-30T10:00:00Z"},
		{"UTC", "0001-01-01T00:00:00", "0001-01-01T00:00:00Z"},
	} {
		t.Run(tc.zone+"/"+tc.clock, func(t *testing.T) {
			zone, err := time.LoadLocation(tc.zone)
			if err != nil {
				t.Fatal(err)
			}
			wall, err := time.Parse("2006-01-02T15:04:05", tc.clock)
			if err != nil {
				t.Fatal(err)
			}
			got, err := uniqueWallInstant(wall, zone)
			if tc.utc == "" {
				if !got.IsZero() || err == nil || err.Error() != "target local clock is in a DST gap or fold; use an explicit RFC3339 instant" {
					t.Fatalf("expected gap or fold, got %v, %v", got, err)
				}
			} else if err != nil || got.Format(time.RFC3339Nano) != tc.utc {
				t.Fatalf("got %v, %v, want %s", got, err, tc.utc)
			}
		})
	}
}
