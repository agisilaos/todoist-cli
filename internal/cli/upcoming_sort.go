package cli

import (
	"cmp"
	"slices"
	"time"

	"github.com/agisilaos/todoist-cli/internal/api"
)

type upcomingKey struct {
	seconds int64
	nanos   int
	from    int
}

// Default upcoming order retains input order for equal instants. Sort small
// keys first, then move each task at most once into its final position.
func sortUpcoming(tasks []api.Task) {
	n := len(tasks)
	if n < 2 {
		return
	}
	// Keep a typical API page on the stack.
	var local [2 * 200]upcomingKey
	scratch := local[:]
	if n > len(local)/2 {
		scratch = make([]upcomingKey, 2*n)
	}
	keys := scratch[:n]
	var days upcomingDays
	var low, high int64
	ordered, whole := true, true
	for i := range tasks {
		seconds, nanos := days.instant(tasks[i].Due)
		keys[i] = upcomingKey{seconds, nanos, i}
		if i == 0 {
			low, high = seconds, seconds
		} else {
			low = min(low, seconds)
			high = max(high, seconds)
			prev := keys[i-1]
			if seconds < prev.seconds || seconds == prev.seconds && nanos < prev.nanos {
				ordered = false
			}
		}
		whole = whole && nanos == 0
	}
	if ordered {
		return
	}
	// Three bytes cover a window of about 194 days, including year boundaries.
	if whole && high-low < 1<<24 {
		keys = orderUpcomingSeconds(keys, scratch[n:2*n], low)
	} else {
		slices.SortFunc(keys, func(a, b upcomingKey) int {
			return cmp.Or(cmp.Compare(a.seconds, b.seconds), cmp.Compare(a.nanos, b.nanos), a.from-b.from)
		})
	}
	// Follow each destination-to-source cycle, marking completed slots as fixed.
	for i := range tasks {
		if keys[i].from == i {
			continue
		}
		saved := tasks[i]
		j := i
		for keys[j].from != i {
			next := keys[j].from
			tasks[j] = tasks[next]
			keys[j].from = j
			j = next
		}
		tasks[j] = saved
		keys[j].from = j
	}
}

// Stable least-significant-byte passes preserve the order of ties.
func orderUpcomingSeconds(keys, tmp []upcomingKey, base int64) []upcomingKey {
	var counts [3][256]int
	for _, key := range keys {
		offset := key.seconds - base
		counts[0][byte(offset)]++
		counts[1][byte(offset>>8)]++
		counts[2][byte(offset>>16)]++
	}
	for pass := range counts {
		starts := &counts[pass]
		sum := 0
		for i, count := range starts {
			starts[i] = sum
			sum += count
		}
		for _, key := range keys {
			digit := byte((key.seconds - base) >> (8 * pass))
			tmp[starts[digit]] = key
			starts[digit]++
		}
		keys, tmp = tmp, keys
	}
	return keys
}

// Cache UTC midnight per calendar day for this sort only. A collision
// replaces the entry after validating the full date with time.Parse.
type upcomingDays [32]struct {
	date     string
	midnight int64
}

func (days *upcomingDays) instant(due *api.Due) (int64, int) {
	if due != nil && due.Datetime == "" {
		s := due.Date
		if seconds, ok := days.wholeSeconds(s); ok {
			return seconds, 0
		}
		// Avoid failed layout attempts for fractional and offset timestamps.
		// Keep parseDue as the authority for anything this guess cannot parse.
		if len(s) > 19 {
			layout := time.RFC3339Nano
			if (s[19] == '.' || s[19] == ',') && s[len(s)-1] != 'Z' {
				layout = "2006-01-02T15:04:05"
			}
			if t, err := time.Parse(layout, s); err == nil {
				return t.Unix(), t.Nanosecond()
			}
		}
	}
	// Preserve datetime precedence and invalid-date handling.
	t := parseDue(due)
	return t.Unix(), t.Nanosecond()
}

func (days *upcomingDays) wholeSeconds(s string) (int64, bool) {
	if len(s) != 10 && len(s) != 19 && !(len(s) == 20 && s[19] == 'Z') {
		return 0, false
	}
	day := &days[dueDigits(s[8:])%len(days)]
	if day.date != s[:10] {
		t, err := time.Parse(time.DateOnly, s[:10])
		if err != nil {
			return 0, false
		}
		day.date, day.midnight = s[:10], t.Unix()
	}
	if len(s) == 10 {
		return day.midnight, true
	}
	if s[10] != 'T' || s[13] != ':' || s[16] != ':' {
		return 0, false
	}
	hour, minute, second := dueDigits(s[11:]), dueDigits(s[14:]), dueDigits(s[17:])
	if hour > 23 || minute > 59 || second > 59 {
		return 0, false
	}
	return day.midnight + int64(hour*3600+minute*60+second), true
}

// dueDigits returns 100 for non-digits, outside every valid two-digit range.
func dueDigits(s string) int {
	a, b := s[0]-'0', s[1]-'0'
	if a > 9 || b > 9 {
		return 100
	}
	return int(a)*10 + int(b)
}
