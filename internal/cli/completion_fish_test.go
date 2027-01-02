package cli

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	appsettings "github.com/agisilaos/todoist-cli/internal/app/settings"
)

// Fish applies the argument mode to every option on a registration line.
// Check the partitions even on builders without Fish.
func TestFishOptionArity(t *testing.T) {
	for line := range strings.SplitSeq(fishCompletion, "\n") {
		fields := strings.Fields(line)
		for i, field := range fields {
			if field != "-l" {
				continue
			}
			name := fields[i+1]
			var want string
			switch name {
			case "config", "policy", "plan", "out", "path", "cmd", "planner":
				want = "-r"
			case "timeout", "task-output-version", "profile", "base-url":
				want = "-x"
			default:
				if commandFlagTakesValue(name) {
					want = "-x"
				}
			}
			if strings.Contains(line, "-n '__todoist_at ") && want != "" {
				repeatable := name == "context-project" || name == "context-label" ||
					(name == "label" && (strings.Contains(line, "__todoist_at task add update'") ||
						strings.Contains(line, "__todoist_at inbox'") || strings.Contains(line, "__todoist_at add'")))
				guarded := strings.Contains(line, "; and __todoist_unused "+name+"'")
				if guarded == repeatable {
					t.Errorf("incorrect repeat policy for --%s in %s", name, line)
				}
			}
			for _, mode := range []string{"-r", "-x"} {
				if slices.Contains(fields, mode) != (mode == want) {
					t.Errorf("--%s: expected argument mode %q in %s", name, want, line)
				}
			}
		}
	}
}

func checkFishCommandDiscovery(check func(string, ...string)) {
	check("", commandNames("")...)
	check("help ", append(commandNames(""), "examples")...)
	for _, cmd := range commandCatalog {
		if cmd.group {
			check(cmd.path+" ", commandNames(cmd.path)...)
			check("help "+cmd.path+" ", commandNames(cmd.path)...)
			group, rest, _ := strings.Cut(cmd.path, " ")
			check(strings.TrimSpace(group+" help "+rest)+" ", commandNames(cmd.path)...)
		}
	}
	for _, option := range []string{"--profile task", "--config skill", "--timeout 5", "--base-url https://example.test", "--task-output-version 2", "--progress-jsonl auth"} {
		check(option+" ", commandNames("")...)
		check("task "+strings.Replace(option, " ", "=", 1)+" ", commandNames("task")...)
	}
	check("--progress-jsonl --json agent --profile task schedule ", "print")
	check("--profile completion task l", "list", "ls")
	check("--profile skill task --config install ", commandNames("task")...)
	check("task --profile ")
	check("task --timeout ")
	check("task --base-url ")
	check("task --task-output-version ", "1", "2")
	check("task --progress-jsonl ", "todoist.fish", "unrelated.txt")
	check("task --config ", "todoist.fish", "unrelated.txt")
	check("task --id 5 ", "todoist.fish", "unrelated.txt")
	check("task -- ", "todoist.fish", "unrelated.txt")
	check("task add --content completion ", "todoist.fish", "unrelated.txt")
	check("task list --filter skill --project install ", "todoist.fish", "unrelated.txt")
	check("skill install ", strings.Fields(completionSkillTargets)...)
	check("skill update --backup --scope local ", strings.Fields(completionSkillTargets)...)
	for _, prefix := range []string{"skill update --backup=true", "skill uninstall --keep-modified=false", "skill update -backup", "skill uninstall -keep-modified=1", "skill list -scope local", "skill install -path=destination"} {
		check(prefix+" ", strings.Fields(completionSkillTargets)...)
	}
	for _, prefix := range []string{"", "agent ", "agent schedule ", "skill install ", "completion uninstall "} {
		check(prefix+"--progress-jsonl unr", "unrelated.txt")
		check(prefix+"--progress-jsonl=./unr", "--progress-jsonl=./unrelated.txt")
		check(prefix+"--config=./unr", "--config=./unrelated.txt")
	}
	check("skill install codex ", "todoist.fish", "unrelated.txt")
	check("task help c", "complete")
	shells := slices.DeleteFunc(commandNames("completion"), func(s string) bool {
		return s == "install" || s == "uninstall"
	})
	for _, action := range []string{"install", "uninstall"} {
		check("completion "+action+" ", shells...)
		check("completion "+action+" --path unr", "unrelated.txt")
		check("completion "+action+" --path=./unr", "--path=./unrelated.txt")
		check("completion "+action+" -path destination ", shells...)
		check("completion "+action+" -path=destination ", shells...)
		check("completion "+action+" --path destination ", shells...)
		check("completion "+action+" fish ", "todoist.fish", "unrelated.txt")
		// Completing before a shell name must never turn it into a file path.
		check("completion " + action + " --pat")
	}
}

