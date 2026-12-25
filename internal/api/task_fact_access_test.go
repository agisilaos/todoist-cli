package api

import (
	"encoding/json"
	"strings"
	"testing"
)

var factAccessData = []byte(`{"id":"6Xk2ab4CdZ","checked":false,"is_deleted":false,"is_collapsed":true,"parent_id":"6Xk2ab4CdY","section_id":null,"priority":3,"content":"Prepare launch checklist","description":"Line one\nLine two","added_at":"2026-09-20T09:15:00Z","due":{"date":"2026-09-29","is_recurring":false}}`)
var factText string
var factBool, factOK bool
var decodedTask Task

func BenchmarkResponseFactAccess(b *testing.B) {
	var t Task
	if err := json.Unmarshal(factAccessData, &t); err != nil {
		b.Fatal(err)
	}
	for _, name := range []string{"checked", "is_collapsed", "missing", "section_id", "content", "description", "priority"} {
		f := t.ResponseFact(name)
		b.Run("text-"+name, func(b *testing.B) {
			for b.Loop() {
				factText, factOK = f.Text()
			}
		})
		if name == "checked" || name == "is_collapsed" || name == "missing" {
			b.Run("bool-"+name, func(b *testing.B) {
				for b.Loop() {
					factBool, factOK = f.Bool()
				}
			})
		}
	}
	for _, item := range []struct {
		name string
		n    int
	}{{"paragraph", 16}, {"long-text", 80}} {
		input := strings.Repeat("Prepare launch checklist ", item.n)
		data, _ := json.Marshal(map[string]string{"description": input})
		var task Task
		if err := json.Unmarshal(data, &task); err != nil {
			b.Fatal(err)
		}
		f := task.ResponseFact("description")
		if got, ok := f.Text(); !ok || got != input {
			b.Fatal(got)
		}
		b.Run(item.name, func(b *testing.B) {
			for b.Loop() {
				factText, factOK = f.Text()
			}
		})
		b.Run(item.name+"-lookup", func(b *testing.B) {
			for b.Loop() {
				factText, factOK = task.ResponseFact("description").Text()
			}
		})
		b.Run(item.name+"-decode", func(b *testing.B) {
			for b.Loop() {
				var v Task
				if err := json.Unmarshal(data, &v); err != nil {
					b.Fatal(err)
				}
				decodedTask = v
			}
		})
	}
	b.Run("child-fields", func(b *testing.B) {
		for b.Loop() {
			for _, key := range []string{"checked", "is_deleted"} {
				if v, ok := t.ResponseFact(key).Bool(); ok && v {
					b.Fatal("unexpected flag")
				}
			}
			factText, factOK = t.ResponseFact("parent_id").Text()
		}
	})
	b.Run("decode-and-read", func(b *testing.B) {
		for b.Loop() {
			var task Task
			if err := json.Unmarshal(factAccessData, &task); err != nil {
				b.Fatal(err)
			}
			factBool, factOK = task.ResponseFact("checked").Bool()
			factText, factOK = task.ResponseFact("content").Text()
			decodedTask = task
		}
	})
}
func TestResponseFactReadAllocations(t *testing.T) {
	var task Task
	if err := json.Unmarshal(factAccessData, &task); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"content", "checked", "is_collapsed", "missing", "section_id", "priority", "due.is_recurring"} {
		f := task.ResponseFact(key)
		var text string
		var value, textOK, boolOK bool
		allocs := testing.AllocsPerRun(100, func() {
			text, textOK = f.Text()
			value, boolOK = f.Bool()
		})
		if allocs != 0 {
			t.Errorf("%s: %.0f allocations reading Text (%q,%v) and Bool (%t,%v), want zero", key, allocs, text, textOK, value, boolOK)
		}
	}
}

// Compare both values and presence bits against the original JSON decoder.
// State is exported, so a caller can also change it on a copy of the fact.
func TestResponseFactScalarCompatibility(t *testing.T) {
	for _, raw := range []string{`""`, `"plain"`, `"true"`, `"東京🚀"`, `"line\n\t\"\\end"`, `"\u003c"`, `"\uD800"`, `"\ud83d\ude80"`, "\"\xff\""} {
		var task Task
		if err := json.Unmarshal([]byte(`{"content": `+raw+`, "due":{"string":`+raw+`}}`), &task); err != nil {
			t.Fatal(err)
		}
		for _, f := range []ResponseFact{task.ResponseFact("content"), task.ResponseFact("due.string"), task.Due.ResponseFact("string")} {
			if f.State != ResponseValue || string(f.JSON()) != raw {
				t.Fatalf("lost original text %q: %q, state %d", raw, f.JSON(), f.State)
			}
			checkFactScalars(t, f)
		}
	}
	for _, fixture := range []string{"populated", "absent", "null", "false-zero-empty", "malformed", "integral-numbers"} {
		var task Task
		if err := json.Unmarshal(responseFixture(t, fixture), &task); err != nil {
			t.Fatal(err)
		}
		checkFactScalars(t, task.ResponseFact("absent"))
		for _, f := range task.response.facts {
			checkFactScalars(t, f)
		}
	}
}

func checkFactScalars(t *testing.T, f ResponseFact) {
	t.Helper()
	raw := f.JSON()
	var text string
	var boolean bool
	textErr := json.Unmarshal(raw, &text)
	boolErr := json.Unmarshal(raw, &boolean)
	for state := ResponseAbsent; state <= ResponseInvalid; state++ {
		f.State = state
		if got, ok := f.Text(); got != text || ok != (state == ResponseValue && textErr == nil) {
			t.Fatalf("Text(%q, state %d) = %q, %t; decoder returned %q, %v", raw, state, got, ok, text, textErr)
		}
		if got, ok := f.Bool(); got != boolean || ok != (state == ResponseValue && boolErr == nil) {
			t.Fatalf("Bool(%q, state %d) = %t, %t; decoder returned %t, %v", raw, state, got, ok, boolean, boolErr)
		}
	}
}
