package cli

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	appsettings "github.com/agisilaos/todoist-cli/internal/app/settings"
)

// Run the actual script once per batch. Pass tokens as arguments so the shell
// never parses an operand or a completion prefix as source.
func bashReplies(t *testing.T, queries [][]string) [][]string {
	t.Helper()
	// Exercise the system Bash 3.2 on macOS even with Homebrew first on PATH.
	shell := "bash"
	if runtime.GOOS == "darwin" {
		shell = "/bin/bash"
	}
	bash, err := exec.LookPath(shell)
	if err != nil {
		t.Skip("bash unavailable")
	}
	script := filepath.Join(t.TempDir(), "todoist.bash")
	if err := os.WriteFile(script, []byte(bashCompletion), 0600); err != nil {
		t.Fatal(err)
	}
	args := []string{"--noprofile", "--norc", "-c", `
source "$1" || exit 1
shift
while (( $# )); do
  n=$1
  shift
  COMP_WORDS=(todoist "${@:1:n}")
  COMP_CWORD=$n
  _todoist || exit 1
  printf '%s\n' "${COMPREPLY[*]}"
  shift "$n"
done`, "test", script}
	for _, q := range queries {
		args = append(args, strconv.Itoa(len(q)))
		args = append(args, q...)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bash, args...)
	var diagnostics strings.Builder
	cmd.Stderr = &diagnostics
	output, err := cmd.Output()
	if err != nil {
		t.Fatalf("bash: %v: %s%s", err, output, diagnostics.String())
	}
	lines := strings.Split(strings.TrimSuffix(string(output), "\n"), "\n")
	if len(lines) != len(queries) {
		t.Fatalf("got %d replies for %d queries: %s", len(lines), len(queries), output)
	}
	replies := make([][]string, len(lines))
	for i, line := range lines {
		replies[i] = strings.Fields(line)
	}
	return replies
}

func TestBashOperandFlagsMatchParsers(t *testing.T) {
	registered, _ := documentedCommandFlags(t)
	// The shortcut uses task list's parser but only forwards these selectors.
	registered["completed"] = map[string]bool{}
	for _, name := range strings.Fields("all wide completed-by since until project section parent filter cursor limit sort sort-order truncate-width") {
		registered["completed"][name] = true
	}
	queries := [][]string{{"--"}}
	paths := []string{""}
	for _, cmd := range commandCatalog {
		if cmd.group && cmd.path != "inbox" {
			continue
		}
		parent, name := commandParentAndName(cmd.path)
		for _, spelling := range append([]string{name}, strings.Fields(cmd.aliases)...) {
			words := append(strings.Fields(parent), spelling, "--")
			queries = append(queries, words)
			paths = append(paths, cmd.path)
		}
	}
	got := bashReplies(t, queries)
	if !slices.Contains(got[0], "--profile") {
		t.Fatal("missing global flags")
	}
	for i := 1; i < len(got); i++ {
		want := slices.Clone(got[0])
		for name := range registered[paths[i]] {
			if name != "h" && !slices.Contains(want, "--"+name) {
				want = append(want, "--"+name)
			}
		}
		slices.Sort(want)
		slices.Sort(got[i])
		if !slices.Equal(want, got[i]) {
			t.Errorf("%v got %v, want %v", queries[i], got[i], want)
		}
	}
}

