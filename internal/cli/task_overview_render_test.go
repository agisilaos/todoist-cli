package cli

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/agisilaos/todoist-cli/internal/api"
)

func overviewLink(n int) string {
	return "https://example.com/documents/" + strings.Repeat("release-notes/", n) + "meeting-agenda"
}

func TestOverviewLongTitleAllocations(t *testing.T) {
	ctx := overviewContext()
	ctx.Config.TableWidth = 120
	buf := ctx.Stdout.(*bytes.Buffer)
	view := taskOverview{Scope: "Active tasks", ReferenceDate: "2026-09-29"}
	tasks := overviewFixture()[:1]
	measure := func(content string) float64 {
		tasks[0].Content = content
		return testing.AllocsPerRun(30, func() {
			buf.Reset()
			if err := writeTaskOverview(ctx, tasks, "", false, view); err != nil {
				t.Fatal(err)
			}
		})
	}
	short := measure("Send revised estimate")
	long := measure(overviewLink(30))
	if !strings.Contains(buf.String(), "…\n") {
		t.Fatal("missing truncation marker")
	}
	if long > short+5 {
		t.Fatalf("long title added %.0f allocations (short %.0f, long %.0f), want at most 5", long-short, short, long)
	}
}

func BenchmarkOverviewRender(b *testing.B) {
	for _, name := range []string{"normal", "mixed", "links", "unicode"} {
		b.Run(name, func(b *testing.B) {
			var tasks []api.Task
			for i := 0; i < 50; i++ {
				tasks = append(tasks, overviewFixture()...)
			}
			for i := range tasks {
				switch name {
				case "mixed":
					if i%10 == 0 {
						tasks[i].Content = overviewLink(12)
					}
				case "links":
					tasks[i].Content = overviewLink(12)
				case "unicode":
					tasks[i].Content = "Review 東京 launch 🚀"
				}
			}
			ctx := overviewContext()
			ctx.Config.TableWidth = 120
			buf := ctx.Stdout.(*bytes.Buffer)
			view := taskOverview{Scope: "Active tasks", ReferenceDate: "2026-09-29"}
			b.ReportAllocs()
			for b.Loop() {
				buf.Reset()
				if err := writeTaskOverview(ctx, tasks, "", false, view); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkOverviewTitle(b *testing.B) {
	for _, tc := range []struct{ name, text string }{
		{"short", "Send revised estimate"},
		{"sentence", "Prepare launch checklist and confirm the rollback owner with the platform team"},
		{"link", overviewLink(12)},
		{"longLink", overviewLink(30)},
		{"unicode", "Review 東京 launch 🚀"},
		{"wide", strings.Repeat("長い題名", 80)},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				overviewTitle(tc.text, 116)
			}
		})
	}
}

func TestOverviewTitleBoundaries(t *testing.T) {
	for _, tc := range []struct {
		text  string
		width int
		want  []string
	}{
		{"", 5, []string{""}},
		{"  one  two\u00a0three  ", 8, []string{"one two", "three"}},
		{"ab cd ef", 2, []string{"ab", "cd", "ef"}},
		{"ab cd ef g", 2, []string{"ab", "cd", "e…"}},
		{"abcdefg", 2, []string{"ab", "cd", "e…"}},
		{"abcd", 0, []string{"a", "b", "…"}},
		{"東京AB", 1, []string{"東", "京", "…"}},
		{"a\u0301b\u0301c\u0301d", 1, []string{"a\u0301", "b\u0301", "…"}},
		{"a\u0301b\u0301c\u0301d\u0301e\u0301f\u0301g", 2, []string{"a\u0301b\u0301", "c\u0301d\u0301", "e\u0301…"}},
		{"\x1b[2J\n\u202e\xff", 80, []string{`\x1b[2J\n\u202e�`}},
	} {
		if got := overviewTitle(tc.text, tc.width); !slices.Equal(got, tc.want) {
			t.Errorf("text %q at width %d: got %q, want %q", tc.text, tc.width, got, tc.want)
		}
	}
}

func TestOverviewMetadataWrapping(t *testing.T) {
	parts := []string{"Today", "ID 1234567890", "Work\tgroup"}
	want := []string{"Today", "ID", "1234567890", `Work\tgroup`}
	if got := wrapOverviewParts(parts, 6); !slices.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestOverviewEscapesInlineMetadata(t *testing.T) {
	ctx := overviewContext()
	ctx.Config.TableWidth = 120
	ctx.lookupCache.projects[0].Name = "Work\x1b[2J  notes"
	tasks := overviewFixture()[1:2]
	tasks[0].ID = "id\n123"
	view := taskOverview{Scope: "Active tasks", ReferenceDate: "2026-09-29"}
	if err := writeTaskOverview(ctx, tasks, "", false, view); err != nil {
		t.Fatal(err)
	}
	got := ctx.Stdout.(*bytes.Buffer).String()
	if !strings.Contains(got, `    Today · 2026-09-29 · Repeats · Work\x1b[2J notes · ID id\n123`) {
		t.Fatalf("unexpected inline metadata: %q", got)
	}
}