func TestFishLegacyMultilineCompletion(t *testing.T) {
	fish, err := exec.LookPath("fish")
	if err != nil {
		t.Skip("fish unavailable")
	}
	dir := t.TempDir()
	script := strings.Replace(fishCompletion, "commandline -pc --tokens-raw", "false", 1)
	if script == fishCompletion {
		t.Fatal("failed to disable raw token support")
	}
	if err := os.WriteFile(filepath.Join(dir, "todoist.fish"), []byte(script), 0600); err != nil {
		t.Fatal(err)
	}
	var duplicates []string
	for _, escape := range []string{"\\x3e", "\\X3C", "\\u003e", "\\U0000003c", "\\076", "\\\\x3e", "\"\\x3e\"", "\\x41"} {
		duplicates = append(duplicates, "todoist task add --content "+escape+" --content")
	}
	for i, reply := range fishBatch(t, fish, dir, t.TempDir(), duplicates, 0) {
		if reply != "" {
			t.Errorf("%q: unexpected completion %q", duplicates[i], reply)
		}
	}
	var queries, wants []string
	check := func(query, want string) {
		queries = append(queries, "todoist agent "+query)
		wants = append(wants, want)
	}
	check("run --context-label '>' --instruction >--policy '>\n--policy' --context-project work --policy", "--policy")
	check("--profile '>' --config >planner '>\nplanner' run --on-error=f", "--on-error=fail")
	check("--profile \\> --config 'foo\nplanner' run --on-error=f", "--on-error=fail")
	check("--profile \\< --config >file 'foo\nplanner' run --on-error=f", "--on-error=fail")
	check("--config 'foo\nplanner' run >tod", "todoist.fish")
	check("--config 'foo\nplanner' run 2> ", "todoist.fish")
	check("--profile \\x3e --config >file 'foo\nplanner' run --on-error=f", "--on-error=fail")
	for _, redirect := range []string{"2>&1", ">&2", "&>file", ">>file"} {
		check("--config "+redirect+" 'foo\nplanner' run --on-error=f", "--on-error=fail")
	}
	for i, reply := range fishBatch(t, fish, dir, t.TempDir(), queries, 0) {
		want := wants[i]
		if fields := strings.Fields(reply); len(fields) == 0 || fields[0] != want {
			t.Errorf("%q: got %q, want %q", queries[i], reply, want)
		}
	}
}

