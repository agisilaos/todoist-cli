package refs

import (
	"bytes"
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
)

type Candidate struct {
	ID   string
	Name string
	Rank int
}

type AmbiguousMatchError struct {
	Entity  string
	Input   string
	Matches []string
}

func (e *AmbiguousMatchError) Error() string {
	return fmt.Sprintf("ambiguous %s match for %q; matches: %s", e.Entity, e.Input, strings.Join(e.Matches, ", "))
}

func StripIDPrefix(value string) string {
	id, _ := splitIDPrefix(value)
	return id
}

func splitIDPrefix(value string) (string, bool) {
	value = strings.TrimSpace(value)
	if len(value) < 3 {
		return value, false
	}
	// Preserve Unicode lowercasing and the original byte offset for non-ASCII prefixes.
	prefix := value[:3]
	if value[0] >= 128 {
		prefix = value
	}
	if strings.HasPrefix(strings.ToLower(prefix), "id:") {
		return strings.TrimSpace(value[3:]), true
	}
	return value, false
}

func IsNumeric(value string) bool {
	value = strings.TrimSpace(value)
	if value == "" || (value[0] < '0' || value[0] > '9') && value[0] != '+' && value[0] != '-' {
		return false
	}
	_, err := strconv.Atoi(value)
	return err == nil
}

func NormalizeRef(value string) (normalized string, directID bool) {
	normalized, explicit := splitIDPrefix(value)
	return normalized, explicit || IsNumeric(normalized)
}

const candidateLimit = 8

func FuzzyCandidates[T any](value string, items []T, nameFn func(T) string, idFn func(T) string) []Candidate {
	query := []byte(strings.ToLower(strings.TrimSpace(value)))
	if len(query) == 0 {
		return nil
	}
	// Keep matches in input order for the tie fallback. Replaying the scan
	// would call the supplied functions again and could yield different IDs.
	var matches []Candidate
	var best [candidateLimit]matchKey

	var scratch [64]byte
	tied := false
	for _, item := range items {
		name := strings.TrimSpace(nameFn(item))
		lower := foldName(name, scratch[:])
		rank, ok := candidateRank(query, lower)
		if !ok {
			continue
		}
		if matches == nil {
			matches = make([]Candidate, 0, min(len(items), candidateLimit))
			var storage [candidateLimit][64]byte
			for i := range best {
				best[i].name = storage[i][:0]
			}
		} else if len(matches) == candidateLimit {
			// Avoid reserving space for a large list when only a few names match.
			matches = slices.Grow(matches, min(len(items), 1024)-candidateLimit)
		}
		matches = append(matches, Candidate{ID: idFn(item), Name: name, Rank: rank})
		if tied {
			continue
		}
		// Most matches in a broad search fall outside the top eight.
		if len(matches) > candidateLimit {
			last := &best[candidateLimit-1]
			if rank > last.rank || rank == last.rank && bytes.Compare(lower, last.name) > 0 {
				continue
			}
		}
		tied = insertMatch(best[:min(len(matches), candidateLimit)], len(matches)-1, rank, lower)
	}
	if len(matches) == 0 {
		return nil
	}
	if tied {
		return sortTied(matches)
	}
	out := make([]Candidate, min(len(matches), candidateLimit))
	for i := range out {
		out[i] = matches[best[i].index]
	}
	return out
}

type matchKey struct {
	index int
	rank  int
	name  []byte
}

// Insert from the worst end, recycling the last slot’s name buffer.
// Report equality only when it can affect the returned candidates.
func insertMatch(best []matchKey, index, rank int, name []byte) bool {
	pos := min(index, len(best))
	for pos > 0 {
		prior := best[pos-1]
		if rank > prior.rank {
			break
		}
		if rank == prior.rank {
			c := bytes.Compare(name, prior.name)
			if c > 0 {
				break
			}
			if c == 0 {
				return true
			}
		}
		pos--
	}
	if pos < len(best) {
		buf := best[len(best)-1].name
		copy(best[pos+1:], best[pos:])
		best[pos] = matchKey{index, rank, append(buf[:0], name...)}
	}
	return false
}

// The original unstable sort can reorder equal names, including at the
// eight-result cutoff. Use the same sort and input order for those cases.
func sortTied(matches []Candidate) []Candidate {
	order := make([]int, len(matches))
	names := make([]string, len(matches))
	for i, m := range matches {
		order[i] = i
		names[i] = strings.ToLower(m.Name)
	}
	sort.Slice(order, func(i, j int) bool {
		a, b := order[i], order[j]
		if matches[a].Rank != matches[b].Rank {
			return matches[a].Rank < matches[b].Rank
		}
		return names[a] < names[b]
	})
	out := make([]Candidate, min(len(matches), candidateLimit))
	for i := range out {
		out[i] = matches[order[i]]
	}
	return out
}

// Short ASCII names can be ranked in reusable storage. Preserve the
// standard library's Unicode mapping for other inputs.
func foldName(s string, buf []byte) []byte {
	if len(s) > cap(buf) {
		return []byte(strings.ToLower(s))
	}
	buf = buf[:len(s)]
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 128 {
			return []byte(strings.ToLower(s))
		}
		if c-'A' < 26 {
			c += 'a' - 'A'
		}
		buf[i] = c
	}
	return buf
}

func ResolveFuzzy[T any](value string, items []T, nameFn func(T) string, idFn func(T) string) (string, []Candidate) {
	candidates := FuzzyCandidates(value, items, nameFn, idFn)
	if len(candidates) == 1 {
		return candidates[0].ID, nil
	}
	if len(candidates) > 1 {
		return "", candidates
	}
	return "", nil
}

func candidateRank(query, target []byte) (int, bool) {
	if len(query) == 0 || len(target) == 0 {
		return 0, false
	}
	if bytes.Equal(target, query) {
		return 0, true
	}
	if bytes.HasPrefix(target, query) {
		return 100 + len(target) - len(query), true
	}
	if idx := bytes.Index(target, query); idx >= 0 {
		return 200 + (idx * 8) + (len(target) - len(query)), true
	}
	gap, ok := subsequenceGap(query, target)
	if ok {
		return 400 + gap + (len(target) - len(query)), true
	}
	return 0, false
}

func subsequenceGap(query, target []byte) (int, bool) {
	qi := 0
	prev := -1
	gap := 0
	for ti := 0; ti < len(target) && qi < len(query); ti++ {
		if target[ti] != query[qi] {
			continue
		}
		if prev >= 0 {
			gap += ti - prev - 1
		}
		prev = ti
		qi++
	}
	return gap, qi == len(query)
}
