package cli

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/agisilaos/todoist-cli/internal/api"
)

const detailSentence = "Prepare launch checklist and confirm the rollback owner with the platform team."

func TestDetailParagraphAllocations(t *testing.T) {
	text := strings.TrimSpace(strings.Repeat(detailSentence+" ", 5))
	var got string
	allocs := testing.AllocsPerRun(30, func() {
		var out strings.Builder
		writeDetailText(&out, text, "  ", "  ", 120, true)
		got = out.String()
	})
	if strings.Join(strings.Fields(got), " ") != text || strings.Count(got, "\n") != 4 {
		t.Fatalf("incorrect paragraph wrapping: %q", got)
	}
	if allocs > 2 {
		t.Fatalf("wrapping a paragraph took %.0f allocations, want at most 2", allocs)
	}
}

func BenchmarkDetailRender(b *testing.B) {
	ctx := overviewContext()
	ctx.Config.TableWidth = 120
	ctx.lookupCache.sectionsByProject = map[string][]api.Section{"": {{ID: "section-B", ProjectID: "project-A", Name: "Launch"}}}
	ctx.lookupCache.projects = []api.Project{{ID: "project-A", Name: "Work"}}
	buf := ctx.Stdout.(*bytes.Buffer)
	var task api.Task
	if err := json.Unmarshal([]byte(detailTaskJSON), &task); err != nil {
		b.Fatal(err)
	}
	for _, tc := range []struct{ name, text string }{
		{"fixture", task.Description},
		{"sentence", detailSentence},
		{"paragraph", strings.TrimSpace(strings.Repeat(detailSentence+" ", 5))},
		{"notes", strings.TrimSpace(strings.Repeat(detailSentence+" ", 30))},
		{"unicode", "Review 東京 launch 🚀"},
		{"formatted", strings.Repeat("  確認  café\u0301\n\n    code  with  spaces\n", 10)},
	} {
		task.Description = tc.text
		b.Run("text/"+tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				var out strings.Builder
				writeDetailText(&out, tc.text, "  ", "  ", 120, true, task.ID, task.ProjectID, task.SectionID, task.ParentID)
				if out.Len() == 0 {
					b.Fatal("empty description")
				}
			}
		})
		for _, mode := range []string{"default", "full"} {
			b.Run(mode+"/"+tc.name, func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					buf.Reset()
					if err := writeTaskDetail(ctx, task, mode == "full"); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}

func TestTaskDetailInlineControls(t *testing.T) {
	ctx := overviewContext()
	ctx.Config.TableWidth = 120
	ctx.lookupCache.projects = []api.Project{{ID: "project-A", Name: "Work\nID: fake\x1b[2J"}}
	ctx.lookupCache.sectionsByProject = map[string][]api.Section{"": {{ID: "section-B", ProjectID: "project-A", Name: "Launch"}}}
	task := detailTask(t, detailTaskJSON)
	task.Description = "first\n  second\t\xff\u2028"
	buf := ctx.Stdout.(*bytes.Buffer)
	for _, full := range []bool{false, true} {
		buf.Reset()
		if err := writeTaskDetail(ctx, task, full); err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{"Project: Work\\nID: fake\\x1b[2J\n", "Description:\n  first\n    second\\t�\\u2028\n"} {
			if !strings.Contains(buf.String(), want) {
				t.Fatalf("full=%t missing %q in %q", full, want, buf.String())
			}
		}
	}
}
