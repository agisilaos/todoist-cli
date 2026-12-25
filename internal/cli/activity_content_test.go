package cli

import (
	"fmt"
	"strings"
	"testing"

	"github.com/agisilaos/todoist-cli/internal/api"
)

func TestActivityContent(t *testing.T) {
	for _, tc := range []struct {
		name     string
		data     map[string]any
		id, want string
	}{
		{"content first", map[string]any{"content": "\u2003Καλημέρα 🌼\n", "name": "ignored"}, "42", "Καλημέρα 🌼"},
		{"blank content", map[string]any{"content": " \t", "name": " Project ", "last_content": "ignored"}, "42", "Project"},
		{"previous content", map[string]any{"last_content": "a\nb", "last_name": "ignored"}, "", "a\nb"},
		{"previous name", map[string]any{"last_content": "\u00a0", "last_name": " Old "}, "", "Old"},
		{"number", map[string]any{"content": 42.5}, "", "42.5"},
		{"null value", map[string]any{"content": nil, "name": "ignored"}, "", "<nil>"},
		{"list", map[string]any{"name": []any{"a", true}}, "", "[a true]"},
		{"no data", nil, "42", "id:42"},
		{"no usable text", map[string]any{"content": " ", "other": "ignored"}, "42", "id:42"},
		{"empty", nil, "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := activityContent(api.ActivityEvent{ExtraData: tc.data, ObjectID: tc.id}); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestActivityContentStringAllocations(t *testing.T) {
	event := api.ActivityEvent{ExtraData: map[string]any{"content": "  ", "name": " Task name "}}
	allocs := testing.AllocsPerRun(100, func() {
		if got := activityContent(event); got != "Task name" {
			t.Fatal(got)
		}
	})
	if allocs != 0 {
		t.Fatalf("string lookup allocated %.2f times, want zero", allocs)
	}
}

func BenchmarkActivityContent(b *testing.B) {
	for _, size := range []int{32, 512, 4096, 16384} {
		b.Run(fmt.Sprintf("%dB", size), func(b *testing.B) {
			event := api.ActivityEvent{ExtraData: map[string]any{"content": strings.Repeat("x", size)}}
			b.ReportAllocs()
			for b.Loop() {
				if len(activityContent(event)) != size {
					b.Fatal("unexpected content length")
				}
			}
		})
	}
}
