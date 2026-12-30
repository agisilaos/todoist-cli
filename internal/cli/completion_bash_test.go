package cli

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	appsettings "github.com/agisilaos/todoist-cli/internal/app/settings"
)

func runBashCompletion(t *testing.T, body string, params ...string) string {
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
	args := append([]string{"--noprofile", "--norc", "-c", bashCompletion + body, "test"}, params...)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bash, args...)
	var diagnostics strings.Builder
	cmd.Stderr = &diagnostics
	output, err := cmd.Output()
	if err != nil {
		t.Fatalf("bash: %v: %s%s", err, output, diagnostics.String())
	}
	return string(output)
}

// Run the actual script once per batch. Pass tokens as arguments so the shell
// never parses an operand or a completion prefix as source.
func bashReplies(t *testing.T, queries [][]string) [][]string {
	t.Helper()
	var args []string
	for _, q := range queries {
		args = append(args, strconv.Itoa(len(q)))
		args = append(args, q...)
	}
	output := runBashCompletion(t, `
while (( $# )); do
  n=$1
  shift
  COMP_WORDS=(todoist "${@:1:n}")
  COMP_CWORD=$n
  _todoist || exit 1
  printf '%s\n' "${COMPREPLY[*]}"
  shift "$n"
done`, args...)
	lines := strings.Split(strings.TrimSuffix(output, "\n"), "\n")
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
	checkOperandFlags(t, bashReplies, nil, false)
}