func TestFishValueCompletion(t *testing.T) {
	fish, err := exec.LookPath("fish")
	if err != nil {
		t.Skip("fish unavailable")
	}
	dir := t.TempDir()
	for name, body := range map[string]string{"todoist.fish": fishCompletion, "unrelated.txt": ""} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	var queries []string
	var wants [][]string
	check := func(prefix string, values ...string) {
		queries = append(queries, "todoist "+prefix)
		wants = append(wants, values)
	}
	checkFishCommandDiscovery(check)
	value := func(option, candidates string) {
		values := strings.Fields(candidates)
		check(option+" ", slices.Clone(values)...)
		flag := option[strings.LastIndex(option, " ")+1:]
		for i := range values {
			values[i] = flag + "=" + values[i]
		}
		check(option+"=", values...)
	}
	for _, path := range []string{"task list", "task show", "filter show", "inbox", "completed", "today", "upcoming"} {
		value(path+" --sort", "due deadline priority added updated completed content order none")
		value(path+" --sort due --sort-order", "asc desc")
	}
	for _, path := range []string{"add", "task add", "task update"} {
		value(path+" --priority", "1 2 3 4 p1 p2 p3 p4")
	}
	value("inbox add --priority", "1 2 3 4")
	value("task ls --preset", "today overdue next7")
	value("task list --truncate-width", "")
	value("task update --duration-unit", "minute day")
	value("task add --duration-unit", "minute day")
	value("inbox add --duration-unit", "minute day")
	value("task list --completed --completed-by", "completion due")
	value("completed --completed-by", "completion due")
	value("project move --visibility", "restricted team public")
	value("project create --workspace", "")
	value("project update --name task --color", "")
	check("agent planner --cmd unr", "unrelated.txt")
	value("agent apply --on-error", "fail continue")
	value("agent --config 'foo\nplanner' run --on-error", "fail continue")
	value("--profile 'foo\nplanner' agent apply --on-error", "fail continue")
	value("agent --config foo\\nplanner schedule print --on-error", "fail continue")
	value("agent --config >foo 2>&1 'foo\nplanner' run --on-error", "fail continue")
	check("agent --config >foo 2>&1 'foo\nplanner' run --on-error=f", "--on-error=fail")
	check("agent run --instruction >foo 2>&1 'foo\n--policy' --instruction")
	check("agent run --instruction >foo 2>&1 'foo\n--policy' --pol", "--policy")
	check("agent --config >file '>\nplanner' run --on-error=f", "--on-error=fail")
	value("agent --config >file '>\nplanner' run --on-error", "fail continue")
	value("agent --config 2>&1 '2>&\nplanner' run --on-error", "fail continue")
	check("agent run --instruction >file '>\n--policy' --instruction")
	check("agent run --instruction '>' 'foo\n--policy' --pol", "--policy")
	value("agent run >file --on-error", "fail continue")
	value("agent --config 'foo\nplanner' --profile >file '>' run --on-error", "fail continue")
	value("agent --config 'foo\nplanner' >run run --on-error", "fail continue")
	value("agent --config 'foo\n' --profile '' run --on-error", "fail continue")
	check("agent run --instruction 'a\nb' >file --instruction")
	check("agent run --instruction 'a\n' >file --instruction")
	check("agent run --instruction 'a\n--policy' >file --pol", "--policy")
	value("agent --config >foo 'foo\nplanner' run --on-error", "fail continue")
	check("agent --config 'foo\nplanner' run >unr", "unrelated.txt")
	value("agent --config 'foo\nplanner' run >file --on-error", "fail continue")
	value("agent 2>/dev/null --config 'foo\nplanner' run <input 2>&1 --on-error", "fail continue")
	value("agent --profile '>' --config 'foo\nplanner' run >file --on-error", "fail continue")
	value("agent --config 'foo\nplanner' run >'file\nname' --on-error", "fail continue")
	check("agent --config 'foo\nplanner' run --on-error 'f", "fail")
	check("agent --profile 'foo\napply' plan --on-error")
	check("task --profile 'foo\nlist' update --description", "--description")
	value("auth login --credential-store", "native file")
	value("task list --task-output-version", "1 2")
	value("skill list --scope", "local global")
	value("settings update --time-format", "12 12h 24 24h")
	value("settings update --date-format", "us mm-dd-yyyy mdy intl dd-mm-yyyy dmy")
	for _, flag := range []string{"start-day", "next-week"} {
		value("settings update --"+flag, "monday tuesday wednesday thursday friday saturday sunday mon tue wed thu fri sat sun")
	}
	for _, flag := range []string{"reminder-push", "reminder-desktop", "reminder-email", "completed-sound-desktop", "completed-sound-mobile"} {
		value("settings update --"+flag, "true on yes 1 false off no 0")
	}
	var themes []string
	for _, theme := range appsettings.Themes() {
		themes = append(themes, theme.Name)
	}
	value("settings update --theme", strings.Join(themes, " "))
	for _, option := range []string{"task add --content", "task list --filter", "review --filter", "project add --name", "comment add --task", "today --timeout", "today --profile", "agent run --instruction"} {
		value(option, "")
	}
	for _, option := range []string{"today --config", "agent run --plan", "agent run --policy", "agent plan --out", "planner --cmd"} {
		check(option+" unr", "unrelated.txt")
	}
	check("task list --wide --js", "--json")
	check("task list --filter work --js", "--json")
	check("task list --sort=due --js", "--json")
	check("task list --progress-jsonl --js", "--json")

	// Compare actual long options with parser registrations, including aliases.
	commands, globals := documentedCommandFlags(t)
	checkFlags := func(prefix, command string, used ...string) {
		t.Helper()
		local, ok := commands[command]
		if !ok {
			t.Fatalf("no flag inventory for %s", command)
		}
		var options []string
		args := strings.Fields(command)
		for flag := range globals {
			if slices.Contains(used, flag) {
				continue
			}
			if flag == "ids-only" && !idsOnlyEligible(args, false) {
				continue
			}
			if flag == "task-output-version" && !taskResourceCommand(args) {
				continue
			}
			options = append(options, "--"+flag)
		}
		for flag := range local {
			if flag != "h" && !globals[flag] && !slices.Contains(used, flag) {
				options = append(options, "--"+flag)
			}
		}
		check(prefix+" --", options...)
	}
	for _, command := range commandCatalog {
		group, _, nested := strings.Cut(command.path, " ")
		if !nested {
			continue
		}
		switch group {
		case "task", "project", "filter", "section", "label", "comment", "reminder", "notification":
		default:
			continue
		}
		checkFlags(command.path, command.path)
		for _, alias := range strings.Fields(command.aliases) {
			checkFlags(group+" "+alias, command.path)
		}
	}
	// parseGlobalFlags keeps --json as the instruction value, so --on-error is the policy value.
	checkFlags("agent run --instruction --json --policy --on-error fail", "agent run", "instruction", "policy")
	checkFlags("add", "add")
	checkFlags("--profile delete task --config update ls", "task list", "profile", "config")
	checkFlags("task add --content move", "task add", "content")
	checkFlags("task update --description list", "task update", "description")
	checkFlags("task --json rm", "task delete", "plain", "ndjson")
	checkFlags("--profile delete comment --timeout 5 ls", "comment list", "profile")
	checkFlags("filter show update", "filter show")
	checkFlags("notification --config list read", "notification read", "config")
	checkFlags("label update --name list", "label update", "name")
	checkFlags("reminder --json del", "reminder delete", "plain", "ndjson")
	checkFlags("section add --name delete", "section add", "name")
	value("section ls --cursor", "")
	value("comment list --limit", "")
	value("label add --order", "")
	checkFlags("--profile task project --config add ls", "project list", "profile", "config")
	checkFlags("--base-url=task project --timeout 5 show", "project view", "base-url")
	checkFlags("--progress-jsonl task project list", "project list", "progress-jsonl")
	checkFlags("--progress-jsonl -q project move", "project move", "progress-jsonl", "verbose")
	checkFlags("project update --name task --description add", "project update", "name", "description")
	checkFlags("project view delete", "project view")
	check("project list -- --")

	// Exercise all global conflicts against a route accepting every mode.
	for _, mode := range []string{"json", "plain", "ndjson", "ids-only"} {
		var excluded []string
		for _, other := range []string{"json", "plain", "ndjson", "ids-only"} {
			if mode != other {
				excluded = append(excluded, other)
			}
		}
		checkFlags("task list --"+mode, "task list", excluded...)
	}
	checkFlags("--profile work task --config=cfg list --base-url=url --progress-jsonl -v", "task list",
		"profile", "config", "base-url", "progress-jsonl", "quiet")
	checkFlags("task list --config cfg --profile=work --base-url url --progress-jsonl=- --quiet", "task list",
		"profile", "config", "base-url", "progress-jsonl", "verbose")
	checkFlags("task list --quiet-json --timeout 2 --task-output-version 1", "task list")
	checkFlags("task list --filter --json --profile --config", "task list", "filter", "profile")
	checkFlags("task list -filter --profile --config --quiet", "task list", "filter", "config")
	checkFlags("task list --progress-jsonl log -q --version --json", "task list", "progress-jsonl", "verbose")
	checkFlags("task list --filter --version --json", "task list", "filter", "plain", "ndjson", "ids-only")
	checkFlags("task list --filter 'x\n--json' --config 'a\n--profile' >file", "task list", "filter", "config")
	checkFlags("task list --filter x\\n--profile --verbose", "task list", "filter", "quiet")
	check("task list --json --help --plain")
	check("task list --profile= --profile")
	check("task list --profile work '--profile")
	check("task list --json \"--plain")
	check("task list --profile work --profile 'unr")
	check("task list --config cfg --config 'unr", "unrelated.txt")
	check("task list --profile cfg \\--profile")
	check("task list --progress-jsonl --progress-jsonl")
	check("task list --config file --config unr", "unrelated.txt")
	check("task list --config file --config=unr", "--config=unrelated.txt")
	check("task list --profile name --profile unr")
	check("task list --base-url url --base-url unr")
	check("task list --quiet --verb")
	check("task list -v --quiet", "--quiet-json")
	check("task list --json --sort d", "due", "deadline")

	// Cover commands outside the local flag inventory and ambiguous routes.
	for _, cmd := range commandCatalog {
		if cmd.group || cmd.path == "help" {
			continue
		}
		args := strings.Fields(cmd.path)
		for flag, eligible := range map[string]bool{
			"--ids-only":            idsOnlyEligible(args, false),
			"--task-output-version": cmd.path == "view" || taskResourceCommand(args),
		} {
			prefix := cmd.path + " " + flag
			if eligible {
				check(prefix, flag)
			} else {
				check(prefix)
			}
		}
	}
	for _, prefix := range []string{"task", "help task delete", "task help delete", "project delete -h", "--help agent apply", "skill install --help=true"} {
		check(prefix+" --ids-only", "--ids-only")
		check(prefix+" --task-output-version", "--task-output-version")
	}
	for _, root := range commandNames("") {
		if idsOnlyEligible([]string{root, "help"}, false) {
			check(root+" help --ids-only", "--ids-only")
		} else {
			check(root + " help --ids-only")
		}
		check(root+" help --task-output-version", "--task-output-version")
	}
	check("auth help login --ids-only")
	check("agent help apply --ids-only")
	check("agent help apply -h --ids-only", "--ids-only")
	check("auth help login --task-output-version", "--task-output-version")
	for _, shell := range []string{"BASH", "Zsh", "' Fish '", "PowerShell", "PWSH"} {
		check("completion " + shell + " --ids-only")
		check("completion " + shell + " --task-output-version")
	}
	check("task list --filter delete --ids-only", "--ids-only")
	check("--profile task project --timeout 5 collaborators --ids-only", "--ids-only")
	check("--progress-jsonl auth task --json show --task-output-version", "--task-output-version")
	check("view https://app.todoist.com/app/today --task-output-version", "--task-output-version")
	check("project delete --id --help --ids-only")
	check("task rm --help=false --ids-only")
	check("--profile help agent schedule print --task-output-version")
	check("inbox --sort due --ids-only", "--ids-only")
	check("inbox add --ids-only")
	check("completion pwsh --task-output-version")
	value("project delete --task-output-version", "1 2")
	check("project delete --id help --ids-only")
	check("project delete --id --task-output-version --ids-only")
	check("task delete --help --help=false --ids-only")

	// Plain, single-use resource options should disappear after a value.
	// Cover aliases, interleaved globals and flag-shaped values.
	for _, prefix := range []string{"task list --limit 5", "task ls -limit=5", "--profile task task --json ls --limit=5", "task list --filter --limit --limit 2"} {
		check(prefix + " --limit")
	}
	check("task list --filter --limit --lim", "--limit")
	check("task list --filter=--limit --lim", "--limit")
	check("task list --filter --profile --limit 5 --limit")
	check("task list --label one --label")
	check("task add --label one --lab", "--label")
	check("task update --label=one --lab", "--label")
	check("task list --wide --wi", "--wide")
	check("task update --content -- --description x --description")
	check("task update --id -1 --id")
	check("task update --description 'Example\n--id=123' --id", "--id")
	check("task update --description 'Example\n--id=123' --id 2 --id")
	check("task update --description Example\\n--id=123 --id", "--id")
	check("task list --filter 'x\n--' --limit 5 --limit")
	check("task update > --id=123 --id", "--id")
	check("task update --description 'a\nb' > --id=123 --id", "--id")
	check("task update --description > file --id 'a\nb' --id", "--id")
	check("task update --description > file --id --id", "--id")
	check("task update --content --id --id", "--id")
	check("task update --content=one --desc", "--description")
	check("task update --content=one --content unr")
	check("task update --content=one --content=unr")
	check("project create --name work --name")
	check("filter update -query today --query")
	check("section ls --cursor abc --cursor")
	check("label add --order 1 --order")
	check("comment update --content body --content")
	check("reminder rm --id 10 --id")
	check("notification ls --offset 10 --offset")
	check("notification list --limit 10 --off", "--offset")

	for _, prefix := range []string{"add", "inbox add"} {
		check(prefix+" --label home --lab", "--label")
		check(prefix + " --priority 1 --priority")
	}
	for _, prefix := range []string{"agent plan", "agent apply", "agent run", "agent schedule print"} {
		check(prefix+" --context-label work --context-l", "--context-label")
		check(prefix+" --context-project=home --context-p", "--context-project")
		check(prefix + " --context-completed 7d --context-completed")
	}
	check("task list --sort due --sort", "--sort-order")
	check("task show --sort-order=asc --sort-order")
	check("task update -priority p1 --priority")
	check("upcoming --label home --label")
	check("auth migrate --credential-store file --credential-store")
	check("activity --limit 3 --limit")
	check("settings update --next-week monday --next-week")
	check("settings update --reminder-email=false --reminder-email")
	check("skill update --scope local --scope")
	checkFlags("review --out report", "review", "out")
	check("agent run --policy policy.json --policy")
	check("planner --cmd tool --cmd")
	checkFlags("agent planner --cmd tool", "agent planner", "cmd")
	for _, action := range []string{"plan", "apply", "run", "planner", "examples", "status"} {
		checkFlags("agent "+action, "agent "+action)
	}
	check("agent planner --cmd tool --context-completed")
	check("agent schedule print --pol", "--policy")
	check("agent run --instruction --policy --pol", "--policy")
	check("review --out report --out unr", "unrelated.txt")
	check("agent run --policy p --policy=unr", "--policy=unrelated.txt")
	value("skill list --scope local --scope", "local global")
	value("settings update --next-week monday --start-day", "monday tuesday wednesday thursday friday saturday sunday mon tue wed thu fri sat sun")

	// Bound each Fish process independently as the command matrix grows.
	home := t.TempDir()
	var replies []string
	for batch := range slices.Chunk(queries, 100) {
		replies = append(replies, fishBatch(t, fish, dir, home, batch, len(replies))...)
	}
	for i, reply := range replies {
		var got []string
		for line := range strings.SplitSeq(strings.TrimSpace(reply), "\n") {
			if line != "" {
				candidate, _, _ := strings.Cut(line, "\t")
				got = append(got, candidate)
			}
		}
		slices.Sort(got)
		slices.Sort(wants[i])
		if !slices.Equal(got, wants[i]) {
			t.Errorf("query %d %q: got %q, want %q", i+1, queries[i], got, wants[i])
		}
	}
}

func fishBatch(t *testing.T, fish, dir, home string, queries []string, offset int) []string {
	t.Helper()
	// Query the shell's completion engine without executing any CLI command.
	const probe = `source ./todoist.fish; or exit 1
while read -lz query
    echo BEGIN
    complete -C "$query"
end
exit 0`
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, fish, "--no-config", "-c", probe)
	cmd.Dir = dir
	cmd.Env = []string{"HOME=" + home, "PATH=" + os.Getenv("PATH"), "XDG_CONFIG_HOME=" + home, "XDG_DATA_HOME=" + home}
	cmd.Stdin = strings.NewReader(strings.Join(queries, "\x00") + "\x00")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("fish batch starting at query %d: %v: %s", offset+1, err, out)
	}
	replies := strings.Split(string(out), "BEGIN\n")
	if len(replies) != len(queries)+1 || replies[0] != "" {
		t.Fatalf("unexpected fish output starting at query %d: %s", offset+1, out)
	}
	return replies[1:]
}
