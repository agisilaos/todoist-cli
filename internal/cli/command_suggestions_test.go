package cli

import (
	"reflect"
	"testing"
)

func TestSuggestionAllocations(t *testing.T) {
	for _, tc := range []struct{ parent, input, want string }{
		{"", "todai", "today"},
		{"task", "shwo", "task view"},
		{"task", "complexx", "task complete"},
		{"task", "nonsense", ""},
		{"", "synchronize-everything", ""},
	} {
		var got []string
		allocs := testing.AllocsPerRun(50, func() { got = commandSuggestions(tc.parent, tc.input) })
		var want []string
		if tc.want != "" {
			want = []string{tc.want}
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("%q: got %v, want %v", tc.input, got, want)
		}
		if allocs > float64(len(want)) {
			t.Errorf("%q used %.0f allocations, want at most %d", tc.input, allocs, len(want))
		}
	}
}

var suggestionResult []string

func BenchmarkCommandSuggestions(b *testing.B) {
	for _, tc := range [][2]string{
		{"", "todai"}, {"", "todya"}, {"task", "complte"}, {"task", "complexx"},
		{"task", "veiw"}, {"task", "shwo"}, {"task", "lis"}, {"notification", "rea"},
		{"task", "nonsense"}, {"", "synchronize-everything"}, {"", "todáy"},
	} {
		b.Run(tc[1], func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				suggestionResult = commandSuggestions(tc[0], tc[1])
			}
		})
	}
}

// Reference implementation for checking the bounded matcher.
// Optimal string alignment distance counts an adjacent transposition as one edit.
func commandEditDistance(left, right string) int {
	a, b := []rune(left), []rune(right)
	rows := make([][]int, len(a)+1)
	for i := range rows {
		rows[i] = make([]int, len(b)+1)
		rows[i][0] = i
	}
	for j := range rows[0] {
		rows[0][j] = j
	}
	for i := 1; i <= len(a); i++ {
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			rows[i][j] = min(rows[i-1][j]+1, rows[i][j-1]+1, rows[i-1][j-1]+cost)
			if i > 1 && j > 1 && a[i-1] == b[j-2] && a[i-2] == b[j-1] {
				rows[i][j] = min(rows[i][j], rows[i-2][j-2]+1)
			}
		}
	}
	return rows[len(a)][len(b)]
}

func TestBoundedCommandEdits(t *testing.T) {
	// Exhaust short strings to catch overlapping swaps and repeated letters.
	words := []string{""}
	for i := 0; len(words[i]) < 4; i++ {
		for _, letter := range []string{"a", "b", "c"} {
			words = append(words, words[i]+letter)
		}
	}
	for _, a := range words {
		for _, b := range words {
			d := commandEditDistance(a, b)
			if oneEdit(a, b) != (d <= 1) || withinTwoEdits(a, b) != (d <= 2) {
				t.Fatalf("bounded edits for %q and %q disagree with distance %d", a, b, d)
			}
		}
	}
}

func TestSuggestionUnicodeAndOwnership(t *testing.T) {
	for _, input := range []string{"todáy", "tod\xffy", "tod🚀y"} {
		got := commandSuggestions("", input)
		if !reflect.DeepEqual(got, []string{"today"}) {
			t.Fatalf("%q: %v", input, got)
		}
		got[0] = "changed"
	}
	if got := commandSuggestions("", "todáy"); !reflect.DeepEqual(got, []string{"today"}) {
		t.Fatalf("shared result: %v", got)
	}
}

func TestSuggestionsAcrossBatches(t *testing.T) {
	// Two aliases for the same path straddle the batch boundary.
	words := make([]suggestionCandidate, 63)
	for i := range words {
		words[i] = suggestionCandidate{"add", "add"}
	}
	words = append(words, suggestionCandidate{"cat", "cat"}, suggestionCandidate{"car", "cat"}, suggestionCandidate{"cap", "copy"})
	if got := suggestionsFor(indexSuggestions(words), "cab"); !reflect.DeepEqual(got, []string{"cat", "copy"}) {
		t.Fatal(got)
	}
}
