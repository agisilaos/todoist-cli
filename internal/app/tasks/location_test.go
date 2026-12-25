package tasks

import (
	"sync"
	"testing"
	"time"
)

func TestNamedLocationAllocations(t *testing.T) {
	var zone *time.Location
	var err error
	allocs := testing.AllocsPerRun(100, func() { zone, err = loadNamedLocation("Europe/Athens") })
	if err != nil || zone == nil || zone.String() != "Europe/Athens" || allocs != 0 {
		t.Fatalf("warm lookup got %v, %v, %.0f allocations, want Athens with zero allocations", zone, err, allocs)
	}
}

func BenchmarkNamedLocation(b *testing.B) {
	for _, tc := range []struct {
		name  string
		zones []string
	}{
		{"single", []string{"Europe/Athens"}},
		{"alternating", []string{"Europe/Athens", "America/New_York"}},
		{"utc", []string{"UTC"}},
		{"unknown", []string{"Not/AZone"}},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				_, err := loadNamedLocation(tc.zones[i%len(tc.zones)])
				if (err != nil) != (tc.name == "unknown") {
					b.Fatal(err)
				}
				i++
			}
		})
	}
}

func TestLocationCacheLifetime(t *testing.T) {
	var c locationCache
	const name = "Europe/Athens"
	if _, err := c.load("Not/AZone"); err == nil || c.next != 0 {
		t.Fatal("invalid lookup must not occupy a slot")
	}
	first, err := c.load(name)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := c.load(name); err != nil || got != first {
		t.Fatal("missed warm entry")
	}
	c.entries[0].loaded = time.Now().Add(-2 * locationLifetime)
	if got, err := c.load(name); err != nil || got == first {
		t.Fatal("expired location was reused")
	}
}

func TestNamedLocationTransitions(t *testing.T) {
	for _, name := range []string{"Europe/Athens", "America/New_York", "Australia/Lord_Howe", "Asia/Kathmandu", "UTC"} {
		want, err := time.LoadLocation(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, timestamp := range []string{"2026-03-29T00:59:59Z", "2026-03-29T01:00:00Z", "2026-10-25T00:59:59Z", "2026-10-25T01:00:00Z"} {
			at, err := time.Parse(time.RFC3339, timestamp)
			if err != nil {
				t.Fatal(err)
			}
			got, err := loadNamedLocation(name)
			if err != nil {
				t.Fatal(err)
			}
			if got.String() != name || at.In(got).String() != at.In(want).String() {
				t.Fatalf("%s at %s: got %v, want %v", name, timestamp, at.In(got), at.In(want))
			}
		}
	}
}

func TestConcurrentLocationEviction(t *testing.T) {
	var c locationCache
	var wg sync.WaitGroup
	for _, name := range []string{"Europe/Athens", "Europe/Berlin", "America/New_York", "Europe/London", "Asia/Tokyo", "Asia/Kathmandu", "Australia/Lord_Howe", "Pacific/Apia", "America/Chicago", "America/Los_Angeles"} {
		wg.Go(func() {
			for range 50 {
				loc, err := c.load(name)
				if err != nil || loc.String() != name {
					t.Errorf("%s: got %v, %v", name, loc, err)
					return
				}
			}
		})
	}
	wg.Wait()
}