func checkOperandFlags(t *testing.T, replies func(*testing.T, [][]string) [][]string, noLocalPreview []string, childSortOnly bool) {
	t.Helper()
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
	got := replies(t, queries)
	if !slices.Contains(got[0], "--profile") {
		t.Fatal("missing global flags")
	}
	for i := 1; i < len(got); i++ {
		command := strings.Fields(paths[i])
		want := slices.DeleteFunc(slices.Clone(got[0]), func(flag string) bool {
			switch flag {
			case "--ids-only":
				return !idsOnlyEligible(command, false)
			case "--task-output-version":
				return command[0] != "view" && command[0] != "help" && !taskResourceCommand(command)
			case "--dry-run":
				return slices.Contains(noLocalPreview, paths[i]) || command[0] == "skill" || paths[i] == "completion install" || paths[i] == "completion uninstall"
			case "--force":
				return command[0] == "skill" || command[0] == "review"
			case "--no-input":
				return command[0] == "review"
			}
			return false
		})
		for name := range registered[paths[i]] {
			if childSortOnly && paths[i] == "task view" && (name == "sort" || name == "sort-order") {
				continue // Zsh exposes child sorting after --include-children.
			}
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
	checkValueDomains(t, bashReplies, true)
}

func checkValueDomains(t *testing.T, replies func(*testing.T, [][]string) [][]string, splitEquals bool) {
	t.Helper()
	var queries, wants [][]string
	check := func(paths, option, values string) {
		for _, path := range strings.Split(paths, ",") {
			for _, suffix := range [][]string{{option, "=", ""}, {option + "="}, {option, ""}} {
				if (!splitEquals && len(suffix) == 3) || (option == "--reference" && len(suffix) == 2) {
					continue
				}
				queries = append(queries, append(strings.Fields(path), suffix...))
				wants = append(wants, strings.Fields(values))
			}
		}
	}
	sorted := "completed,upcoming,task list,today,inbox,filter show,task view"
	if !splitEquals {
		sorted += " --include-children"
	}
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
	for i, got := range replies(t, queries) {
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
		{[]string{"task", "list", "--task-output-version=2", "--dry"}, ""},
		{[]string{"today", "--json", "--pla"}, ""},
		{[]string{"today", "--ndjson", "--ids"}, ""},
		{[]string{"today", "-q", "--verb"}, ""},
		{[]string{"task", "list", "--label", "one", "--lab"}, ""},
		{[]string{"task", "add", "--label", "one", "--lab"}, "--label"},
		{[]string{"agent", "plan", "--context-label=one", "--context-l"}, "--context-label"},
		{[]string{"task", "list", "--project=one", "--proj"}, ""},
		{[]string{"--profile", "one", "task", "list", "--prof"}, ""},
		{[]string{"today", "--sort", "none", "--sort-order", "a"}, ""},
		{[]string{"today", "--sort=none", "--sort-o"}, ""},
		{[]string{"task", "list", "--sort-order", "asc", "--sort", "n"}, ""},
		{[]string{"task", "ls", "--sort-order=asc", "--sort=n"}, ""},
		{[]string{"task", "view", "--sort-order", "asc", "--sort", "pri"}, "priority"},
		{[]string{"inbox", "--sort", "due", "--sort-order", "d"}, "desc"},
		{[]string{"task", "add", "--dry-run", "--task-o"}, ""},
		{[]string{"task", "list", "--plain", "--task-output-version", "1"}, ""},
		{[]string{"task", "list", "--ids-only", "--task-o"}, ""},
		{[]string{"task", "--", "list", "--he"}, "--help"},
		{[]string{"--", "task", "list", "-h"}, "-h"},
		{[]string{"task", "--", "list", "--", "--he"}, ""},
		{[]string{"task", "--", "reopen", "--he"}, ""},
		{[]string{"skill", "--", "update", "--he"}, ""},
		{[]string{"profile", "--", "current", "--he"}, "--help"},
		{[]string{"agent", "--", "schedule", "print", "--he"}, "--help"},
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
		{[]string{"task", "add", "-content", "--", "--pri"}, "--priority"},
		{[]string{"task", "ls", "-sort", "pri"}, "priority"},
		{[]string{"--profile", "task", "agent", "schedule", "p"}, "print"},
		{[]string{"--config", "=", "config.json", "task", "--json", "show", "--sort", "pri"}, "priority"},
		{[]string{"--profile=demo", "project", "create", "--work"}, "--workspace"},
		{[]string{"task", "update", "--reference", "--clear-l"}, "--clear-labels"},
		{[]string{"task", "update", "--reference", "=", "f"}, "false"},
		{[]string{"task", "ls", "--filter", "--sort", "--sort"}, "--sort --sort-order"},
		{[]string{"task", "ls", "--filter", "--sort", "--pre"}, ""},
		{[]string{"task", "list", "--filter", "today", "--preset", "n"}, ""},
		{[]string{"task", "list", "--filter=", "--preset", "n"}, "next7"},
		{[]string{"task", "list", "--completed", "--preset=n"}, ""},
		{[]string{"task", "list", "--completed", "--pre"}, ""},
		{[]string{"task", "list", "--completed=false", "--pre"}, "--preset"},
		{[]string{"task", "list", "--completed", "--lab"}, ""},
		{[]string{"task", "list", "--completed", "--id"}, "--ids-only"},
		{[]string{"task", "list", "--completed", "--fil"}, "--filter"},
		{[]string{"task", "list", "--preset", "today", "--fil"}, ""},
		{[]string{"task", "list", "--preset", "today", "--all-p"}, ""},
		{[]string{"task", "list", "--", "--sort", "d"}, ""},
		{[]string{"task", "add", "--content", ""}, ""},
		{[]string{"notification", "list", "--type", ""}, ""},
		{[]string{"project", "add", "--name", ""}, ""},
		{[]string{"skill", "update", "codex", "--scope", "g"}, "global"},
		{[]string{"auth", "migrate", "--credential-store", "n"}, "native"},
		{[]string{"completion", "install", "pw"}, "pwsh"},
		{[]string{"skill", "list", "--", "co"}, "codex"},
		{[]string{"skill", "list", "--", ""}, "codex claude-code"},
		{[]string{"--", "--", "ta"}, ""},
		{[]string{"task", "--", "--", "a"}, ""},
		{[]string{"skill", "install", "--scope", "local", "--", "cl"}, "claude-code"},
		{[]string{"skill", "list", "--", "--sc"}, ""},
		{[]string{"skill", "update", "codex", "--", "cl"}, ""},
		{[]string{"skill", "list", "--", "codex", "co"}, ""},
		{[]string{"completion", "install", "--", "pw"}, "pwsh"},
		{[]string{"completion", "uninstall", "--", "ba"}, "bash"},
		{[]string{"review", "-f"}, ""},
		{[]string{"review", "--no-i"}, ""},
		{[]string{"review", "--dry"}, "--dry-run"},
		{[]string{"task", `"add"`, "--pri"}, "--priority"},
		{[]string{"'task'", "'show'", "--sort", "pri"}, "priority"},
		{[]string{"project", "list", "--task-output-version="}, ""},
		{[]string{"project", "list", "--task-output-version", ""}, ""},
		{[]string{"--task-output-version", "1"}, "1"},
		{[]string{"task", "'update'", "'--reference'", "--pri"}, "--priority"},
		{[]string{"completion", "install", "bash", "--dry"}, ""},
		{[]string{"completion", "uninstall", "--dry"}, ""},
		{[]string{"completion", "install", "-n"}, ""},
		{[]string{"completion", "uninstall", "-n"}, ""},
		{[]string{"skill", "install", "-f"}, ""},
		{[]string{"skill", "list", "-n"}, ""},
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

func TestBashEmptyAssignment(t *testing.T) {
	got := runBashCompletion(t, `
COMP_LINE='todoist task update 123 --description= --pri'
COMP_WORDS=(todoist task update 123 --description = --pri)
COMP_CWORD=6
_todoist
printf '%s\n' "${COMPREPLY[*]}"
COMP_LINE='todoist task update 123 --description= -- --pri'
COMP_WORDS=(todoist task update 123 --description = -- --pri)
COMP_CWORD=7
_todoist
printf '%s\n' "${COMPREPLY[*]}"
`)
	if got != "--priority\n\n" {
		t.Fatalf("empty assignment: %q", got)
	}
}

func TestBashSkillDirectoryWordBreaks(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"a:b_dir", "a=b_dir"} {
		if err := os.Mkdir(filepath.Join(dir, name), 0700); err != nil {
			t.Fatal(err)
		}
	}
	got := runBashCompletion(t, `
cd "$1" || exit 1
for sep in : =; do
  COMP_WORDS=(todoist skill install --path "a${sep}b")
  COMP_CWORD=4
  _todoist
  (( ${#COMPREPLY[@]} == 0 )) || exit 1
  COMP_LINE="todoist skill install --path $PWD/a${sep}b"
  COMP_WORDS=(todoist skill install --path "$PWD/a" "$sep" b)
  COMP_CWORD=6
  _todoist
  printf '%s\n' "${COMPREPLY[*]}"
  COMP_WORDS=(todoist skill install --path "$PWD/a${sep}b")
  COMP_CWORD=4
  _todoist
  printf '%s\n' "${COMPREPLY[*]}"
done
`, dir)
	if got != strings.Repeat("b_dir\n", 4) {
		t.Fatalf("expected only directory suffixes, got %q", got)
	}
}

func TestBashOptionalProgressPath(t *testing.T) {
	queries := [][]string{{"agent", "run", "--progress-jsonl", ""}, {"task", "--progress-jsonl", ""}}
	replies := bashReplies(t, queries)
	if !slices.Contains(replies[0], "--policy") || !slices.Contains(replies[1], "--json") || slices.Contains(replies[1], "list") {
		t.Errorf("unexpected progress suggestions: %v", replies)
	}
}

func TestBashViewTaskOutputVersion(t *testing.T) {
	for _, got := range bashReplies(t, [][]string{{"view", `https://app.todoist.com/app/today\?x=1`, "--task-o"}, {"view", `https://app.todoist.com/app/today\#anchor`, "--task-o"}, {"view", "' https://app.todoist.com/app/task/123 '", "--task-o"}, {"view", `" https://app.todoist.com/app/today "`, "--task-o"}}) {
		if !slices.Contains(got, "--task-output-version") {
			t.Errorf("quoted URL with surrounding spaces: %v", got)
		}
	}
	var queries [][]string
	for _, path := range []string{"task/title-123", "task/%20", "%74ask/123", "task%2F123", "task/%zz", "%2574ask/123", " task /123", "task/  /extra", "project/home-123", "filter/work-123", "label/home-456", "settings", "activity", "today", "completed", "inbox", "upcoming", "task/"} {
		queries = append(queries, []string{"view", "https://app.todoist.com/app/" + path + "?x=1#anchor", "--task-o"})
	}
	for _, link := range []string{" https://app.todoist.com/app/task/123 ", "\thttps://app.todoist.com/app/today  ", "https://app.todoist.com/app/today//", "https://app.todoist.com///app/inbox///", "https://example.org/app/task/123", "http://www.app.todoist.com:8080/app/task/123/trailing", "https://APP.TODOIST.COM/app/filter/abc/", "https://app.todoist.com/app/task//", "https://app.todoist.com/app/upcoming/", "https://app.todoist.com/app/PROJECT/p1"} {
		queries = append(queries, []string{"view", link, "--task-o"})
	}
	for i, got := range bashReplies(t, queries) {
		if want := taskResourceCommand(queries[i][:2]); want != slices.Contains(got, "--task-output-version") {
			t.Errorf("%v got %v, want task output %t", queries[i], got, want)
		}
	}
}

func TestBashConflictingSelectors(t *testing.T) {
	cases := []struct {
		words []string
		want  string
	}{
		{[]string{"task", "add", "--help", "--ids"}, "--ids-only"},
		{[]string{"auth", "help", "login", "--ids"}, ""},
		{[]string{"auth", "help", "--ids-only", "log"}, ""},
		{[]string{"help", "auth", "login", "--ids"}, "--ids-only"},
		{[]string{"auth", "login", "--help", "--ids"}, "--ids-only"},
		{[]string{"task", "help", "add", "--ids"}, "--ids-only"},
		{[]string{"help", "task", "add", "--ids"}, "--ids-only"},
		{[]string{"task", "list", "--label=home", "--completed-by", "d"}, ""},
		{[]string{"task", "list", "--id", "1", "--since"}, ""},
		{[]string{"task", "list", "--all-projects", "--pre"}, ""},
		{[]string{"task", "list", "--all-projects", "--fil"}, ""},
		{[]string{"task", "list", "--all-projects", "--proj"}, ""},
		{[]string{"task", "list", "--parent=1", "--all-p"}, ""},
		{[]string{"task", "list", "--id=1", "--all-p"}, ""},
		{[]string{"task", "list", "--label=home", "--all-p"}, ""},
		{[]string{"task", "list", "--section=home", "--all-p"}, ""},
		{[]string{"task", "list", "--all-projects", "--until"}, ""},
		{[]string{"task", "list", "--since", "today", "--preset", "n"}, ""},
		{[]string{"task", "list", "--since", "today", "--preset=n"}, ""},
		{[]string{"task", "list", "--since", "today", "--lab"}, ""},
		{[]string{"task", "list", "--completed-by=due", "--pre"}, ""},
		{[]string{"task", "list", "--until=today", "--completed"}, "--completed --completed-by"},
		{[]string{"task", "list", "--label", "home", "--completed"}, ""},
		{[]string{"task", "list", "--id=1", "--completed"}, ""},
		{[]string{"task", "list", "--all-projects", "--completed"}, ""},
		{[]string{"task", "list", "--preset", "today", "--completed"}, ""},
		{[]string{"agent", "run", "--plan", "plan.json", "--ins"}, ""},
		{[]string{"agent", "run", "do", "something", "--plan"}, "--planner --plan-version"},
		{[]string{"agent", "apply", "organize", "--pla"}, "--planner --plan-version --plain"},
		{[]string{"agent", "apply", "--pla"}, "--plan --planner --plan-version --plain"},
		{[]string{"task", "list", `--sort="pri`}, "priority"},
		{[]string{"task", "list", "--sort", "=", "'pri"}, "priority"},
		{[]string{"task", "list", "--sort", "'pri"}, "priority"},
		{[]string{"auth", "login", "--credential-store", `"nat`}, "native"},
		{[]string{"auth", "login", "--credential-store='nat"}, "native"},
		{[]string{"task", `"vie`}, "view"},
		{[]string{"agent", "schedule", "print", "--instruction=run", "--plan"}, "--planner --plan-version"},
		{[]string{"agent", "run", "--instruction", "--plan", "--pol"}, "--policy"},
		{[]string{"notification", "read", "--all", "--i"}, ""},
		{[]string{"notification", "read", "--all=false", "--id"}, "--id"},
		{[]string{"notification", "read", "--id", "abc", "--al"}, ""},
		{[]string{"notification", "read", "abc", "--al"}, ""},
		{[]string{"notification", "list", "--read", "--unr"}, ""},
		{[]string{"project", "move", "Home", "--to-personal", "--visibility", "t"}, ""},
		{[]string{"project", "move", "Home", "--to-personal", "--vis"}, ""},
		{[]string{"project", "move", "Home", "--to-workspace=", "--to-p"}, "--to-personal"},
		{[]string{"project", "move", "Home", "--visibility", " ", "--to-p"}, "--to-personal"},
		{[]string{"reminder", "add", "T", "--before=", "--at"}, "--at"},
		{[]string{"reminder", "update", "id", "--at", " ", "--bef"}, "--before"},
		{[]string{"reminder", "update", "id", "--before=", "--bef"}, ""},
		{[]string{"task", "add", "-", "--cont"}, ""},
		{[]string{"agent", "run", "-", "--ins"}, ""},
		{[]string{"project", "move", "Home", "--visibility", "team", "--to-p"}, ""},
		{[]string{"project", "move", "Home", "--to-workspace", "abc", "--vis"}, "--visibility"},
		{[]string{"project", "move", "--to-personal", "--to-personal=false", "--vis"}, "--visibility"},
		{[]string{"today", `--sort="none"`, "--sort-o"}, ""},
		{[]string{"task", "list", "--sort", "=", "'none'", "--sort-order=d"}, ""},
		{[]string{"task", "list", "--filter", "today", "--proj"}, ""},
		{[]string{"task", "list", "--filter", "today", "--completed", "--proj"}, "--project"},
		{[]string{"task", "update", "--clear-due", "--due"}, ""},
		{[]string{"task", "update", "--label", "home", "--clear-l"}, ""},
		{[]string{"task", "reschedule", "--due-date", "today", "--due-local"}, ""},
		{[]string{"task", "move", "--clear-section", "--parent"}, ""},
		{[]string{"task", "move", "--project", "foo", "--sec"}, "--section"},
		{[]string{"task", "move", "--clear-section", "--clear-p"}, "--clear-parent"},
		{[]string{"task", "complete", "title", "--fil"}, ""},
		{[]string{"inbox", "add", "title", "--cont"}, ""},
		{[]string{"reminder", "add", "--at", "noon", "--bef"}, ""},
		{[]string{"auth", "login", "--token-stdin", "--read-o"}, ""},
		{[]string{"label", "update", "--favorite", "--unf"}, ""},
		{[]string{"stats", "vacation", "--on", "--off"}, ""},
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

func TestBashLeadingModesAndCompletedValues(t *testing.T) {
	cases := []struct {
		words []string
		want  string
	}{
		{[]string{"--dry-run", "completion", "i"}, ""},
		{[]string{"completion", "-n", "u"}, ""},
		{[]string{"--force", "sk"}, ""},
		{[]string{"-f", "rev"}, ""},
		{[]string{"--no-input", "rev"}, ""},
		{[]string{"--ids-only", "task", "a"}, ""},
		{[]string{"--ids-only", "--help", "task", "a"}, "add"},
		{[]string{"--ids-only", "--help=false", "task", "a"}, ""},
		{[]string{"--ids-only", "task", "-h", "a"}, "add"},
		{[]string{"--ids-only", "help", "task", "a"}, "add"},
		{[]string{"--ids-only", "task", "help", "a"}, "add"},
		{[]string{"--dry-run", "--help=true", "completion", "i"}, "install"},
		{[]string{"help", "ex"}, "examples"},
		{[]string{"task", "list", "--project=", "--fil"}, "--filter"},
		{[]string{"task", "list", "--project=", "--proj"}, ""},
		{[]string{"task", "list", "--id=", "--fil"}, "--filter"},
		{[]string{"task", "list", "--section", "", "--fil"}, "--filter"},
		{[]string{"task", "list", "--label", " ", "--fil"}, ""},
		{[]string{"task", "list", "--parent=", "--pres"}, "--preset"},
		{[]string{"--ids-only", "task", "l"}, "list ls"},
		{[]string{"project", "--ids-only", "c"}, "collaborators"},
		{[]string{"--ids-only", "filter", "s"}, "show"},
		{[]string{"--task-output-version=2", "task", "s"}, "show"},
		{[]string{"--json", "--task-output-version", "2", "proj"}, ""},
		{[]string{"--config", "--ids-only", "task", "a"}, "add"},
		{[]string{"task", "list", "--sort", "due", "--sort=p"}, ""},
		{[]string{"task", "list", "--sort=due", "--sort", "p"}, ""},
		{[]string{"task", "list", "--filter=", "--proj"}, "--project"},
		{[]string{"task", "list", "--filter", "  ", "--proj"}, "--project"},
		{[]string{"task", "list", "--preset=", "--proj"}, "--project"},
		{[]string{"task", "list", "--preset", "today", "--proj"}, ""},
		{[]string{"task", "add", "--priority=1", "--priority", "p"}, ""},
		{[]string{"task", "add", "--priority", "p1"}, "p1"},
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

func TestBashInteractivePathAtSign(t *testing.T) {
	dir := t.TempDir()
	if !regexp.MustCompile(`^[/a-zA-Z0-9._-]+$`).MatchString(dir) {
		t.Skip("test needs an unquoted temporary path")
	}
	if err := os.Mkdir(filepath.Join(dir, "go@1.2"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "completion.bash"), []byte(bashCompletion), 0600); err != nil {
		t.Fatal(err)
	}
	shell, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash unavailable")
	}
	if runtime.GOOS == "darwin" {
		shell = "/bin/bash"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, shell, "--noprofile", "--norc", "-i")
	cmd.Dir = dir
	cmd.Env = []string{"HOME=" + dir, "HISTFILE=/dev/null", "INPUTRC=/dev/null", "TERM=dumb", "PATH=/bin:/usr/bin"}
	cmd.Stdin = strings.NewReader("source ./completion.bash\ntodoist() { printf '%s' \"$3\"; }\ntodoist skill list --path=" + dir + "/go@1\t\nexit\n")
	got, err := cmd.Output()
	if err != nil || string(got) != "--path="+dir+"/go@1.2" {
		t.Fatalf("interactive completion got %q, %v", got, err)
	}
}

func TestBashSkillNamedHome(t *testing.T) {
	got := runBashCompletion(t, `
user=$(id -un) || exit 1
home="~$user/"
compgen -d -- "$home" >/dev/null || { printf skip; exit 0; }
COMP_WORDS=(todoist skill list --path "$home")
COMP_CWORD=4
_todoist
[[ "${COMPREPLY[0]}" == "$home"* ]] || exit 1
COMP_WORDS=(todoist skill list "--path=$home")
COMP_CWORD=3
_todoist
(( ${#COMPREPLY[@]} == 0 )) || exit 1
printf ok`)
	if got == "skip" {
		t.Skip("no visible directories under named home")
	}
	if got != "ok" {
		t.Fatalf("unexpected named home result %q", got)
	}
}

func TestBashSkillHomePath(t *testing.T) {
	home := t.TempDir()
	if err := os.Mkdir(filepath.Join(home, "Documents"), 0700); err != nil {
		t.Fatal(err)
	}
	got := runBashCompletion(t, `
HOME=$1
COMP_WORDBREAKS="="
COMP_WORDS=(todoist skill install --path = '~/Doc')
COMP_CWORD=5
_todoist
printf -v expected '%q' "$HOME/Documents"
[[ "${COMPREPLY[0]}" == "$expected" ]] || exit 1
COMP_WORDBREAKS=" "
COMP_WORDS=(todoist skill install '--path=~/Doc')
COMP_CWORD=3
_todoist
[[ "${COMPREPLY[0]}" == "--path=$expected" ]] || exit 1
printf '%s' "${#COMPREPLY[@]}"`, home)
	if got != "1" {
		t.Errorf("got %s candidates", got)
	}
}

func TestBashSkillDirectoryEscaping(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"Application Support", "Bob's Files"} {
		if err := os.Mkdir(filepath.Join(dir, name), 0700); err != nil {
			t.Fatal(err)
		}
	}
	got := runBashCompletion(t, `
cd "$1" || exit 1
print_candidate() {
  local expected="$PWD/"
  if [[ "$1" == unquoted ]]; then printf -v expected '%q' "$expected"; fi
  [[ ${#COMPREPLY[@]} == 1 && "${COMPREPLY[0]}" == "$expected"* ]] || exit 1
  printf '%s\n' "${COMPREPLY[0]#"$expected"}"
}
COMP_WORDS=(todoist skill install --path = ./App)
COMP_CWORD=5
_todoist
print_candidate unquoted
COMP_WORDS=(todoist skill install --path Bob)
COMP_CWORD=4
_todoist
print_candidate unquoted
for fragment in "'App" '"App' "'Bob" '"Bob'; do
  COMP_WORDS=(todoist skill install --path "$fragment")
  _todoist
  print_candidate quoted
  COMP_WORDS=(todoist skill install "--path=$fragment")
  COMP_CWORD=3
  _todoist
  print_candidate quoted
  COMP_CWORD=4
done
`, dir)
	if got != `Application\ Support
Bob\'s\ Files
Application Support
Application Support
Application Support
Application Support
Bob'\''s Files
Bob'\''s Files
Bob's Files
Bob's Files
` {
		t.Fatalf("expected escaped directory names, got %q", got)
	}
}
