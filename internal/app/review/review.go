// Package review holds frozen task snapshots and review ordering rules.
package review

import (
	"bytes"
	"encoding/json"
)

type Snapshot map[string]json.RawMessage

// SnapshotOf excludes server presentation fields unrelated to the reviewed task.
func SnapshotOf(task Snapshot) Snapshot {
	result := Snapshot{}
	for _, key := range []string{"id", "content", "description", "project_id", "section_id", "parent_id", "labels", "priority", "due", "duration", "deadline", "assignee_id", "responsible_uid", "checked", "is_completed", "updated_at"} {
		if value, ok := task[key]; ok {
			result[key] = value
		}
	}
	return result
}

func Text(task Snapshot, key string) string {
	var result string
	_ = json.Unmarshal(task[key], &result)
	return result
}

func Equal(a, b Snapshot) bool {
	if (a == nil) != (b == nil) || len(a) != len(b) {
		return equalCanonical(a, b)
	}
	for key, x := range a {
		y, ok := b[key]
		// A nil RawMessage encodes as null. An empty non-nil one is invalid.
		if !ok || (x == nil) != (y == nil) {
			return equalCanonical(a, b)
		}
		if !bytes.Equal(x, y) && !matchesCompact(x, y) {
			return equalCanonical(a, b)
		}
	}
	return true
}

// Saved plans indent nested fields that the API commonly returns compact.
// Only accept a proven match here. Other differences (including escapes,
// numbers and reordered keys) still need the full JSON comparison.
func matchesCompact(x, y []byte) bool {
	if len(x) < len(y) {
		x, y = y, x
	}
	if len(x) == len(y) || (x[0] != '[' && x[0] != '{') {
		return false
	}
	var scratch [256]byte
	buf := bytes.NewBuffer(scratch[:0])
	return json.Compact(buf, x) == nil && bytes.Equal(buf.Bytes(), y)
}

func equalCanonical(a, b Snapshot) bool {
	// Decode before encoding to ignore insignificant whitespace and object-key order.
	var x, y any
	aa, _ := json.Marshal(a)
	bb, _ := json.Marshal(b)
	_ = json.Unmarshal(aa, &x)
	_ = json.Unmarshal(bb, &y)
	aa, _ = json.Marshal(x)
	bb, _ = json.Marshal(y)
	return bytes.Equal(aa, bb)
}
