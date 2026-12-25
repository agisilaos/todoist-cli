package cli

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

func TestLeafHelpOutput(t *testing.T) {
	for path, page := range commandHelpCatalog {
		if page.examples == "" {
			continue
		}
		var want, got bytes.Buffer
		renderLeafHelp(&want, path, page)
		if err := helpCommand(&Context{Stdout: &got}, strings.Fields(path)); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		if !bytes.Equal(got.Bytes(), want.Bytes()) {
			t.Errorf("%s: help differs from source", path)
		}
	}
}

func TestLeafHelpAllocations(t *testing.T) {
	page := leafHelpText["task update"]
	var out bytes.Buffer
	out.Grow(len(page))
	if n := testing.AllocsPerRun(100, func() { out.Reset(); printLeafHelp(&out, page) }); n != 0 {
		t.Fatalf("printing a prepared page allocated %.0f times", n)
	}
}

// Direct cases isolate rendering. Dispatch includes path resolution and lookup.
// Buffer cases retain the output and reuse the destination between iterations.
func BenchmarkLeafHelp(b *testing.B) {
	for _, tc := range []struct {
		name, path        string
		capture, dispatch bool
	}{
		{"list", "task list", false, false},
		{"add", "task add", false, false},
		{"update", "task update", false, false},
		{"project", "project list", false, false},
		{"buffer", "task update", true, false},
		{"dispatch", "task update", false, true},
		{"dispatch-buffer", "task update", true, true},
	} {
		b.Run(tc.name, func(b *testing.B) {
			var buf bytes.Buffer
			buf.Grow(16384)
			var out io.Writer = io.Discard
			if tc.capture {
				out = &buf
			}
			ctx := &Context{Stdout: out}
			args := strings.Fields(tc.path)
			page := leafHelpText[tc.path]
			if len(page) == 0 {
				b.Fatal(tc.path)
			}
			b.ReportAllocs()
			for b.Loop() {
				if tc.capture {
					buf.Reset()
				}
				if tc.dispatch {
					if err := helpCommand(ctx, args); err != nil {
						b.Fatal(err)
					}
				} else {
					printLeafHelp(out, page)
				}
			}
		})
	}
}
