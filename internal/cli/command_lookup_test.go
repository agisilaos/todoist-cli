package cli

import (
	"strings"
	"testing"
)

func TestCommandLookupAllocations(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"task ls", "task list"},
		{"task list", "task list"},
		{"project create", "project add"},
		{"agent schedule print", "agent schedule print"},
	} {
		args := strings.Fields(tc.input)
		allocs := testing.AllocsPerRun(100, func() {
			path, err := resolveHelpPath(args)
			if err != nil || path != tc.want {
				t.Fatalf("%q resolved to %q, %v", tc.input, path, err)
			}
		})
		if allocs != 0 {
			t.Errorf("%q used %.0f allocations, want zero", tc.input, allocs)
		}
	}
}

var lookupResult string
var lookupError error

func BenchmarkCommandLookup(b *testing.B) {
	for _, input := range []string{"task ls", "project create", "task list", "task rm", "notification ls", "agent schedule print",
		"today", "completion PWSH", "task complet", "todai"} {
		args := strings.Fields(input)
		b.Run(input, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				lookupResult, lookupError = resolveHelpPath(args)
			}
		})
	}
}

func TestCommandLookupCatalog(t *testing.T) {
	for _, cmd := range commandCatalog {
		parent, name := commandParentAndName(cmd.path)
		for _, token := range append(strings.Fields(cmd.aliases), name) {
			args := append(strings.Fields(parent), token)
			// Options stop group lookup. Operands after a leaf are not commands.
			if cmd.group {
				args = append(args, "--help")
			} else {
				args = append(args, "operand")
			}
			if got, err := resolveHelpPath(args); err != nil || got != cmd.path {
				t.Errorf("%q resolved to %q, %v; want %q", args, got, err, cmd.path)
			}
		}
	}
}

func TestCommandLookupBoundaries(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want string
	}{
		{nil, ""},
		{[]string{"-h", "task"}, ""},
		{[]string{"agent", "schedule", "--", "print"}, "agent schedule"},
		{[]string{"completion", " PWSH "}, "completion powershell"},
		{[]string{"completion", " Bash "}, "completion bash"},
		{[]string{"task", "show", "ls"}, "task view"},
	} {
		if got, err := resolveHelpPath(tc.args); err != nil || got != tc.want {
			t.Errorf("%q resolved to %q, %v; want %q", tc.args, got, err, tc.want)
		}
	}
	for _, args := range [][]string{{"task ls"}, {"task", "LS"}, {"agent", "schedule print"}, {"completion", " Install "}, {"project", ""}, {"label", "show"}} {
		if got, err := resolveHelpPath(args); err == nil || got != "" {
			t.Errorf("unexpected match for %q: %q, %v", args, got, err)
		}
	}
}
