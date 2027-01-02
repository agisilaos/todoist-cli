package cli

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestOptionValueRecovery(t *testing.T) {
	config := filepath.Join(t.TempDir(), "config.json")
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"completed", "--completed-by"}, "  --completed-by <completion|due> — History by completion or due date"},
		{[]string{"schema", "--name"}, "  --name <value> — Schema name"},
		{[]string{"task", "ls", "-sort-order"}, "  --sort-order <asc|desc> — Direction for an explicit sort"},
		{[]string{"task", "list", "--sort=private-first", "-sort", "private-second"}, "  --sort <key> — due|deadline|priority|added|updated|completed|content|order|none"},
		{[]string{"task", "add", "--label", "private-first", "--label"}, "  --label <name> — Label (repeatable)"},
		{[]string{"project", "move", "--visibility"}, "  --visibility <restricted|team|public> — Workspace visibility (restricted|team|public)"},
		{[]string{"agent", "schedule", "print", "--confirm"}, "  --confirm <token> — Confirmation token"},
		{[]string{"planner", "--cmd"}, "  --cmd <command> — Planner command to set"},
		{[]string{"task", "list", "--filter", "--limit", "--limit"}, "  --limit <n> — Limit"},
	} {
		code, out, stderr := executeAuthorization(t, config, tc.args...)
		if code != exitUsage || out != "" || !strings.Contains(stderr, "\n"+tc.want+"\nSee: ") || strings.Contains(stderr, "private-") {
			t.Errorf("%v: exit %d, stdout %q, stderr %q", tc.args, code, out, stderr)
		}
	}
}

func TestOptionValueRecoveryBoundaries(t *testing.T) {
	config := filepath.Join(t.TempDir(), "config.json")
	for _, mode := range []string{"--plain", "--ndjson", "--json", "--ids-only", "--quiet-json"} {
		for _, tail := range [][]string{{"--limit"}, {"--limit=1", "--limit=2"}} {
			args := append([]string{"task", "list", mode}, tail...)
			code, out, stderr := executeAuthorization(t, config, args...)
			if code != exitUsage || out != "" || strings.Contains(stderr, "<n>") || strings.Contains(stderr, "See:") || !strings.Contains(stderr, "--limit") {
				t.Errorf("%v: exit %d, stdout %q, stderr %q", args, code, out, stderr)
			}
		}
	}
	for _, args := range [][]string{
		{"task", "list", "--limitt"}, {"task", "list", "--limit=bad"},
		{"task", "list", "--", "--limit"}, {"task", "list", "--profile"},
		{"completion", "install", "--path"}, {"skill", "list", "--path"},
		{"skill", "update", "--scope=a", "--scope=b"},
	} {
		code, out, stderr := executeAuthorization(t, config, args...)
		if code != exitUsage || out != "" || strings.Contains(stderr, " — ") {
			t.Errorf("%v: exit %d, stdout %q, stderr %q", args, code, out, stderr)
		}
	}
}

// Every documented value option must retain its specific syntax even if
// the help renderer changes its spacing or section headings.
func TestOptionValueHintMatchesLeafFlags(t *testing.T) {
	for command, page := range leafHelpPages {
		if strings.HasPrefix(command, "skill ") || strings.HasPrefix(command, "completion ") {
			continue
		}
		for line := range strings.SplitSeq(page.flags, "\n") {
			name, _, _ := strings.Cut(strings.TrimSpace(line), " ")
			name = strings.TrimPrefix(name, "--")
			if !commandFlagTakesValue(name) {
				continue
			}
			option := &optionValueError{command: command, name: name, usage: "fallback"}
			got := optionValueHint(option)
			syntax, detail, ok := strings.Cut(strings.TrimSpace(line), ">")
			if !ok || got != "  "+syntax+"> — "+strings.TrimSpace(detail) {
				t.Errorf("%s --%s: %q does not match %q", command, name, got, line)
			}
		}
	}
}

func TestTaskListSelectorRecovery(t *testing.T) {
	config := filepath.Join(t.TempDir(), "config.json")
	for _, selector := range []string{"--id", "--label", "--preset"} {
		for _, prefix := range [][]string{{"completed"}, {"task", "ls", "--completed"}, {"task", "list", "-completed=true"}} {
			for _, tail := range [][]string{{selector}, {selector + "=first", selector, "second"}} {
				args := append(prefix, tail...)
				code, out, stderr := executeAuthorization(t, config, args...)
				if code != exitUsage || out != "" || strings.Contains(stderr, " — ") || !strings.Contains(stderr, selector) || !strings.Contains(stderr, "See:") {
					t.Errorf("%v: exit %d, stdout %q, stderr %q", args, code, out, stderr)
				}
			}
		}
	}
	for _, tc := range []struct {
		args []string
		hint bool
	}{
		{[]string{"task", "list", "--label=a", "--label=b", "--completed"}, false},
		{[]string{"task", "list", "--label=a", "--label=b", "--", "--completed"}, true},
		{[]string{"task", "list", "--cursor", "--completed", "--label"}, true},
		{[]string{"task", "list", "--cursor", "--", "--completed", "--label"}, false},
		{[]string{"completed", "--completed=false", "--id"}, true},
		{[]string{"completed", "--project"}, true},
		{[]string{"completed", "--filter"}, true},
		{[]string{"task", "list", "--filter", "work", "--project"}, false},
		{[]string{"task", "list", "--preset=today", "--section"}, false},
		{[]string{"task", "list", "--parent=x", "--filter"}, false},
		{[]string{"task", "list", "--id=x", "--preset"}, false},
		{[]string{"task", "list", "--label=a", "--label=b", "--filter", "work"}, false},
		{[]string{"task", "list", "--filter=  ", "--project"}, true},
		{[]string{"completed", "--filter", "work", "--project"}, true},
		{[]string{"task", "list", "--cursor", "--filter", "--project"}, true},
	} {
		code, out, stderr := executeAuthorization(t, config, tc.args...)
		if code != exitUsage || out != "" || strings.Contains(stderr, " — ") != tc.hint {
			t.Errorf("%v: exit %d, stdout %q, stderr %q", tc.args, code, out, stderr)
		}
	}
}
