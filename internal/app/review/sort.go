package review

import (
	"bytes"
	"cmp"
	"encoding/json"
	"math"
	"slices"
	"time"
)

type sortKey struct {
	at       int64
	priority int
	id       []byte
	task     Snapshot
}

// Sort orders snapshots by due instant, descending priority and ID, keeping ties stable.
func Sort(tasks []Snapshot) {
	if len(tasks) < 2 {
		return
	}
	var cache dueCache
	keys := make([]sortKey, len(tasks))
	order := make([]int, len(tasks))
	var varyingSeconds uint64
	width := 0
	simple := true
	for i, task := range tasks {
		keys[i] = sortKey{cache.instant(task), priority(task["priority"]), taskID(task), task}
		order[i] = i
		k := &keys[i]
		varyingSeconds |= uint64(k.at ^ keys[0].at)
		width = max(width, len(k.id))
		if uint(k.priority) > 255 || bytes.IndexByte(k.id, 0) >= 0 {
			simple = false
		}
	}
	// Stable radix passes pay off on large batches with short IDs.
	// Zero pads shorter IDs, so embedded NULs need the comparison path.
	if simple && width <= 8 && len(keys) >= 128 {
		order = radixOrder(keys, order, width, varyingSeconds)
	} else {
		slices.SortFunc(order, func(i, j int) int {
			a, b := &keys[i], &keys[j]
			if a.at != b.at {
				return cmp.Compare(a.at, b.at)
			}
			if a.priority != b.priority {
				return cmp.Compare(b.priority, a.priority)
			}
			if c := bytes.Compare(a.id, b.id); c != 0 {
				return c
			}
			return i - j
		})
	}
	for i, j := range order {
		tasks[i] = keys[j].task
	}
}

func priority(raw json.RawMessage) int {
	if len(raw) == 1 && raw[0]-'0' <= 9 {
		return int(raw[0] - '0')
	}
	var n int
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &n)
	}
	return n
}

// Plain ASCII IDs can be compared directly in the immutable snapshot.
// Leave escapes, malformed strings and UTF-8 normalization to encoding/json.
func taskID(task Snapshot) []byte {
	raw := task["id"]
	if len(raw) >= 2 && raw[0] == '"' && raw[len(raw)-1] == '"' {
		id := raw[1 : len(raw)-1]
		for _, c := range id {
			if c < ' ' || c >= 128 || c == '"' || c == '\\' {
				return []byte(Text(task, "id"))
			}
		}
		return id
	}
	return []byte(Text(task, "id"))
}

// Cache repeated due objects only within this sort. Collisions just cause a reparse.
type dueCache [64]struct {
	raw []byte
	at  int64
}

func (cache *dueCache) instant(task Snapshot) int64 {
	raw := task["due"]
	if len(raw) == 0 || string(raw) == "null" {
		return math.MaxInt64
	}
	// Use the day digits of a leading date field as a cheap hash. The
	// full object must match, even when it also carries a datetime.
	slot := &cache[0]
	if len(raw) >= 19 {
		slot = &cache[(raw[17]*10+raw[18])%64]
	}
	if bytes.Equal(slot.raw, raw) {
		return slot.at
	}
	slot.raw = raw
	if len(raw) == 21 && string(raw[:9]) == `{"date":"` && string(raw[19:]) == `"}` {
		if t, err := time.ParseInLocation(time.DateOnly, string(raw[9:19]), time.Local); err == nil {
			slot.at = t.Unix()
			return slot.at
		}
	}
	slot.at = due(task)
	return slot.at
}

// Sort from least to most significant field, preserving the previous
// order within each bucket. Equal keys retain their original positions.
func radixOrder(keys []sortKey, order []int, width int, different uint64) []int {
	scratch := make([]int, len(order))
	digits := make([]byte, len(order))
	for col := width - 1; col >= 0; col-- {
		for i := range keys {
			digits[i] = 0
			if col < len(keys[i].id) {
				digits[i] = keys[i].id[col]
			}
		}
		order, scratch = distribute(order, scratch, digits)
	}
	for i := range keys {
		digits[i] = ^byte(keys[i].priority)
	}
	order, scratch = distribute(order, scratch, digits)
	// Flip the sign bit to put pre-epoch dates first. Skip constant bytes.
	for shift := 0; different != 0; shift, different = shift+8, different>>8 {
		if byte(different) == 0 {
			continue
		}
		for i := range keys {
			digits[i] = byte((uint64(keys[i].at) ^ 1<<63) >> shift)
		}
		order, scratch = distribute(order, scratch, digits)
	}
	return order
}

func distribute(order, scratch []int, digits []byte) ([]int, []int) {
	var counts [257]int
	for _, d := range digits {
		counts[int(d)+1]++
	}
	if counts[int(digits[0])+1] == len(order) {
		return order, scratch
	}
	for i := 1; i < 256; i++ {
		counts[i] += counts[i-1]
	}
	for _, i := range order {
		d := digits[i]
		scratch[counts[d]] = i
		counts[d]++
	}
	return scratch, order
}

func due(task Snapshot) int64 {
	var value map[string]string
	_ = json.Unmarshal(task["due"], &value)
	raw := value["datetime"]
	if raw == "" {
		raw = value["date"]
	}
	// Date-only values cannot match either timestamp layout.
	if len(raw) == len(time.DateOnly) {
		if parsed, err := time.ParseInLocation(time.DateOnly, raw, time.Local); err == nil {
			return parsed.Unix()
		}
		return math.MaxInt64
	}
	if raw == "" {
		return math.MaxInt64
	}
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02T15:04:05"} {
		parsed, err := time.ParseInLocation(layout, raw, time.Local)
		if err == nil {
			return parsed.Unix()
		}
	}
	return math.MaxInt64
}
