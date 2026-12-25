package cli

import (
	"math/bits"
	"unicode/utf8"
)

type suggestionCandidate struct{ word, path string }

// Each bit identifies a name in a batch of up to 64 candidates. Indexing
// by the low five bits may admit extra names, which the edit check rejects.
type suggestionBatch struct {
	words                []suggestionCandidate
	first, last, lengths [32]uint64
}

func commandSuggestions(parent, input string) []string {
	return suggestionsFor(suggestionCandidates(parent), input)
}

func suggestionsFor(groups []suggestionBatch, input string) []string {
	if len(input) < 3 || len(input) > 64*utf8.UTFMax || input[0] == '-' {
		return nil
	}
	// Catalog names and aliases are ASCII. Each non-ASCII rune (including a
	// decoding error) counts as one character that cannot match any name.
	for i := 0; i < len(input); i++ {
		if input[i] >= utf8.RuneSelf {
			var buf [64]byte
			input = string(suggestionASCII(input, &buf))
			break
		}
	}
	if len(input) < 3 || len(input) > 64 {
		return nil
	}
	var matches suggestionMatches
	for i := range groups {
		g := &groups[i]
		// A single edit of three or more characters preserves at least one end.
		possible := g.first[input[0]&31] | g.last[input[len(input)-1]&31]
		possible &= g.lengths[len(input)&31]
		for ; possible != 0; possible &= possible - 1 {
			c := g.words[bits.TrailingZeros64(possible)]
			if input == c.word {
				return []string{c.path}
			}
			if oneEdit(input, c.word) {
				matches.add(c.path)
			}
		}
	}
	if matches.count == 0 && len(input) >= 6 {
		for i := range groups {
			g := &groups[i]
			// Each length mask includes neighbors one character away.
			possible := g.lengths[(len(input)-1)&31] | g.lengths[(len(input)+1)&31]
			for ; possible != 0; possible &= possible - 1 {
				c := g.words[bits.TrailingZeros64(possible)]
				if withinTwoEdits(input, c.word) {
					matches.add(c.path)
				}
			}
		}
	}
	switch matches.count {
	case 1:
		return []string{matches.paths[0]}
	case 2, 3:
		return append([]string(nil), matches.paths[:matches.count]...)
	default:
		return nil
	}
}

func suggestionASCII(input string, buf *[64]byte) []byte {
	n := 0
	for _, r := range input {
		if n == len(buf) {
			return nil
		}
		if r < utf8.RuneSelf {
			buf[n] = byte(r)
		}
		n++
	}
	return buf[:n]
}

// The generated catalog is ordered by path, so aliases cannot create duplicate
// suggestions. Four distinct matches are enough to suppress ambiguous hints.
type suggestionMatches struct {
	paths [3]string
	count int
}

func (m *suggestionMatches) add(path string) {
	if m.count > 3 || m.count > 0 && m.paths[m.count-1] == path {
		return
	}
	if m.count < 3 {
		m.paths[m.count] = path
	}
	m.count++
}

// After ruling out closer matches, try each possible first edit. Consuming
// both swapped bytes keeps transpositions disjoint, as in optimal string alignment.
func withinTwoEdits(a, b string) bool {
	for len(a) > 0 && len(b) > 0 && a[0] == b[0] {
		a, b = a[1:], b[1:]
	}
	if len(a) == 0 || len(b) == 0 {
		return len(a)+len(b) <= 2
	}
	if oneEdit(a[1:], b) || oneEdit(a, b[1:]) || oneEdit(a[1:], b[1:]) {
		return true
	}
	return len(a) >= 2 && len(b) >= 2 && a[0] == b[1] && a[1] == b[0] && oneEdit(a[2:], b[2:])
}

// After the first mismatch the remaining suffix must agree after
// an insertion, substitution or adjacent swap.
func oneEdit(a, b string) bool {
	if len(a) > len(b) {
		a, b = b, a
	}
	if len(b)-len(a) > 1 {
		return false
	}
	i := 0
	for i < len(a) && a[i] == b[i] {
		i++
	}
	if i == len(a) {
		return true
	}
	if len(a) != len(b) {
		return a[i:] == b[i+1:]
	}
	if i+1 < len(a) && a[i+1] != b[i+1] {
		return a[i] == b[i+1] && a[i+1] == b[i] && a[i+2:] == b[i+2:]
	}
	return a[i+1:] == b[i+1:]
}