func TestBashValueDomains(t *testing.T) {
	var queries, wants [][]string
	check := func(paths, option, values string) {
		for _, path := range strings.Split(paths, ",") {
			for _, suffix := range [][]string{{option, "=", ""}, {option + "="}, {option, ""}} {
				if option == "--reference" && len(suffix) == 2 {
					continue
				}
				queries = append(queries, append(strings.Fields(path), suffix...))
				wants = append(wants, strings.Fields(values))
			}
		}
	}
	const sorted = "completed,upcoming,task list,today,inbox,filter show,task view"
	check(sorted, "--sort", "due deadline priority added updated completed content order none")
	check(sorted, "--sort-order", "asc desc")
	check("completed,task list", "--completed-by", "completion due")
	check("task list", "--preset", "today overdue next7")
	check("task add,task update", "--reference", "true false")
	check("task add,task update,add", "--priority", "1 2 3 4 p1 p2 p3 p4")
	check("inbox add", "--priority", "1 2 3 4")
	check("inbox add,task add,task update", "--duration-unit", "minute day")
	check("project move", "--visibility", "restricted team public")
	check("activity", "--type", "task comment project")
	check("settings update", "--time-format", "12 12h 24 24h")
	check("settings update", "--date-format", "us mm-dd-yyyy mdy intl dd-mm-yyyy dmy")
	for _, option := range []string{"--start-day", "--next-week"} {
		check("settings update", option, "monday tuesday wednesday thursday friday saturday sunday mon tue wed thu fri sat sun")
	}
	for _, option := range []string{"--reminder-push", "--reminder-desktop", "--reminder-email", "--completed-sound-desktop", "--completed-sound-mobile"} {
		check("settings update", option, "true on yes 1 false off no 0")
	}
	var themes, schemas []string
	for _, theme := range appsettings.Themes() {
		themes = append(themes, theme.Name)
	}
	for _, schema := range schemaDefinitions() {
		schemas = append(schemas, schema.Name)
	}
	check("settings update", "--theme", strings.Join(themes, " "))
	check("schema", "--name", strings.Join(schemas, " "))
	check("agent apply,agent run,agent schedule print", "--on-error", "fail continue")
	for i, got := range bashReplies(t, queries) {
		if !slices.Equal(got, wants[i]) {
			t.Errorf("%v got %v, want %v", queries[i], got, wants[i])
		}
	}
}

func TestBashCommandTraversal(t *testing.T) {
	cases := []struct {
		words []string
		want  string
	}{
		{[]string{"--", "task", "list", "--all-p"}, "--all-projects"},
		{[]string{"task", "--", "list", "--all-p"}, "--all-projects"},
		{[]string{"task", "--", "list", "--prof"}, ""},
		{[]string{"agent", "schedule", "--", "print", "--dry"}, "--dry-run"},
		{[]string{"--base-url", "=", "https", ":", "//example.org", ":", "8080/api", "task", "show", "--sort", "pri"}, "priority"},
		{[]string{"task", "--base-url", "https", ":", "//example.org", "list", "--all-p"}, "--all-projects"},
		{[]string{"agent", "run", "--progress-jsonl", "--pol"}, "--policy"},
		{[]string{"agent", "run", "--progress-jsonl", "events.jsonl", "--pol"}, "--policy"},
		{[]string{"--progress-jsonl", "--json", "agent", "schedule", "p"}, "print"},
		{[]string{"inbox", "--sort", "due", "a"}, ""},
		{[]string{"inbox", "--sort", "due", "--", "--so"}, ""},
		{[]string{"inbox", "--sort-order=asc", "a"}, ""},
		{[]string{"inbox", "--sort", "=", "due", "--sort-o"}, "--sort-order"},
		{[]string{"inbox", "--", "a"}, "add"},
		{[]string{"inbox", "--profile", "--sort", "a"}, "add"},
		{[]string{"--profile", "task", "agent", "schedule", "p"}, "print"},
		{[]string{"--config", "=", "config.json", "task", "--json", "show", "--sort", "pri"}, "priority"},
		{[]string{"--profile=demo", "project", "create", "--work"}, "--workspace"},
		{[]string{"task", "update", "--reference", "--clear-l"}, "--clear-labels"},
		{[]string{"task", "update", "--reference", "=", "f"}, "false"},
		{[]string{"task", "ls", "--filter", "--sort", "--pre"}, "--preset"},
		{[]string{"task", "list", "--", "--sort", "d"}, ""},
		{[]string{"task", "add", "--content", ""}, ""},
		{[]string{"notification", "list", "--type", ""}, ""},
		{[]string{"project", "add", "--name", ""}, ""},
		{[]string{"skill", "update", "codex", "--scope", "g"}, "global"},
		{[]string{"auth", "migrate", "--credential-store", "n"}, "native"},
		{[]string{"completion", "install", "pw"}, "pwsh"},
	}
	var queries [][]string
	for _, tc := range cases {
		queries = append(queries, tc.words)
	}
	for i, got := range bashReplies(t, queries) {
		if strings.Join(got, " ") != cases[i].want {
			t.Errorf("%v got %q want %q", queries[i], got, cases[i].want)
		}
	}
}
