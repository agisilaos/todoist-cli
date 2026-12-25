package refs

import (
	"fmt"
	"math/rand"
	"slices"
	"sort"
	"strings"
	"testing"
)

func projectNames(n int) []string {
	names := make([]string, 0, n)
	for _, i := range rand.New(rand.NewSource(42)).Perm(n) {
		names = append(names, fmt.Sprintf("Review Project %04d", i))
	}
	return names
}

func identity(s string) string { return s }

func TestFuzzyCandidatesAllocations(t *testing.T) {
	names := projectNames(1000)
	allocs := testing.AllocsPerRun(10, func() {
		got := FuzzyCandidates("review", names, identity, identity)
		if len(got) != 8 || got[0].Name != "Review Project 0000" || got[7].Name != "Review Project 0007" {
			t.Fatal(got)
		}
	})
	if allocs > 10 {
		t.Fatalf("1000 prefix matches took %.0f allocations, want at most 10", allocs)
	}
}

func BenchmarkFuzzyCandidates(b *testing.B) {
	for _, tc := range []struct {
		name, query string
		n           int
	}{
		{"prefix", "review", 1000}, {"substring", "project", 1000}, {"subsequence", "rvpj", 1000}, {"miss", "absent", 1000}, {"small", "review", 25},
	} {
		b.Run(tc.name, func(b *testing.B) {
			names := projectNames(tc.n)
			b.ReportAllocs()
			for b.Loop() {
				FuzzyCandidates(tc.query, names, identity, identity)
			}
		})
	}
}

func TestFuzzyCandidatesRanksAndCallbacks(t *testing.T) {
	items := []string{"  Skating  ", "\u2003KI ", "skip", "Kind", "no match", "ki" + strings.Repeat("x", 70)}
	var calls []string
	got := FuzzyCandidates(" Ki ", items, func(s string) string { calls = append(calls, "name "+s); return s }, func(s string) string { calls = append(calls, "id "+s); return s })
	want := []Candidate{
		{items[1], "KI", 0},
		{items[3], "Kind", 102},
		{items[5], items[5], 170},
		{items[2], "skip", 210},
		{items[0], "Skating", 407},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
	var expected []string
	for i, s := range items {
		expected = append(expected, "name "+s)
		if i != 4 {
			expected = append(expected, "id "+s)
		}
	}
	if !slices.Equal(calls, expected) {
		t.Fatalf("callbacks %q, want %q", calls, expected)
	}
	if out := FuzzyCandidates("  ", items, nil, nil); out != nil {
		t.Errorf("blank search returned %v", out)
	}
	if out := FuzzyCandidates("zzz", items, identity, nil); out != nil {
		t.Errorf("unmatched search returned %v", out)
	}
}

func TestFuzzyCandidateCutoff(t *testing.T) {
	// Reproduce the original full sort. Equal keys can straddle the cutoff
	// and their IDs are observable even when their names are identical.
	for _, duplicates := range []bool{false, true} {
		var items []dummy
		var want []Candidate
		var calls []string
		for _, i := range rand.New(rand.NewSource(42)).Perm(100) {
			number := i
			if duplicates {
				number = i % 10
			}
			name := fmt.Sprintf("Review %02d", number)
			if i%3 == 0 {
				name = strings.ToUpper(name)
			}
			id := fmt.Sprint(i)
			items = append(items, dummy{name, id})
			want = append(want, Candidate{id, name, 103})
		}
		sort.Slice(want, func(i, j int) bool { return strings.ToLower(want[i].Name) < strings.ToLower(want[j].Name) })
		got := FuzzyCandidates("review", items, func(d dummy) string { return d.Name }, func(d dummy) string { calls = append(calls, d.ID); return d.ID })
		if !slices.Equal(got, want[:8]) {
			t.Errorf("duplicates=%v: got %v, want %v", duplicates, got, want[:8])
		}
		if len(calls) != len(items) {
			t.Fatalf("got %d ID calls", len(calls))
		}
		for i, item := range items {
			if calls[i] != item.ID {
				t.Fatalf("ID callback %d got %q want %q", i, calls[i], item.ID)
			}
		}
	}
}
