package cli

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Run the real Zsh line editor in an isolated pseudo-terminal. Observe
// matches through compadd without executing any of the command lines.
func zshReplies(t *testing.T, queries [][]string) [][]string {
	t.Helper()
	lines := runZshEditor(t, queries, false, false, 1)
	got := make([][]string, len(lines))
	for i, line := range lines {
		got[i] = strings.Fields(line)
	}
	return got
}

func runZshEditor(t *testing.T, queries [][]string, insert, foldCase bool, presses int, env ...string) []string {
	t.Helper()
	shell, err := exec.LookPath("zsh")
	if err != nil {
		t.Skip("zsh unavailable")
	}
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "sampleDirectory/child"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, ".agents/skills/todoist-cli"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "xdg/bash-completion/completions"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../../../README.md", filepath.Join(dir, "xdg/bash-completion/completions/todoist")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../README.md", filepath.Join(dir, "xdg", "last_plan.json")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("sampleDirectory", filepath.Join(dir, "dirAlias")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../sampleFile", filepath.Join(dir, "sampleDirectory", "linked.json")); err != nil {
		t.Fatal(err)
	}
	var input strings.Builder
	for _, q := range queries {
		input.WriteString(strings.Join(q, " "))
		input.WriteByte('\n')
	}
	const setup = `
fpath=($PWD $fpath)
autoload -Uz compinit
compinit -D -u
compdef _todoist todoist
unsetopt AUTO_LIST
typeset -ar references=(important data)
opts=(--out README.md)
FILTER=today
if [[ $LINK_SCRIPT == true ]]; then
  mkdir -p "$HOME/.zfunc" && ln README.md "$HOME/.zfunc/_todoist" || exit 1
fi
if [[ $LOCAL_XDG == true ]]; then XDG_CONFIG_HOME=$PWD/custom; fi
if [[ $FOLD_CASE == true ]]; then zstyle ':completion:*' matcher-list 'm:{a-zA-Z}={A-Za-z}'; fi
compadd() {
  local -a matches
  builtin compadd -O matches "$@"
  found+=("${matches[@]}")
  builtin compadd "$@"
}
if [[ $INSERT == true ]]; then unfunction compadd; fi
probe() {
  local -aU found
  local query
  while IFS= read -r query; do
    found=()
    if [[ $query == preview=* || $query == *"| todoist "* || $query == *"|& todoist "* || $query == TODOIST_CONFIG=* || $query == XDG_CONFIG_HOME=* || $query == *"&& todoist "* || $query == "todoist help && "* ]]; then
      BUFFER=$query
    else
      BUFFER="todoist $query"
    fi
    if [[ $BUFFER == *'|'* && $BUFFER != *"| todoist "* && $BUFFER != *"|& todoist "* ]]; then
      local before_cursor=${BUFFER%%|*}
      BUFFER="$before_cursor${BUFFER#*|}"
      CURSOR=$#before_cursor
    else
      CURSOR=$#BUFFER
    fi
    repeat $PRESSES zle complete-word
    if [[ $INSERT == true ]]; then
      print -r -- "$BUFFER" >>results
    else
      print -r -- "${found[*]}" >>results
    fi
  done <queries.txt
  BUFFER=''
  print -r -- FINISHED
}
zle -N probe
bindkey '^X' probe
KEYTIMEOUT=1
print READY
`
	const harness = `
zmodload zsh/zpty || exit 1
zpty z zsh -fi
zpty -w z 'source ./setup'
zpty -r z log '*READY*' || exit 1
zpty -w -n z $'\x18'
zpty -r z log '*FINISHED*' || exit 1
zpty -d z
cat results
`
	for name, body := range map[string]string{"README.md": "fixture", "sampleFile": "", "sampleDirectory/last_plan.json": "", "setup": setup, "_todoist": zshCompletion, "queries.txt": input.String()} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, shell, "-f", "-c", harness)
	cmd.Dir = dir
	cmd.Env = []string{"PRESSES=" + strconv.Itoa(presses), "FOLD_CASE=" + strconv.FormatBool(foldCase), "INSERT=" + strconv.FormatBool(insert), "HOME=" + dir, "TERM=dumb", "PATH=" + filepath.Dir(shell) + ":/usr/bin:/bin"}
	cmd.Env = append(cmd.Env, env...)
	buf, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("zsh: %v %s", err, buf)
	}
	lines := strings.Split(strings.TrimSuffix(string(buf), "\n"), "\n")
	if len(lines) != len(queries) {
		t.Fatalf("got %d replies for %d queries", len(lines), len(queries))
	}
	return lines
}

// Inspect the resulting line with the original compadd builtin. An
// intermediate candidate alone does not guarantee Tab inserts it.
func TestZshPreservesDelimiterOnRepeatedTab(t *testing.T) {
	lines := []string{
		"completion uninstall --| --path README.md",
		"completion uninstall -| README.md",
		"completion install --path README.md '-'",
		"completion install --path README.md -",
		"completion install --path README.md '--'",
		"task update id:123 -| --dry-run",
		"task delete --| --yes",
		"--dry-run agent run --| --out README.md",
	}
	var queries [][]string
	for _, line := range lines {
		queries = append(queries, strings.Fields(line))
	}
	for i, got := range runZshEditor(t, queries, true, false, 2) {
		if got != "todoist "+strings.ReplaceAll(lines[i], "|", "") {
			t.Errorf("%q changed to %q", lines[i], got)
		}
	}
}

func TestZshCaseInsensitiveInsertion(t *testing.T) {
	queries := [][]string{strings.Fields("task update id:123 --Desc| --priority 2"), strings.Fields("task update id:123 --Desc"), strings.Fields("--config ~/.zfunc/_todoist Comp| uninstall zsh"),
		strings.Fields("completion unin| zsh --path $TODOIST_CONFIG")}
	got := runZshEditor(t, queries, true, true, 1, "TODOIST_CONFIG=custom-config/config.json")
	if got[0] != "todoist task update id:123 --Desc --priority 2" || strings.TrimSpace(got[1]) != "todoist task update id:123 --description" ||
		got[2] != "todoist --config ~/.zfunc/_todoist Comp uninstall zsh" || got[3] != "todoist completion unin zsh --path $TODOIST_CONFIG" {
		t.Fatalf("case-insensitive completion: %q", got)
	}
}

func TestZshTabInsertion(t *testing.T) {
	cases := []struct{ query, want string }{
		{"task list --pre", "task list --preset"},
		{`"notification" li`, `"notification" list`},
		{`task "show" --ful`, `task "show" --full`},
		{`task list --sort "none" --sort-o`, `task list --sort "none" --sort-o`},
		{`task list --sort='none' --sort-o`, `task list --sort='none' --sort-o`},
		{`task list --completed="true" --pre`, `task list --completed="true" --pre`},
		{"upcoming 3 --da", "upcoming 3 --da"},
		{"upcoming --project Home --da", "upcoming --project Home --days"},
		{"-- agent schedule print --dry", "-- agent schedule print --dry-run"},
		{"agent -- schedule print --for", "agent -- schedule print --force"},
		{"task list --completed --completed=false --filter today --proj", "task list --completed --completed=false --filter today --proj"},
		{"task list --completed --completed=false --pre", "task list --completed --completed=false --preset"},
		{"task list --completed --filter today --proj", "task list --completed --filter today --project"},
		{"task list --all-projects --lab", "task list --all-projects --label"},
		{"task list --label home --all-p", "task list --label home --all-projects"},
		{"--force skill install co", "--force skill install co"},
		{"skill install --force co", "skill install --force co"},
		{"--dry-run completion install zs", "--dry-run completion install zs"},
		{"--ids-only profile help li", "--ids-only profile help li"},
		{"--ids-only help profile li", "--ids-only help profile list"},
		{"--ids-only task help a", "--ids-only task help add"},
		{"--force --help -h=false skill install co", "--force --help -h=false skill install co"},
		{"--force skill install --help=T co", "--force skill install --help=T codex"},
		{"task list --preset= --proj", "task list --preset= --project"},
		{"task list --preset= --pre", "task list --preset= --pre"},
		{"task list --project= --pre", "task list --project= --preset"},
		{`task list --preset " " --fil`, `task list --preset " " --filter`},
		{"--help task --help=false li", "--help task --help=false list"},
		{"-h task --help=true li", "-h task --help=true list"},
		{"--json task --json li", "--json task --json list"},
		{"task list --since yesterday --lab", "task list --since yesterday --label"},
		{"task list --completed --since yesterday --lab", "task list --completed --since yesterday --lab"},
		{"-q --quiet task li", "-q --quiet task list"},
		{"--dry-run -n task li", "--dry-run -n task list"},
		{"--timeout 10 --timeout 20 task li", "--timeout 10 --timeout 20 task list"},
		{"--task-output-version 1 --task-output-version=2 task li", "--task-output-version 1 --task-output-version=2 task list"},
		{"view //app.todoist.com/app/today --json --task-o", "view //app.todoist.com/app/today --json --task-output-version"},
		{"view //app.todoist.com/app/task/123 --task-o", "view //app.todoist.com/app/task/123 --task-o"},
		{"view https://app.todoist.com/APP/task/123/app/x --task-o", "view https://app.todoist.com/APP/task/123/app/x --task-o"},
		{"--ids-only task -- --he", "--ids-only task -- --he"},
		{"--ids-only task -- list --he", "--ids-only task -- list --help"},
		{"view https://WWW.app.todoist.com/app/task/123 --task-o", "view https://WWW.app.todoist.com/app/task/123 --task-o"},
		{"view https://www.APP.todoist.com/app/task/123 --task-o", "view https://www.APP.todoist.com/app/task/123 --task-output-version"},
		{"view https://WWW.app.todoist.com/app/today --task-o", "view https://WWW.app.todoist.com/app/today --task-output-version"},
		{"--json --task-output-version=2 task -- --he", "--json --task-output-version=2 task -- --he"},
		{"--json --task-output-version=2 filter -- --he", "--json --task-output-version=2 filter -- --he"},
		{"--json --task-output-version=2 task -- list --he", "--json --task-output-version=2 task -- list --help"},
		{"--json --task-output-version 2 filter -- show --he", "--json --task-output-version 2 filter -- show --help"},
		{"--dry-run auth logo", "--dry-run auth logo"},
		{"--dry-run profile re", "--dry-run profile re"},
		{"profile remove --dry", "profile remove --dry"},
		{"auth logout --dry", "auth logout --dry"},
		{"--json --task-output-version 2 -- view https://app.todoist.com/app/task/123 --he", "--json --task-output-version 2 -- view https://app.todoist.com/app/task/123 --help"},
		{"--json --task-output-version 2 -- view https://app.todoist.com/app/project/123 --he", "--json --task-output-version 2 -- view https://app.todoist.com/app/project/123 --he"},
		{"--dry-run planner --cmd demo --se", "--dry-run planner --cmd demo --se"},
		{"agent planner -n --se", "agent planner -n --se"},
		{"--dry-run auth login --tok", "--dry-run auth login --tok"},
		{"--ids-only task -- --help a", "--ids-only task -- --help a"},
		{"task -- list --progress-jsonl sampleF", "task -- list --progress-jsonl sampleF"},
		{"auth logi| --oauth-device --dry-run", "auth logi --oauth-device --dry-run"},
		{"auth logo| --progress-jsonl --dry-run", "auth logo --progress-jsonl --dry-run"},
		{"task m| --json --task-output-version 2", "task m --json --task-output-version 2"},
		{"auth --dry| -- logout", "auth --dry -- logout"},
		{"--dry| -- profile remove work", "--dry -- profile remove work"},
		{"task add -- -x| y", "task add -- -x y"},
		{"auth --dry| logout", "auth --dry logout"},
		{"--dry| profile remove work", "--dry profile remove work"},
		{"--dry-run --help auth logo| -h=false", "--dry-run --help auth logo -h=false"},
		{"task list --sort n| --sort-order asc", "task list --sort n --sort-order asc"},
		{"task list --pre| --project Work", "task list --pre --project Work"},
		{"task list --pre| --json", "task list --pre --json"},
		{"task list --sort pr| --json", "task list --sort priority  --json"},
		{"--dry-run au| -- logout", "--dry-run au -- logout"},
		{"--dry-run -- au| logout", "--dry-run -- au logout"},
		{"--dry-run agent plann| --set -cmd --help", "--dry-run agent plann --set -cmd --help"},
		{"task add --content --pri| --json", "task add --content --pri --json"},
		{"task add -description --pri| --json", "task add -description --pri --json"},
		{"task list --filter --pro| --json", "task list --filter --pro --json"},
		{"auth --progress-jsonl --dry| logout", "auth --progress-jsonl --dry logout"},
		{`--ids-only t| add "Buy milk"`, `--ids-only t add "Buy milk"`},
		{"--ids-only up| add", "--ids-only up add"},
		{"--ids-only up| 14", "--ids-only upcoming  14"},
		{"--ids-only up| 14 15", "--ids-only up 14 15"},
		{"--ids-only act| extra", "--ids-only act extra"},
		{"--ids-only comp| extra", "--ids-only comp extra"},
		{"view 'https://app.todoist.com/app/task/123#%zz' --json --task-o", "view 'https://app.todoist.com/app/task/123#%zz' --json --task-o"},
		{"view 'https://app.todoist.com/app/task/123?%zz#%20' --json --task-o", "view 'https://app.todoist.com/app/task/123?%zz#%20' --json --task-output-version"},
		{"--ids-only pro| add", "--ids-only pro add"},
		{"--ids-only pro| list", "--ids-only project  list"},
		{"--json --task-output-version 2 ta| move", "--json --task-output-version 2 ta move"},
		{"notification read --al| -- 123", "notification read --al -- 123"},
		{"task move --fil| -- id:123", "task move --fil -- id:123"},
		{`auth logo| --progress-jsonl "--dry-run"`, `auth logo --progress-jsonl "--dry-run"`},
		{"--json --task-output-version 2 vi| https://app.todoist.com/app/project/123", "--json --task-output-version 2 vi https://app.todoist.com/app/project/123"},
		{"--json --task-output-version 2 vi| https://app.todoist.com/app/task/123", "--json --task-output-version 2 view  https://app.todoist.com/app/task/123"},
		{`\--dry| profile remove work`, `\--dry profile remove work`},
		{"--ids-o| -- task add foo", "--ids-o -- task add foo"},
		{"--for| -- skill install codex", "--for -- skill install codex"},
		{"task --for| -- complete --filter Work --id 1", "task --for -- complete --filter Work --id 1"},
		{"--for| -- task complete --filter Work --id 1", "--for -- task complete --filter Work --id 1"},
		{"task --for| -- move --filter Work --id 1", "task --for -- move --filter Work --id 1"},
		{"agent --for| -- apply --plan demo --confirm token", "agent --for -- apply --plan demo --confirm token"},
		{`task complete --filter today --for| --forever=false`, `task complete --filter today --for --forever=false`},
		{`task complete --filter today --fore| --forever`, `task complete --filter today --fore --forever`},
		{`task complete --filter today --forever --for`, `task complete --filter today --forever --for`},
		{`task ls --filter "$FILTER" --js`, `task ls --filter "$FILTER" --json`},
		{`task list --filter "today & $FILTER" --js`, `task list --filter "today & $FILTER" --json`},
		{`task ls --filter="${FILTER} & today" --js`, `task ls --filter="${FILTER} & today" --json`},
		{"task --for| -- complete --filter Work", "task --force  -- complete --filter Work"},
		{"--dry| -- task add foo", "--dry-run  -- task add foo"},
		{"task list --sort pr| --project --", "task list --sort priority  --project --"},
		{"task list --sort pr| -project --", "task list --sort priority  -project --"},
		{"task list --sort pr| --config --", "task list --sort priority  --config --"},
		{"agent plan demo --out sampleFile --dry", "agent plan demo --out sampleFile --dry"},
		{"--dry-run agent plan demo --out sampleF", "--dry-run agent plan demo --out sampleF"},
		{"--dry-run agent pla", "--dry-run agent pla"},
		{"completion install -- zs| --help", "completion install -- zs --help"},
		{"skill list -- co| --scope local", "skill list -- co --scope local"},
		{"completion uninstall zsh --path sampleF", "completion uninstall zsh --path sampleF"},
		{"completion install zsh --path sampleF", "completion install zsh --path sampleF"},
		{"completion install zs| bash", "completion install zs bash"},
		{"skill list -- co| claude-code", "skill list -- co claude-code"},
		{"skill list co| --scope local", "skill list codex  --scope local"},
		{"completion uninstall --path| zsh", "completion uninstall --path zsh"},
		{"completion uninstall --pa| zsh", "completion uninstall --pa zsh"},
		{"completion install --pa| bash", "completion install --pa bash"},
		{"completion uninstall --pa| sampleFile", "completion uninstall --pa sampleFile"},
		{"completion uninstall --progress-j| bash", "completion uninstall --progress-j bash"},
		{"completion uninstall --pa| ZSH", "completion uninstall --pa ZSH"},
		{`completion uninstall --pa| " Zsh "`, `completion uninstall --pa " Zsh "`},
		{"--dry-run agent run --plan test --out sampleF", "--dry-run agent run --plan test --out sampleF"},
		{"agent run --plan test --out sampleF| -n", "agent run --plan test --out sampleF -n"},
		{"agent run --plan test --out sampleFile --dry", "agent run --plan test --out sampleFile --dry"},
		{"task list --project=Work --pre| today", "task list --project=Work --pre today"},
		{"--dry-run --force agent r| --plan plan.json --out README.md", "--dry-run --force agent r --plan plan.json --out README.md"},
		{"--force agent --dry| -- run --plan plan.json --out README.md", "--force agent --dry -- run --plan plan.json --out README.md"},
		{"--dry-run ag| run --plan foo -out=file", "--dry-run ag run --plan foo -out=file"},
		{"--progre| task add hello", "--progre task add hello"},
		{"task update --progre| 123", "task update --progre 123"},
		{"task --ful| view 123", "task --ful view 123"},
		{"task --pri| -- add foo", "task --pri -- add foo"},
		{"--pri| task add foo", "--pri task add foo"},
		{"task --pri| --json add foo", "task --pri --json add foo"},
		{"agent run --force --instruction --out --dry", "agent run --force --instruction --out --dry-run"},
		{"agent run --force --out=- --dry", "agent run --force --out=- --dry-run"},
		{"agent run --force --out - --dry", "agent run --force --out - --dry-run"},
		{"agent run --force --dry| -- --out", "agent run --force --dry-run  -- --out"},
		{"agent run --force --instruction=--out --dry", "agent run --force --instruction=--out --dry-run"},
		{"--dry-run agent run --plan valid.json --out README.md --for", "--dry-run agent run --plan valid.json --out README.md --for"},
		{"agent run --plan valid.json --out README.md -n --for", "agent run --plan valid.json --out README.md -n --for"},
		{"--dry-run auth logout --prof", "--dry-run auth logout --prof"},
		{"auth logout --conf| -n", "auth logout --conf -n"},
		{"--dry-run profile remove work --prof", "--dry-run profile remove work --prof"},
		{"--dry-run completion uninstall --for", "--dry-run completion uninstall --for"},
		{"--dry-run agent run --plan demo --out=file --conf", "--dry-run agent run --plan demo --out=file --conf"},
		{"task update Buy milk --desc| -", "task update Buy milk --desc -"},
		{"task update Buy milk --desc| -1", "task update Buy milk --desc -1"},
		{"auth logout --profi", "auth logout --profile"},
		{"auth logout --conf", "auth logout --config"},
		{"agent apply --plan valid.json --force --poli", "agent apply --plan valid.json --force --policy"},
		{"agent run --plan valid.json --force --progress-jso", "agent run --plan valid.json --force --progress-jsonl"},
		{"task update hello --descripti", "task update hello --description"},
		{"task move --proje", "task move --project"},
		{"task add --lab", "task add --label"},
		{"task update id:123 --label=Work --clear-l", "task update id:123 --label=Work --clear-l"},
		{"task update id:123 --clear-l| --label=Work", "task update id:123 --clear-l --label=Work"},
		{"task update id:123 --clear-labels --lab", "task update id:123 --clear-labels --lab"},
		{"task update Buy milk --label=Work --lab", "task update Buy milk --label=Work --label"},
		{"task update Buy milk --label=Work --label Home --lab", "task update Buy milk --label=Work --label Home --label"},
		{"agent run --out sampleFile --config=sampleF", "agent run --out sampleFile --config=sampleF"},
		{"task add install --config=sampleF", "task add install --config=sampleFile"},
		{"--config sampleF", "--config sampleFile"},
		{"--config=sampleF", "--config=sampleFile"},
		{"--progress-jsonl=sampleD", "--progress-jsonl=sampleDirectory/"},
		{"task list --so| --json", "task list --so --json"},
		{"task update id:abc --reference| --dry-run", "task update id:abc --reference --dry-run"},
		{"view bad https://app.todoist.com/app/task/123 --json --task-o", "view bad https://app.todoist.com/app/task/123 --json --task-o"},
		{"--json --task-output-version 2 vi| https://app.todoist.com/app/task/123 bad", "--json --task-output-version 2 vi https://app.todoist.com/app/task/123 bad"},
		{"--ids-only task li| 123", "--ids-only task li 123"},
		{"--ids-only project li| 123", "--ids-only project li 123"},
		{"section ad| Name", "section ad Name"},
		{"task update id:abc --ref", "task update id:abc --reference"},
		{"task update id:abc --reference=f", "task update id:abc --reference=false"},
		{"--ids-only reminder li| 123", "--ids-only reminder list  123"},
		{"project arc| Home", "project arc Home"},
		{"project unar| Home", "project unar Home"},
		{"project de| Home", "project de Home"},
		{"label r| Home", "label r Home"},
		{"section del| Home", "section del Home"},
		{"comment dele| 123", "comment dele 123"},
		{"auth logi| work", "auth logi work"},
		{"profile cur| work", "profile cur work"},
		{"agent stat| demo", "agent stat demo"},
		{"completion zs| extra", "completion zs extra"},
		{"project vi| Home Other", "project vi Home Other"},
		{"profile us| work extra", "profile us work extra"},
		{"doct| extra", "doct extra"},
		{"rev| extra", "rev extra"},
		{"project vi| Home", "project view  Home"},
		{"filter dele| Buy milk", "filter delete  Buy milk"},
		{"--ids-only ta| list extra", "--ids-only ta list extra"},
		{"--ids-only re| list extra", "--ids-only reminder  list extra"},
		{"reminder update x --at= --be", "reminder update x --at= --before"},
		{"project move x --visibility= --to-p", "project move x --visibility= --to-personal"},
		{"project move x --to-workspace=' ' --to-p", "project move x --to-workspace=' ' --to-personal"},
		{"ta| unknown", "ta unknown"},
		{"ag| schedule unknown", "ag schedule unknown"},
		{"task ad| --forever", "task ad --forever"},
		{"skill up| codex --keep-modified", "skill up codex --keep-modified"},
		{"project vi| Home --id 123", "project vi Home --id 123"},
		{"notification rea| 123 --all", "notification rea 123 --all"},
		{"agent sch| print extra", "agent sch print extra"},
		{"ag| schedule print extra", "ag schedule print extra"},
		{"ag| schedule print --forever", "ag schedule print --forever"},
		{"ta| add --forever", "ta add --forever"},
		{"task ad| title --content=x", "task ad title --content=x"},
		{"task ad| --priority 2", "task add  --priority 2"},
		{"skill up| codex --backup", "skill update  codex --backup"},
		{"ag| schedule print --cron", "agent  schedule print --cron"},
		{"project vi| --id 123", "project view  --id 123"},
		{"completion unin| powershel --path README.md", "completion unin powershel --path README.md"},
		{"completion unin| -- powershel", "completion unin -- powershel"},
		{"task li| -- --json", "task li -- --json"},
		{"task ad| --priority 1 --priority 2", "task ad --priority 1 --priority 2"},
		{"agent ru| --instruction text --plan file", "agent ru --instruction text --plan file"},
		{"task up| --label=Work --clear-labels", "task up --label=Work --clear-labels"},
		{"task ad| -- --id 123", "task add  -- --id 123"},
		{"task ad| --label a --label b", "task add  --label a --label b"},
		{"completion unin| PWSH", "completion uninstall  PWSH"},
		{"completion unin| - --path README.md", "completion unin - --path README.md"},
		{"task lis| --preset today --project Work", "task lis --preset today --project Work"},
		{"task lis| --sort none --sort-order asc", "task lis --sort none --sort-order asc"},
		{"task lis| --completed=true --label Work", "task lis --completed=true --label Work"},
		{"task lis| --completed=false --label Work", "task list  --completed=false --label Work"},
		{"task lis| --completed --completed=false --label Work", "task list  --completed --completed=false --label Work"},
		{"task lis| --preset= --project Work", "task list  --preset= --project Work"},
		{"task lis| --sort due --sort-order asc", "task list  --sort due --sort-order asc"},
		{"task -- li| --json", "task -- li --json"},
		{"--ids-only to| -- --json", "--ids-only to -- --json"},
		{"up| -- 14 --force", "up -- 14 --force"},
		{"vi| URL1 URL2", "vi URL1 URL2"},
		{"--json --task-output-version 2 vi| -- --json", "--json --task-output-version 2 vi -- --json"},
		{"ta| -- list --json", "ta -- list --json"},
		{"-- task ad| --dry-run", "-- task ad --dry-run"},
		{"task -- ad| --force", "task -- ad --force"},
		{"task -- li| --wide", "task -- list  --wide"},
		{"agent schedule -- pr| --dry-run", "agent schedule -- print  --dry-run"},
		{"--json --task-output-version 2 vi| -- https://app.todoist.com/app/task/123", "--json --task-output-version 2 view  -- https://app.todoist.com/app/task/123"},
		{"ta| --priority 2 add foo", "ta --priority 2 add foo"},
		{"ta| -- list -- --wide", "ta -- list -- --wide"},
		{"ag| schedule --cron print", "ag schedule --cron print"},
		{"ta| -- list -- --json", "ta -- list -- --json"},
		{"ta| -- add -- --forever", "task  -- add -- --forever"},
		{"ta| --json add foo", "task  --json add foo"},
		{"--ids-only task li| --json", "--ids-only task li --json"},
		{"task li| --plain --ndjson", "task li --plain --ndjson"},
		{"--profile work task li| --profile=home", "--profile work task li --profile=home"},
		{"--config=file task li| --config other", "--config=file task li --config other"},
		{"--quiet task li| --verbose", "--quiet task li --verbose"},
		{"-v task li| -q", "-v task li -q"},
		{"agent schedule help pr", "agent schedule help pr"},
		{"agent sch| help print", "agent sch help print"},
		{"agent help schedule pr", "agent help schedule print"},
		{"--json task li| --json", "--json task list  --json"},
		{"--quiet task li| -q", "--quiet task list  -q"},
		{"--json task ad| --content --plain", "--json task add  --content --plain"},
		{"--json --task-output-version 2 task ad| --dry-run", "--json --task-output-version 2 task ad --dry-run"},
		{"task li| --plain --task-output-version=2", "task li --plain --task-output-version=2"},
		{"--ids-only task li| --task-output-version 1", "--ids-only task li --task-output-version 1"},
		{"--ndjson task li| -n --task-output-version 1", "--ndjson task li -n --task-output-version 1"},
		{"--plain --task-output-version 1 task li| --help", "--plain --task-output-version 1 task list  --help"},
		{"--ndjson task li| --task-output-version 2", "--ndjson task list  --task-output-version 2"},
		{"--json --task-output-version 2 aut| help login", "--json --task-output-version 2 auth  help login"},
		{"--json --task-output-version 2 aut| --quiet help login", "--json --task-output-version 2 auth  --quiet help login"},
		{"--json --task-output-version 2 aut| --oauth help login", "--json --task-output-version 2 aut --oauth help login"},
		{"--ids-only aut| help login", "--ids-only aut help login"},
		{"--dry-run completion install --help zs", "--dry-run completion install --help zsh"},
		{"--dry-run completion install --help -h=false zs", "--dry-run completion install --help -h=false zs"},
		{"--dry-run completion install --path --help zs", "--dry-run completion install --path --help zs"},
		{"task lis| --ids-only=true", "task lis --ids-only=true"},
		{"task lis| --dry-run=true", "task lis --dry-run=true"},
		{"task lis| --json=false", "task lis --json=false"},
		{"completion unin| --path", "completion unin --path"},
		{"task lis| --sort", "task lis --sort"},
		{"task lis| --profile", "task lis --profile"},
		{"task lis| --preset today --filter work", "task list  --preset today --filter work"},
		{"task list --preset today --fil", "task list --preset today --filter"},
		{"task lis| --filter ''", "task list  --filter ''"},
		{"task ad| -- --sort", "task add  -- --sort"},
		{"task lis| --sort bogus", "task lis --sort bogus"},
		{"task lis| --completed=bad", "task lis --completed=bad"},
		{"task lis| --sort-order asc", "task lis --sort-order asc"},
		{"task lis| --preset invalid", "task lis --preset invalid"},
		{"task ad| --priority p5", "task ad --priority p5"},
		{"--plain --task-output-version 2 task -- list --he", "--plain --task-output-version 2 task -- list --he"},
		{"--dry-run --json --task-output-version 2 task -- list --he", "--dry-run --json --task-output-version 2 task -- list --he"},
		{"comple| PWSH", "completion  PWSH"},
		{"task lis| --completed=TRUE", "task list  --completed=TRUE"},
		{"task lis| --filter Work --preset invalid", "task list  --filter Work --preset invalid"},
		{"task ad| --priority P2", "task add  --priority P2"},
		{"act| --type bogus", "act --type bogus"},
		{"settings upd| --theme invalid", "settings upd --theme invalid"},
		{"inbox ad| --priority ' 2 '", "inbox ad --priority ' 2 '"},
		{"inbox ad| --priority 5", "inbox ad --priority 5"},
		{"settings upd| --time-format 23", "settings upd --time-format 23"},
		{"settings upd| --reminder-email maybe", "settings upd --reminder-email maybe"},
		{"vi| https://app.todoist.com/app/project/123", "view  https://app.todoist.com/app/project/123"},
		{"inbox ad| --priority +2", "inbox add  --priority +2"},
		{"inbox ad| --priority 0b10", "inbox add  --priority 0b10"},
		{"settings upd| --theme DARK", "settings update  --theme DARK"},
		{"act| --type Task", "activity  --type Task"},
		{"task add --content --dry| foo", "task add --content --dry foo"},
		{"task update --id --dry| foo", "task update --id --dry foo"},
		{"task lis| --limit bogus", "task lis --limit bogus"},
		{"task lis| --timeout later", "task lis --timeout later"},
		{"task lis| --task-output-version 3 --json", "task lis --task-output-version 3 --json"},
		{"task lis| --limit 09", "task lis --limit 09"},
		{"task lis| --limit=0x", "task lis --limit=0x"},
		{"task lis| --timeout=0x2", "task lis --timeout=0x2"},
		{"task lis| --limit 0x10", "task list  --limit 0x10"},
		{"task lis| --timeout +10", "task list  --timeout +10"},
		{"task lis| --limit 1_000", "task list  --limit 1_000"},
		{"task ad| --order 2147483648 Buy", "task ad --order 2147483648 Buy"},
		{"task ad| --order -2147483649 Buy", "task ad --order -2147483649 Buy"},
		{"task ad| --order 0x80000000 Buy", "task ad --order 0x80000000 Buy"},
		{"inbox ad| --duration -1 --duration-unit day Buy", "inbox ad --duration -1 --duration-unit day Buy"},
		{"task ad| --duration 0 --duration-unit minute Buy", "task ad --duration 0 --duration-unit minute Buy"},
		{"task ad| --duration 1 Buy", "task ad --duration 1 Buy"},
		{"task ad| --priority '' Buy", "task ad --priority '' Buy"},
		{"task up| --label ' ' Buy", "task up --label ' ' Buy"},
		{"task lis| --limit 9223372036854775808", "task lis --limit 9223372036854775808"},
		{"task lis| --timeout=9223372036854775808", "task lis --timeout=9223372036854775808"},
		{"task ad| --order -2147483648 Buy", "task add  --order -2147483648 Buy"},
		{"task ad| --order 2147483647 Buy", "task add  --order 2147483647 Buy"},
		{"task ad| --order 0x7fffffff Buy", "task add  --order 0x7fffffff Buy"},
		{"inbox ad| --duration 1 --duration-unit day Buy", "inbox add  --duration 1 --duration-unit day Buy"},
		{"task ad| --content - --description -", "task ad --content - --description -"},
		{"task ad| - --description -", "task ad - --description -"},
		{"task up| 123 --description - --content -", "task up 123 --description - --content -"},
		{"inbox ad| --label '' Buy", "inbox ad --label '' Buy"},
		{"task mov| --id 123 --project ''", "task mov --id 123 --project ''"},
		{"task comp| --filter ' '", "task comp --filter ' '"},
		{"up| 9223372036854775808", "up 9223372036854775808"},
		{"task ad| --content - --description text", "task add  --content - --description text"},
		{"up| 9223372036854775807", "upcoming  9223372036854775807"},
		{"skill uninstall co| --scope local --path /tmp/.claude/skills/todoist-cli", "skill uninstall co --scope local --path /tmp/.claude/skills/todoist-cli"},
		{"skill update --scope local --path=/tmp/.agents/skills/todoist-cli cl", "skill update --scope local --path=/tmp/.agents/skills/todoist-cli cl"},
		{"skill un| codex --scope local --path /tmp/.claude/skills/todoist-cli", "skill un codex --scope local --path /tmp/.claude/skills/todoist-cli"},
		{"agent schedule pr| --weekly 'sat 09:00' --plan - --force", "agent schedule pr --weekly 'sat 09:00' --plan - --force"},
		{"task ad| -- ' '", "task ad -- ' '"},
		{"inbox ad| ''", "inbox ad ''"},
		{"skill uninstall cl| --scope local --path /tmp/.claude/skills/todoist-cli", "skill uninstall claude-code  --scope local --path /tmp/.claude/skills/todoist-cli"},
		{"skill update --scope local --path=/tmp/.agents/skills/todoist-cli co", "skill update --scope local --path=/tmp/.agents/skills/todoist-cli codex"},
		{"agent schedule pr| --weekly 'sat 09:00' --plan test.json --force", "agent schedule print  --weekly 'sat 09:00' --plan test.json --force"},
		{"skill uninstall cl| --scope local --path ~/.claude/skills/todoist-cli", "skill uninstall claude-code  --scope local --path ~/.claude/skills/todoist-cli"},
		{`skill update --scope local --path "$HOME/.agents/skills/todoist-cli" co`, `skill update --scope local --path "$HOME/.agents/skills/todoist-cli" codex`},
		{"skill update --scope local --path '~/.agents/skills/todoist-cli' co", "skill update --scope local --path '~/.agents/skills/todoist-cli' co"},
		{"skill update --scope local --path=~/.agents/skills/todoist-cli co", "skill update --scope local --path=~/.agents/skills/todoist-cli co"},
		{"task delete 123 --task-output-version=2 --json --ye", "task delete 123 --task-output-version=2 --json --ye"},
		{"--ids-only task delete 123 --ye", "--ids-only task delete 123 --ye"},
		{"--json --task-output-version 1 task delete 123 --ye", "--json --task-output-version 1 task delete 123 --ye"},
		{"task delete 123 --ye| --ids-only", "task delete 123 --ye --ids-only"},
		{"task add 'Buy milk p1' --priority 2 --nat", "task add 'Buy milk p1' --priority 2 --nat"},
		{"task update id:123 --content='Buy milk p1' --natural --pri", "task update id:123 --content='Buy milk p1' --natural --pri"},
		{"task add 'Buy milk @Work' --label Home --nat", "task add 'Buy milk @Work' --label Home --nat"},
		{"task add 'Buy milk #Home' --project Work --nat", "task add 'Buy milk #Home' --project Work --nat"},
		{"task add 'Buy milk due:tomorrow' --due-date 2027-01-01 --nat", "task add 'Buy milk due:tomorrow' --due-date 2027-01-01 --nat"},
		{"task ad| 'Buy milk p1' --priority 2 --natural", "task ad 'Buy milk p1' --priority 2 --natural"},
		{"task add 'p1 p2' --nat", "task add 'p1 p2' --nat"},
		{"--ids-only task delete 123 --he", "--ids-only task delete 123 --help"},
		{"task add 'Buy milk @Work @Home' --nat", "task add 'Buy milk @Work @Home' --natural"},
		{"task add --priority 2 --nat| -- Buy milk p1", "task add --priority 2 --nat -- Buy milk p1"},
		{"task add Buy --priority 2 --nat| -- milk p1", "task add Buy --priority 2 --nat -- milk p1"},
		{"task ad| --natural --priority 2 -- Buy milk p1", "task ad --natural --priority 2 -- Buy milk p1"},
		{"task vi| 123 --sort due", "task vi 123 --sort due"},
		{"task add 'p1 * * Buy' --natural --ref", "task add 'p1 * * Buy' --natural --ref"},
		{"task add '* * Buy' --reference=f", "task add '* * Buy' --reference=f"},
		{"task add 'p1 * * Buy' --reference=false --nat", "task add 'p1 * * Buy' --reference=false --nat"},
		{"task ad| 'p1 * * Buy' --natural --reference", "task ad 'p1 * * Buy' --natural --reference"},
		{"completion unin| --path=", "completion unin --path="},
		{"completion ins| --path ''", "completion ins --path ''"},
		{"stats go| --daily nope", "stats go --daily nope"},
		{"stats go| --weekly 9223372036854775808", "stats go --weekly 9223372036854775808"},
		{"settings upd| --auto-reminder -1", "settings upd --auto-reminder -1"},
		{"stats go| --weekly +010", "stats goals  --weekly +010"},
		{"settings upd| --auto-reminder 0", "settings update  --auto-reminder 0"},
		{"completion uninstall --path= zs", "completion uninstall --path= zs"},
		{"completion install --path '' zs", "completion install --path '' zs"},
		{"completion uninstall zs| --path=", "completion uninstall zs --path="},
		{"ad| Buy --section Home", "ad Buy --section Home"},
		{"ad| Buy --section Home --strict=false", "ad Buy --section Home --strict=false"},
		{"task ad| --parent 'foo bar' Buy", "task ad --parent 'foo bar' Buy"},
		{"task ad| --parent id: Buy", "task ad --parent id: Buy"},
		{"agent schedule pr| --weekly nope --plan foo --force", "agent schedule pr --weekly nope --plan foo --force"},
		{"agent schedule pr| --weekly 'Sun 24:00' --plan foo --force", "agent schedule pr --weekly 'Sun 24:00' --plan foo --force"},
		{"agent pla| summarize --context-completed -1d", "agent pla summarize --context-completed -1d"},
		{"ad| Buy --section Home --strict", "add  Buy --section Home --strict"},
		{"task ad| --parent https://app.todoist.com/app/task/123 Buy", "task add  --parent https://app.todoist.com/app/task/123 Buy"},
		{"agent schedule pr| --weekly 'Thurs 9:05' --plan foo --force", "agent schedule print  --weekly 'Thurs 9:05' --plan foo --force"},
		{"agent pla| summarize --context-completed 7D", "agent plan  summarize --context-completed 7D"},
		{"task mov| 123 --parent 'two words'", "task mov 123 --parent 'two words'"},
		{"task ad| Buy --parent https://app.todoist.com/app/project/123", "task ad Buy --parent https://app.todoist.com/app/project/123"},
		{"task mov| 123 --parent https://app.todoist.com/app/%6cabel/123", "task mov 123 --parent https://app.todoist.com/app/%6cabel/123"},
		{"task ad| Buy --parent https://app.todoist.com/app/task/two%20words", "task ad Buy --parent https://app.todoist.com/app/task/two%20words"},
		{"completion uninstall zs| --path one --path two", "completion uninstall zs --path one --path two"},
		{"completion install --path one zs| --path two", "completion install --path one zs --path two"},
		{"skill uninstall co| --backup", "skill uninstall co --backup"},
		{"skill update co| --scope bad", "skill update co --scope bad"},
		{"skill update co| --backup=bad", "skill update co --backup=bad"},
		{"task mov| 123 --parent https://app.todoist.com/app/task/Buy%20milk-456", "task move  123 --parent https://app.todoist.com/app/task/Buy%20milk-456"},
		{"completion install zs| --force --path newfile", "completion install zsh  --force --path newfile"},
		{"skill update co| --backup", "skill update codex  --backup"},
		{"task ad| '' ''", "task ad '' ''"},
		{"inbox ad| '' ' '", "inbox ad '' ' '"},
		{"ad| '' ''", "ad '' ''"},
		{"ad| Buy --project 123", "ad Buy --project 123"},
		{"ad| Buy --project ID:abc", "ad Buy --project ID:abc"},
		{"ad| Buy --project '#Work' --strict", "ad Buy --project '#Work' --strict"},
		{"ad| Buy --label @Home --strict", "ad Buy --label @Home --strict"},
		{"ad| Buy --due due:today --strict", "ad Buy --due due:today --strict"},
		{"add Buy --label @Home --str", "add Buy --label @Home --str"},
		{"add Buy --project '#Work' --str", "add Buy --project '#Work' --str"},
		{"add Buy --due=DUE:today --str", "add Buy --due=DUE:today --str"},
		{"ad| Buy --project 123 --strict", "add  Buy --project 123 --strict"},
		{"add Buy --project id:abc --str", "add Buy --project id:abc --strict"},
		{"task ad| '' Buy", "task add  '' Buy"},
		{"add Buy --project '   ' --str", "add Buy --project '   ' --str"},
		{"add Buy --label '   ' --str", "add Buy --label '   ' --str"},
		{"add Buy --due '   ' --str", "add Buy --due '   ' --str"},
		{"add Buy --section '   ' --str", "add Buy --section '   ' --str"},
		{"ad| Buy --strict --project '  '", "ad Buy --strict --project '  '"},
		{"task ad| Buy --label ' ' --label Home", "task ad Buy --label ' ' --label Home"},
		{"comp| --since today --until '00000001 days ago'", "comp --since today --until '00000001 days ago'"},
		{"task ad| Buy --label= --label Home", "task add  Buy --label= --label Home"},
		{"task up| 1 --label= --label Home", "task update  1 --label= --label Home"},
		{"comp| --since today --until '00000000 weeks ago'", "completed  --since today --until '00000000 weeks ago'"},
		{"project dele| --id=", "project dele --id="},
		{"label dele| --id=", "label dele --id="},
		{"task dele| --id= --yes", "task dele --id= --yes"},
		{"project dele| --id https://app.todoist.com/app/task/123", "project dele --id https://app.todoist.com/app/task/123"},
		{"task up| --id 'two words' --description hello", "task up --id 'two words' --description hello"},
		{"task vie| --id 'two words'", "task vie --id 'two words'"},
		{"task dele| --id https://app.todoist.com/app/project/123 --yes", "task dele --id https://app.todoist.com/app/project/123 --yes"},
		{"label dele| --id https://app.todoist.com/app/filter/123", "label dele --id https://app.todoist.com/app/filter/123"},
		{"filter dele| --id https://app.todoist.com/app/label/123", "filter dele --id https://app.todoist.com/app/label/123"},
		{"project dele| --id https://app.todoist.com/app/project/123", "project delete  --id https://app.todoist.com/app/project/123"},
		{"project vie| --id 'two words'", "project view  --id 'two words'"},
		{"task up| --id https://app.todoist.com/app/task/123 --description hello", "task update  --id https://app.todoist.com/app/task/123 --description hello"},
		{"task compl| --id 'Buy milk'", "task compl --id 'Buy milk'"},
		{"task mov| --id 'Buy milk' --project Home", "task mov --id 'Buy milk' --project Home"},
		{"skill unin| codex --scope global --path=", "skill unin codex --scope global --path="},
		{"skill ins| codex --scope global --path ''", "skill ins codex --scope global --path ''"},
		{"skill upd| codex --scope local --path=", "skill upd codex --scope local --path="},
		{"task compl| Buy milk", "task complete  Buy milk"},
		{"task mov| Buy milk --project Home", "task move  Buy milk --project Home"},
		{"reminder upd| --id id: --at=2026-01-01", "reminder upd --id id: --at=2026-01-01"},
		{"reminder del| id: --yes", "reminder del id: --yes"},
		{"reminder upd| 123 --at=bad", "reminder upd 123 --at=bad"},
		{"reminder upd| 123 --before=bad", "reminder upd 123 --before=bad"},
		{"reminder ad| 123 --before 0s", "reminder ad 123 --before 0s"},
		{"reminder ad| 123 --at 2025-02-29", "reminder ad 123 --at 2025-02-29"},
		{"reminder upd| 123 --before 9223372036854775807m1s", "reminder upd 123 --before 9223372036854775807m1s"},
		{"reminder upd| 123 --at '2024-02-29 12:31'", "reminder update  123 --at '2024-02-29 12:31'"},
		{"reminder upd| 123 --at 2024-02-29T12:32:00Z", "reminder update  123 --at 2024-02-29T12:32:00Z"},
		{"reminder upd| 123 --before '1 hour 5 mins 10s'", "reminder update  123 --before '1 hour 5 mins 10s'"},
		{"reminder upd| 123 --before 45", "reminder update  123 --before 45"},
		{"reminder upd| 123 --before 1s", "reminder update  123 --before 1s"},
		{`skill ins| codex --scope local --path "$PWD/.agents/skills/todoist-cli"`, `skill install  codex --scope local --path "$PWD/.agents/skills/todoist-cli"`},
		{`skill ins| claude-code --scope local --path "${PWD}/.claude/skills/todoist-cli"`, `skill install  claude-code --scope local --path "${PWD}/.claude/skills/todoist-cli"`},
		{`skill ins| codex --scope local --path $PWD/.agents/skills/todoist-cli`, `skill install  codex --scope local --path $PWD/.agents/skills/todoist-cli`},
		{`skill ins| claude-code --scope local --path ${PWD}/.claude/skills/todoist-cli`, `skill install  claude-code --scope local --path ${PWD}/.claude/skills/todoist-cli`},
		{"task dele| https://app.todoist.com/app/project/123 --yes", "task dele https://app.todoist.com/app/project/123 --yes"},
		{"task dele| '' --yes", "task dele '' --yes"},
		{"task mov| '' '' --project Home", "task mov '' '' --project Home"},
		{"reminder ad| --task '' --before 30m", "reminder ad --task '' --before 30m"},
		{"reminder ad| --task https://app.todoist.com/app/project/123 --before 30m", "reminder ad --task https://app.todoist.com/app/project/123 --before 30m"},
		{"reminder lis| https://app.todoist.com/app/filter/123", "reminder lis https://app.todoist.com/app/filter/123"},
		{"project vie| https://app.todoist.com/app/task/123", "project vie https://app.todoist.com/app/task/123"},
		{"task dele| Buy milk --yes", "task delete  Buy milk --yes"},
		{"reminder ad| --task 'Buy milk' --before 30m", "reminder add  --task 'Buy milk' --before 30m"},
		{"reminder lis| https://app.todoist.com/app/task/123", "reminder list  https://app.todoist.com/app/task/123"},
		{"comment up| --id 123 --content=", "comment up --id 123 --content="},
		{"comment ad| --task 123 --content ' '", "comment ad --task 123 --content ' '"},
		{"notification vi| --id id:", "notification vi --id id:"},
		{"notification vi| ' '", "notification vi ' '"},
		{"notification rea| ID:", "notification rea ID:"},
		{"notification rej| --id ' ID: '", "notification rej --id ' ID: '"},
		{"filter ad| --name Work --query=", "filter ad --name Work --query="},
		{"filter ad| --name= --query today", "filter ad --name= --query today"},
		{"label ad| --name=", "label ad --name="},
		{"project cre| --name=", "project cre --name="},
		{"section up| --id 123 --name ' '", "section up --id 123 --name ' '"},
		{"section ad| --name Todo --project=", "section ad --name Todo --project="},
		{"notification vi| --id id:123", "notification view  --id id:123"},
		{"comment up| --id 123 --content hello", "comment update  --id 123 --content hello"},
		{"profile us| ' '", "profile us ' '"},
		{"profile rem| ''", "profile rem ''"},
		{"agent run --out sampleFile --plan sampleF", "agent run --out sampleFile --plan sampleF"},
		{"agent run --plan sampleF| --out sampleFile", "agent run --plan sampleF --out sampleFile"},
		{"agent run --plan=sampleF| --progress-jsonl=sampleFile", "agent run --plan=sampleF --progress-jsonl=sampleFile"},
		{"agent run --progress-jsonl sampleFile --plan sampleF", "agent run --progress-jsonl sampleFile --plan sampleF"},
		{"agent apply --plan sampleF| --progress-jsonl ./sampleFile", "agent apply --plan sampleF --progress-jsonl ./sampleFile"},
		{"skill list --path= co", "skill list --path= codex"},
		{"skill list --scope= co", "skill list --scope= codex"},
		{"skill list co| --scope=", "skill list codex  --scope="},
		{"agent run --plan sampleF", "agent run --plan sampleFile"},
		{"agent run --out - --plan sampleF", "agent run --out - --plan sampleFile"},
		{"agent run --progress-jsonl --plan sampleF", "agent run --progress-jsonl --plan sampleFile"},
		{"agent run --progress-jsonl --out sampleFile --plan sampleF", "agent run --progress-jsonl --out sampleFile --plan sampleF"},
		{"rev| --out -", "rev --out -"},
		{"rev| --filter ''", "rev --filter ''"},
		{"agent apply --force --plan - --progress-jsonl plan.json --dry| <&3", "agent apply --force --plan - --progress-jsonl plan.json --dry <&3"},
		{"--config $HOME/x rev| --filter today", "--config $HOME/x review  --filter today"},
		{"--config $HOME/x tod", "--config $HOME/x today"},
		{"agent apply --force --plan - --progress-jsonl plan.json --he| < plan.json", "agent apply --force --plan - --progress-jsonl plan.json --help  < plan.json"},
		{"task complete --filter today --force --for", "task complete --filter today --force --for"},
		{"task complete --filter today -f --for", "task complete --filter today -f --for"},
		{"task complete --filter today --for| --force", "task complete --filter today --for --force"},
		{"task complete --filter today --for| --force=false", "task complete --filter today --for --force=false"},
		{"agent apply --force --plan plan.json --progr| &>foo", "agent apply --force --plan plan.json --progr &>foo"},
		{"task list --pl| >out", "task list --plain  >out"},
		{"task list --prof| >out", "task list --profile  >out"},
		{"agent apply --force --plan ~/plan.json --dry| >~/'plan.json'", "agent apply --force --plan ~/plan.json --dry >~/'plan.json'"},
		{`--profile "$USER" task lis`, `--profile "$USER" task list`},
		{`task lis| --filter "$USER"`, `task list  --filter "$USER"`},
		{`task del| --id "$USER"`, `task del --id "$USER"`},
		{`project lis| --profile "$USER"`, `project list  --profile "$USER"`},
		{`--config config.json --progress-jsonl config.json task -- list --he`, `--config config.json --progress-jsonl config.json task -- list --he`},
		{`--config config.json --progress-jsonl config.json -- task list --he`, `--config config.json --progress-jsonl config.json -- task list --he`},
		{`ta| list --filter "$FILTER"`, `task  list --filter "$FILTER"`},
		{`ta| delete --id "$FILTER"`, `ta delete --id "$FILTER"`},
		{`task list "$opts" --js| >work.json`, `task list "$opts" --js >work.json`},
		{`task list --filter "$FILTER" --js| >out.json`, `task list --filter "$FILTER" --json  >out.json`},
		{`tas| --profile "$USER"`, `task  --profile "$USER"`},
		{`inbo| --profile "$USER"`, `inbox  --profile "$USER"`},
		{`sch| --profile "$USER"`, `schema  --profile "$USER"`},
		{`profile lis| --profile "$USER"`, `profile list  --profile "$USER"`},
		{`agent sta| --profile "$USER"`, `agent status  --profile "$USER"`},
		{`task dele| --profile "$USER"`, `task dele --profile "$USER"`},
		{`profile rem| --profile "$USER"`, `profile rem --profile "$USER"`},
		{`--profile "$USER" stat`, `--profile "$USER" stats`},
		{`--profile "$USER" agent schedule pr`, `--profile "$USER" agent schedule print`},
		{`--profile "$USER" agent sch`, `--profile "$USER" agent schedule`},
		{`--profile "$USER" stats go`, `--profile "$USER" stats go`},
		{`--profile "$USER" stats vac`, `--profile "$USER" stats vac`},
		{`agent run --plan foo --on-error bogus --for`, `agent run --plan foo --on-error bogus --for`},
		{`agent apply --plan foo --on-error=bad --confir`, `agent apply --plan foo --on-error=bad --confir`},
		{`agent run --plan foo --plan-version nope --for`, `agent run --plan foo --plan-version nope --for`},
		{`agent apply --plan foo --plan-version 9223372036854775808 --for`, `agent apply --plan foo --plan-version 9223372036854775808 --for`},
		{`agent schedule print --plan foo --plan-version=nope --for`, `agent schedule print --plan foo --plan-version=nope --for`},
		{`agent run --context-completed invalid --for`, `agent run --context-completed invalid --for`},
		{`agent run --for| --plan foo --on-error bogus`, `agent run --for --plan foo --on-error bogus`},
		{`agent run --plan foo --on-error continue --plan-version 1 --for`, `agent run --plan foo --on-error continue --plan-version 1 --force`},
		{"agent run --plan foo --instruction demo --confir", "agent run --plan foo --instruction demo --confir"},
		{"agent run --plan foo --plan foo --confir", "agent run --plan foo --plan foo --confir"},
		{"agent run --plan foo --on-error continue --confir", "agent run --plan foo --on-error continue --confirm"},
		{`--force agent sch| -- print --weekly "sat 09:00" --plan plan.json >plan.json`, `--force agent sch -- print --weekly "sat 09:00" --plan plan.json >plan.json`},
		{`agent sch| -- print --weekly "sat 09:00" --plan=plan.json --progress-jsonl plan.json`, `agent sch -- print --weekly "sat 09:00" --plan=plan.json --progress-jsonl plan.json`},
		{`rev| < README.md`, `rev < README.md`},
		{`rev| 0<README.md`, `rev 0<README.md`},
		{`compl| --all-projects`, `completed  --all-projects`},
		{`completed --all-projects --js`, `completed --all-projects --json`},
		{`rev| 3<README.md`, `review  3<README.md`},
		{`agent sch| -- print --weekly "sat 09:00" --plan plan.json >out`, `agent schedule  -- print --weekly "sat 09:00" --plan plan.json >out`},
		{"completion zs| > README.md", "completion zs > README.md"},
		{"completion ba| >|README.md", "completion ba >|README.md"},
		{"completion fi| 1>sampleFile", "completion fi 1>sampleFile"},
		{"review --dry| < README.md", "review --dry < README.md"},
		{"review --fil| 0<README.md", "review --fil 0<README.md"},
		{"completion zs| >>README.md", "completion zsh  >>README.md"},
		{"review --he| < README.md", "review --help  < README.md"},
		{`completion un| > "${fpath[1]}/_todoist"`, `completion un > "${fpath[1]}/_todoist"`},
		{`completion ins| > "${fpath[1]}/_todoist"`, `completion ins > "${fpath[1]}/_todoist"`},
		{`completion ba| > "${fpath[1]}/_todoist"`, `completion ba > "${fpath[1]}/_todoist"`},
		{`completion zs| 2> "${fpath[1]}/_todoist"`, `completion zs 2> "${fpath[1]}/_todoist"`},
		{`completion zs| &> "${fpath[1]}/_todoist"`, `completion zs &> "${fpath[1]}/_todoist"`},
		{`completion zs| --help > "${fpath[1]}/_todoist"`, `completion zs --help > "${fpath[1]}/_todoist"`},
		{`--dry-run rev| && cat <README.md`, `--dry-run review  && cat <README.md`},
		{`task list --js| ; echo ok >README.md`, `task list --json  ; echo ok >README.md`},
		{`completion --he| > "${fpath[1]}/_todoist"`, `completion --he > "${fpath[1]}/_todoist"`},
		{`completion --vers| > "${fpath[1]}/_todoist"`, `completion --vers > "${fpath[1]}/_todoist"`},
		{`completion --js| > "${fpath[1]}/_todoist"`, `completion --js > "${fpath[1]}/_todoist"`},
		{`completion --progr| > "${fpath[1]}/_todoist"`, `completion --progr > "${fpath[1]}/_todoist"`},
		{"project delete --id 123 Home --for", "project delete --id 123 Home --for"},
		{"section delete --id 123 Home --for", "section delete --id 123 Home --for"},
		{"label delete --id 123 Home --for", "label delete --id 123 Home --for"},
		{"comment delete --id 123 Home --for", "comment delete --id 123 Home --for"},
		{"project delete --id 123 --for| -- extra", "project delete --id 123 --for -- extra"},
		{"project archive --id 123 Extra --for", "project archive --id 123 Extra --for"},
		{"review --force --dry", "review --force --dry"},
		{"--no-input review --fil", "--no-input review --fil"},
		{"review --fil| --no-input", "review --fil --no-input"},
		{"-f review --fil", "-f review --fil"},
		{"review --force --he", "review --force --help"},
		{"--no-input review --he", "--no-input review --help"},
		{"project delete --id 123 --for", "project delete --id 123 --force"},
		{"task list --label=home --compl", "task list --label=home --compl"},
		{"task list --id 123 --sin", "task list --id 123 --sin"},
		{"task list --preset today --unt", "task list --preset today --unt"},
		{"task list --until today --pre", "task list --until today --preset"},
		{"task list --completed-by due --id", "task list --completed-by due --id"},
		{"comment list --task 123 --proj", "comment list --task 123 --proj"},
		{"comment list --project Home --tas", "comment list --project Home --tas"},
		{"comment add --task 123 --proj", "comment add --task 123 --proj"},
		{"comment add --project Home --tas", "comment add --project Home --tas"},
		{"task add 'literal $(date)' --pri", "task add 'literal $(date)' --priority"},
		{"task list --id=123 --compl", "task list --id=123 --compl"},
		{"task add --pri| <d.txt >log", "task add --priority  <d.txt >log"},
		{`task --profile work list --filter "$FILTER" --js`, `task --profile work list --filter "$FILTER" --json`},
		{`--profile work task list --filter "$FILTER" --js`, `--profile work task list --filter "$FILTER" --json`},
		{`task list --profile work --filter "$FILTER" --js`, `task list --profile work --filter "$FILTER" --json`},
		{`completion zs| > "${fpath[1]}/_todoist"`, `completion zsh  > "${fpath[1]}/_todoist"`},
		{`completion ba| > /usr/local/etc/bash_completion.d/todoist`, `completion bash  > /usr/local/etc/bash_completion.d/todoist`},
		{`completion fi| > ~/.config/fish/completions/todoist.fish`, `completion fish  > ~/.config/fish/completions/todoist.fish`},
		{`completion po| > ~/.local/share/todoist/completions/todoist.ps1`, `completion powershell  > ~/.local/share/todoist/completions/todoist.ps1`},
		{"agent apply --force --plan - --dry| <plan.json >plan.json", "agent apply --force --plan - --dry <plan.json >plan.json"},
		{"agent apply --force --plan plan.json --dry| 2>/dev/null", "agent apply --force --plan plan.json --dry-run  2>/dev/null"},
		{"agent apply --force --plan plan.json --dry| >plan.json", "agent apply --force --plan plan.json --dry >plan.json"},
		{"agent apply --force --plan plan.json --dry| 2>plan.json", "agent apply --force --plan plan.json --dry 2>plan.json"},
		{"agent ap| --force --plan plan.json >plan.json", "agent ap --force --plan plan.json >plan.json"},
		{"agent run --plan=plan.json --for| &>plan.json", "agent run --plan=plan.json --for &>plan.json"},
		{"agent apply --force --plan sampleFile --dry| >sampleDirectory/linked.json", "agent apply --force --plan sampleFile --dry >sampleDirectory/linked.json"},
		{"agent apply --force --plan plan.json --dry| >./plan.json", "agent apply --force --plan plan.json --dry >./plan.json"},
		{"agent apply --force --plan plan.json --dry| >out.json", "agent apply --force --plan plan.json --dry-run  >out.json"},
		{"agent apply --force --plan plan.json --dry| 2>&1", "agent apply --force --plan plan.json --dry-run  2>&1"},
		{"agent apply --force --dry-run --plan plan.json --progr| 2>>plan.json", "agent apply --force --dry-run --plan plan.json --progr 2>>plan.json"},
		{"agent apply --dry-run --force --plan READ| >README.md", "agent apply --dry-run --force --plan READ >README.md"},
		{"agent run --plan=READ| >>README.md", "agent run --plan=READ >>README.md"},
		{"agent apply --force --dry-run --plan plan.json --pro| 2>>plan.json", "agent apply --force --dry-run --plan plan.json --pro 2>>plan.json"},
		{"task complete Groceris --f", "task complete Groceris --f"},
		{"task complete --filter today --f", "task complete --filter today --f"},
		{"task complete Groceris --fu", "task complete Groceris --fuzzy"},
		{"agent apply --force --plan plan.json --progress-jsonl=- --dry| 2>>plan.json", "agent apply --force --plan plan.json --progress-jsonl=- --dry 2>>plan.json"},
		{"agent apply --force --plan plan.json --progress-jsonl --dry| 2>>plan.json", "agent apply --force --plan plan.json --progress-jsonl --dry 2>>plan.json"},
		{"agent run --force --plan plan.json --progress-jsonl --dry| &>>plan.json", "agent run --force --plan plan.json --progress-jsonl --dry &>>plan.json"},
		{"agent apply --force --plan plan.json --progress-jsonl=- 2>>plan.json --dry", "agent apply --force --plan plan.json --progress-jsonl=- 2>>plan.json --dry"},
		{"task complete --filter today --force --forev", "task complete --filter today --force --forever"},
		{"task complete --filter today --forever --forc", "task complete --filter today --forever --force"},
		{"agent apply --force --plan - --progress-jsonl plan.json --dry| < plan.json", "agent apply --force --plan - --progress-jsonl plan.json --dry < plan.json"},
		{"agent run --plan=- --progress-jsonl=plan.json --for| 0<plan.json", "agent run --plan=- --progress-jsonl=plan.json --for 0<plan.json"},
		{"--progress-jsonl log.json agent ap| --plan - < log.json", "--progress-jsonl log.json agent ap --plan - < log.json"},
		{"agent apply --force --plan - < plan.json --progress-jsonl plan.json --dry", "agent apply --force --plan - < plan.json --progress-jsonl plan.json --dry"},
		{"--config last_plan.json rev| --filter today", "--config last_plan.json rev --filter today"},
		{"rev| --config agent_replay.json --filter today", "rev --config agent_replay.json --filter today"},
		{"--config xdg/config.json rev| --filter today", "--config xdg/config.json rev --filter today"},
		{"--config last_plan.json review --fil", "--config last_plan.json review --fil"},
		{"agent apply --force --plan - --progress-jsonl=- --dry| < plan.json", "agent apply --force --plan - --progress-jsonl=- --dry-run  < plan.json"},
		{"--config last_plan.json --dry-run rev| --filter today", "--config last_plan.json --dry-run review  --filter today"},
		{"--config last_plan.json review --dry", "--config last_plan.json review --dry-run"},
		{"--config last_plan.json tod", "--config last_plan.json today"},
		{"rev| --filter today --out plan.json", "review  --filter today --out plan.json"},
		{"completion uninstall --path README.md --he| --help=false", "completion uninstall --path README.md --he --help=false"},
		{"completion uninstall --path README.md --he| -h=0", "completion uninstall --path README.md --he -h=0"},
		{"agent -- schedule print --dry| --dry-run=false", "agent -- schedule print --dry --dry-run=false"},
		{"task update 123 --reference=f| --reference=true", "task update 123 --reference=f --reference=true"},
		{"task add Buy --nat| --natural=false", "task add Buy --nat --natural=false"},
		{"task delete 123 --ye| -yes=F", "task delete 123 --ye -yes=F"},
		{"completion uninstall --path README.md --help=false --he", "completion uninstall --path README.md --help=false --help"},
		{"task add Buy --he| --content --help=false", "task add Buy --help  --content --help=false"},
		{"agent schedule -- print --weekly 'sat 09:00' --force --plan demo --dry| --dry-run=false", "agent schedule -- print --weekly 'sat 09:00' --force --plan demo --dry --dry-run=false"},
		{"agent schedule -- print --he| --help=false", "agent schedule -- print --he --help=false"},
		{"task add Buy --nat| -- --natural=false", "task add Buy --natural  -- --natural=false"},
		{"agent ap| --force --plan plan.json --progress-jsonl=plan.json --dry-run", "agent ap --force --plan plan.json --progress-jsonl=plan.json --dry-run"},
		{"agent apply --force --plan plan.json --progress-jsonl ./plan.json --dry", "agent apply --force --plan plan.json --progress-jsonl ./plan.json --dry"},
		{"agent run --force --progress-jsonl=sampleFile --dry| --plan=./sampleFile", "agent run --force --progress-jsonl=sampleFile --dry --plan=./sampleFile"},
		{"agent ru| --force --out ./plan.json --plan plan.json", "agent ru --force --out ./plan.json --plan plan.json"},
		{"agent ap| --force --plan plan.json --progress-jsonl=events.json --dry-run", "agent apply  --force --plan plan.json --progress-jsonl=events.json --dry-run"},
		{"agent run --plan plan.json --policy ./policy.json --out policy.json --for", "agent run --plan plan.json --policy ./policy.json --out policy.json --for"},
		{"agent run --plan input.json --out result.json --progress-jsonl ./result.json --for", "agent run --plan input.json --out result.json --progress-jsonl ./result.json --for"},
		{"agent run --config config.json --out ./config.json --for", "agent run --config config.json --out ./config.json --for"},
		{"agent run --progress-jsonl=./result.json --out result.json --for", "agent run --progress-jsonl=./result.json --out result.json --for"},
		{"task add --content --plan=x --description --out=x --dry", "task add --content --plan=x --description --out=x --dry-run"},
		{"task add --dry| -- --plan=x --out=x", "task add --dry-run  -- --plan=x --out=x"},
		{"agent run --plan input.json --out result.json --progress-jsonl events.json --for", "agent run --plan input.json --out result.json --progress-jsonl events.json --force"},
		{"--config config.json completion unin| zsh --path config.json", "--config config.json completion unin zsh --path config.json"},
		{"completion ins| bash --path ./config.json --config config.json", "completion ins bash --path ./config.json --config config.json"},
		{"completion uninstall zsh --path sampleFile --config=sampleF", "completion uninstall zsh --path sampleFile --config=sampleF"},
		{"agent run --plan input.json --config config.json --out agent_policy.json --for", "agent run --plan input.json --config config.json --out agent_policy.json --for"},
		{"agent run --policy - --config=config.json --out=credentials.json --for", "agent run --policy - --config=config.json --out=credentials.json --for"},
		{"--config - completion unin| zsh --path -", "--config - completion unin zsh --path -"},
		{"agent run --policy - --plan input.json --progress-jsonl=./- --for", "agent run --policy - --plan input.json --progress-jsonl=./- --for"},
		{"agent run --out .todoist.json --for", "agent run --out .todoist.json --for"},
		{"agent run --config demo/config.json --out demo/last_plan.json --for", "agent run --config demo/config.json --out demo/last_plan.json --for"},
		{"--config config.json completion unin| zsh --path script.zsh", "--config config.json completion uninstall  zsh --path script.zsh"},
		{`completion unin| zsh --path "$TODOIST_CONFIG"`, `completion unin zsh --path "$TODOIST_CONFIG"`},
		{`completion ins| bash --path=${TODOIST_CONFIG}`, `completion ins bash --path=${TODOIST_CONFIG}`},
		{`--config sampleDirectory/linked.json completion unin| zsh --path sampleDirectory/credentials.json`, `--config sampleDirectory/linked.json completion unin zsh --path sampleDirectory/credentials.json`},
		{`--config config.json completion unin| zsh --path .credential-transaction.json`, `--config config.json completion unin zsh --path .credential-transaction.json`},
		{`--config config.json completion ins| zsh --path .credentials.lock`, `--config config.json completion ins zsh --path .credentials.lock`},
		{`agent run --config config.json --out .credential-transaction.json --for`, `agent run --config config.json --out .credential-transaction.json --for`},
		{`completion unin| zsh --path "${TODOIST_CONFIG:?Use the original config}"`, `completion unin zsh --path "${TODOIST_CONFIG:?Use the original config}"`},
		{`completion ins| bash --path "$custom_path"`, `completion ins bash --path "$custom_path"`},
		{"--config docs/config.json completion unin| zsh --path docs/con*.json", "--config docs/config.json completion unin zsh --path docs/con*.json"},
		{"--config ~/.zfunc/_todoist completion install ba", "--config ~/.zfunc/_todoist completion install bash"},
		{"--config ~/.zfunc/_todoist completion install zs", "--config ~/.zfunc/_todoist completion install zs"},
		{"--config ~/.zfunc/_todoist completion unin| zsh", "--config ~/.zfunc/_todoist completion unin zsh"},
		{"--config ~/.config/fish/completions/todoist.fish completion ins| fish", "--config ~/.config/fish/completions/todoist.fish completion ins fish"},
		{"--config ~/.local/share/bash-completion/completions/todoist completion unin|", "--config ~/.local/share/bash-completion/completions/todoist completion unin"},
		{"--config ~/.local/share/todoist/completions/todoist.ps1 comp| uninstall powershell", "--config ~/.local/share/todoist/completions/todoist.ps1 comp uninstall powershell"},
		{"agent run --plan valid.json --out result?.json --for", "agent run --plan valid.json --out result?.json --for"},
		{`completion unin| zsh --path "$TODOIST_CONFIG" --config ~/.zfunc/_todoist`, `completion unin zsh --path "$TODOIST_CONFIG" --config ~/.zfunc/_todoist`},
		{`completion ins| bash --path "$XDG_DATA_HOME/file"`, `completion ins bash --path "$XDG_DATA_HOME/file"`},
		{`completion unin| fish --path "${XDG_CONFIG_HOME}/file"`, `completion unin fish --path "${XDG_CONFIG_HOME}/file"`},
		{"--config last_plan.json agent pla| demo", "--config last_plan.json agent pla demo"},
		{"--config last_plan.json ag| plan demo", "--config last_plan.json ag plan demo"},
		{"--config agent_replay.json agent ap| --plan input.json --force", "--config agent_replay.json agent ap --plan input.json --force"},
		{"agent run --config demo/config.json --policy demo/last_plan.json --for", "agent run --config demo/config.json --policy demo/last_plan.json --for"},
		{"completion unin| zsh --path sampleFile", "completion unin zsh --path sampleFile"},
		{"completion ins| bash --path sampleFile", "completion ins bash --path sampleFile"},
		{"agent run --plan valid.json --out sampleFile --for", "agent run --plan valid.json --out sampleFile --for"},
		{"completion uninstall zs| --path sampleDirectory", "completion uninstall zs --path sampleDirectory"},
		{"--config config.json agent apply --plan last_plan.json --dry-run --force --on-error c", "--config config.json agent apply --plan last_plan.json --dry-run --force --on-error continue"},
		{"--config config.json agent run --plan last_plan.json -n --force --on-error c", "--config config.json agent run --plan last_plan.json -n --force --on-error continue"},
		{"ski| install codex --scope local --path $PWD/.agents/skills/todoist-cli", "skill  install codex --scope local --path $PWD/.agents/skills/todoist-cli"},
		{"comp| uninstall zsh --path sampleFile", "comp uninstall zsh --path sampleFile"},
		{"--config config.json agent apply --plan last_plan.json --force --dry", "--config config.json agent apply --plan last_plan.json --force --dry-run"},
		{"--config config.json agent run --plan last_plan.json --force --dry| --out export.json", "--config config.json agent run --plan last_plan.json --force --dry --out export.json"},
		{"--config config.json rev| --filter today --out CREDENTIALS.JSON", "--config config.json rev --filter today --out CREDENTIALS.JSON"},
		{"--config config.json agent ap| --plan input.json --progress-jsonl=AGENT_REPLAY.JSON", "--config config.json agent ap --plan input.json --progress-jsonl=AGENT_REPLAY.JSON"},
		{"rev| --out .Todoist.json", "rev --out .Todoist.json"},
		{"agent ap| --plan=~/plan.json --progress-jsonl ./~/plan.json --dry-run", "agent ap --plan=~/plan.json --progress-jsonl ./~/plan.json --dry-run"},
		{"agent ap| --plan '~/plan.json' --progress-jsonl ./~/plan.json --dry-run", "agent ap --plan '~/plan.json' --progress-jsonl ./~/plan.json --dry-run"},
		{"agent ap| --plan ~/plan.json --progress-jsonl ./plan.json --dry-run", "agent ap --plan ~/plan.json --progress-jsonl ./plan.json --dry-run"},
		{"agent ap| --plan '$HOME/plan.json' --progress-jsonl './$HOME/plan.json' --dry-run", "agent ap --plan '$HOME/plan.json' --progress-jsonl './$HOME/plan.json' --dry-run"},
		{"agent ap| --plan=~/plan.json --progress-jsonl ./plan.json --dry-run", "agent apply  --plan=~/plan.json --progress-jsonl ./plan.json --dry-run"},
		{"agent plan demo --config sampleDirectory/last_p", "agent plan demo --config sampleDirectory/last_p"},
		{"agent apply --config sampleDirectory/config.json --plan sampleDirectory/last_p", "agent apply --config sampleDirectory/config.json --plan sampleDirectory/last_p"},
		{"agent apply --dry-run --config sampleDirectory/config.json --plan sampleDirectory/last_p", "agent apply --dry-run --config sampleDirectory/config.json --plan sampleDirectory/last_plan.json"},
		{"add --dry| -- --out sampleFile", "add --dry-run  -- --out sampleFile"},
		{"agent apply --config sampleDirectory/config.json --plan sampleF", "agent apply --config sampleDirectory/config.json --plan sampleFile"},
		{"agent run --progress-jsonl events.json --plan sampleF", "agent run --progress-jsonl events.json --plan sampleFile"},
		{"agent run --progress-jsonl sampleFile --plan sampleDirectory/link", "agent run --progress-jsonl sampleFile --plan sampleDirectory/link"},
		{"agent apply --dry-run --progress-jsonl sampleDirectory/last_plan.json --plan sam/last_p", "agent apply --dry-run --progress-jsonl sampleDirectory/last_plan.json --plan sam/last_p"},
		{"ad| -- --out README.md", "add  -- --out README.md"},
		{"completion unin| zsh --path README.md", "completion unin zsh --path README.md"},
		{"agent plan demo --out README.md --he", "agent plan demo --out README.md --help"},
		{`completion unin| zsh --path ""$PWD/README.md`, `completion unin zsh --path ""$PWD/README.md`},
		{`completion ins| bash --path=''$HOME/README.md`, `completion ins bash --path=''$HOME/README.md`},
		{`agent help pla| demo --out README.md`, `agent help plan demo --out README.md`},
		{"completion help unin| zsh --path README.md", "completion help uninstall  zsh --path README.md"},
		{"agent run --plan input.json --out sampleDirectory/result.json --progress-jsonl dirAlias/result.json --for", "agent run --plan input.json --out sampleDirectory/result.json --progress-jsonl dirAlias/result.json --for"},
		{"--dry-run completion install zsh --he", "--dry-run completion install zsh --help"},
		{"--dry-run auth logout --he", "--dry-run auth logout --help"},
		{"--dry-run auth logout --he| --help=false", "--dry-run auth logout --he --help=false"},
		{"agent run --pla| plan.json --force", "agent run --pla plan.json --force"},
		{"agent apply --pla| plan.json --force", "agent apply --pla plan.json --force"},
		{"agent run --plai| plan.json", "agent run --plain  plan.json"},
		{"--config last_plan.json | plan demo --out result.json", "--config last_plan.json  plan demo --out result.json"},
		{"--config config.json | plan demo --out result.json", "--config config.json agent  plan demo --out result.json"},
		{"agent apply summarize --plan READ", "agent apply summarize --plan READ"},
		{"agent apply --plan READ| summarize", "agent apply --plan READ summarize"},
		{"agent apply --plan=READ| summarize", "agent apply --plan=READ summarize"},
		{"agent apply --plan saved.json --plan READ", "agent apply --plan saved.json --plan READ"},
		{"agent run summarize --plan READ", "agent run summarize --plan READ"},
		{"agent run --plan READ| summarize", "agent run --plan READ summarize"},
		{"agent run --plan=READ| summarize", "agent run --plan=READ summarize"},
		{"agent run --plan saved.json --plan READ", "agent run --plan saved.json --plan READ"},
		{"agent run --instruction summarize --plan READ", "agent run --instruction summarize --plan READ"},
		{"agent run --plan READ| --instruction summarize", "agent run --plan READ --instruction summarize"},
		{"agent schedule print --instruction summarize --plan READ", "agent schedule print --instruction summarize --plan READ"},
		{"agent apply --plan $PWD/READ", "agent apply --plan $PWD/README.md"},
		{"agent run --plan=$HOME/READ", "agent run --plan=$HOME/README.md"},
		{"agent ap| --plan= --force", "agent ap --plan= --force"},
		{"agent ru| --instruction='  ' --force", "agent ru --instruction='  ' --force"},
		{"agent ru| --plan - --force", "agent run  --plan - --force"},
		{"ta| 'list ls'", "ta 'list ls'"},
		{"task delete --id 123 456 --ye", "task delete --id 123 456 --ye"},
		{"agent run --plan foo --instruction hi --for", "agent run --plan foo --instruction hi --for"},
		{"task move 123 --filter Work --ye", "task move 123 --filter Work --ye"},
		{"task complete --filter Work --id 1 --ye", "task complete --filter Work --id 1 --ye"},
		{"review --out sampleDirectory/", "review --out sampleDirectory/child/"},
		{"completion install zsh --path sampleDirectory/", "completion install zsh --path sampleDirectory/child/"},
		{"task delete --id 123 --ye", "task delete --id 123 --yes"},
		{"task delete --id= --ye", "task delete --id= --ye"},
		{"task complete --filter= --ye", "task complete --filter= --ye"},
		{"task move --id 'two words' --project Work --ye", "task move --id 'two words' --project Work --ye"},
		{"task delete https://app.todoist.com/app/project/123 --ye", "task delete https://app.todoist.com/app/project/123 --ye"},
		{"agent run --plan= --for", "agent run --plan= --for"},
		{"agent apply --plan plan.json --confirm abc --for", "agent apply --plan plan.json --confirm abc --for"},
		{"agent run --force --confir", "agent run --force --confir"},
		{"agent schedule print --plan demo --confirm token --for", "agent schedule print --plan demo --confirm token --for"},
		{"agent apply --for| --confirm token --plan demo", "agent apply --for --confirm token --plan demo"},
		{"project move Side Projects --to-personal --ye", "project move Side Projects --to-personal --ye"},
		{"reminder delete --id id: --ye", "reminder delete --id id: --ye"},
		{"reminder delete id: --ye", "reminder delete id: --ye"},
		{"notification read 1 2 --ye", "notification read 1 2 --ye"},
		{"project move 'Side Projects' --to-personal --ye", "project move 'Side Projects' --to-personal --yes"},
		{"reminder delete --id id:123 --ye", "reminder delete --id id:123 --yes"},
		{"--config xdg/config.json agent pla| demo", "--config xdg/config.json agent pla demo"},
		{"agent -- schedule print --plan demo --weekly 'sat 09:00' --force --confir", "agent -- schedule print --plan demo --weekly 'sat 09:00' --force --confir"},
		{"agent schedule -- print --force=true --confir", "agent schedule -- print --force=true --confir"},
		{"reminder delete 1 --ye| -- 2", "reminder delete 1 --ye -- 2"},
		{"project move 1 --ye| -- 2", "project move 1 --ye -- 2"},
		{"notification read 1 --ye| -- 2", "notification read 1 --ye -- 2"},
		{"agent schedule -- print --force=false --confir", "agent schedule -- print --force=false --confirm"},
		{"reminder delete --ye| -- 2", "reminder delete --yes  -- 2"},
		{"agent ap| --plan file --force --confirm token", "agent ap --plan file --force --confirm token"},
		{"agent ru| --plan file -f --confirm token", "agent ru --plan file -f --confirm token"},
		{"agent schedule pr| --plan file --weekly 'sat 09:00' --force --confirm token", "agent schedule pr --plan file --weekly 'sat 09:00' --force --confirm token"},
		{"agent -- schedule pr| --plan file --weekly 'sat 09:00' --force --confirm token", "agent -- schedule pr --plan file --weekly 'sat 09:00' --force --confirm token"},
		{"--config demo.json --progress-jsonl demo.json agent st|", "--config demo.json --progress-jsonl demo.json agent st"},
		{"--config demo.json --progress-jsonl demo.json completion zs|", "--config demo.json --progress-jsonl demo.json completion zs"},
		{"--config demo.json --progress-jsonl events.json agent st", "--config demo.json --progress-jsonl events.json agent status"},
		{"agent ap| --plan file --confirm token", "agent apply  --plan file --confirm token"},
		{`completion uninstall --path README.md --he| "${opts[@]}"`, `completion uninstall --path README.md --he "${opts[@]}"`},
		{`--dry-run agent ru| --force "${opts[@]}"`, `--dry-run agent ru --force "${opts[@]}"`},
		{`--dry-run ag| run --force "${opts[@]}"`, `--dry-run ag run --force "${opts[@]}"`},
		{`agent ap| --plan saved.json --confirm ''`, `agent ap --plan saved.json --confirm ''`},
		{`agent ru| --plan saved.json --confirm='  '`, `agent ru --plan saved.json --confirm='  '`},
		{`agent schedule pr| --weekly 'sat 09:00' --plan saved.json --confirm ''`, `agent schedule pr --weekly 'sat 09:00' --plan saved.json --confirm ''`},
		{`agent ru| --instruction hi --confirm= --dry-run`, `agent ru --instruction hi --confirm= --dry-run`},
		{`task list --filter='(today)' --js`, `task list --filter='(today)' --json`},
		{`task list --filter="(today)" --js`, `task list --filter="(today)" --json`},
		{`task list --filter '(today)' --js`, `task list --filter '(today)' --json`},
		{`task add Buy\ milk\? --pri`, `task add Buy\ milk\? --priority`},
		{`task list --filter=\(today\) --js`, `task list --filter=\(today\) --json`},
		{`agent run --instruction Buy\\? --dry`, `agent run --instruction Buy\\? --dry`},
		{`agent run --instruction Buy\? --dry`, `agent run --instruction Buy\? --dry-run`},
		{`task list --filter "$FILTER" --js`, `task list --filter "$FILTER" --json`},
		{`task list --filter="${FILTER}" --js`, `task list --filter="${FILTER}" --json`},
		{`task list --filter "${opts[@]}" --js`, `task list --filter "${opts[@]}" --js`},
		{`agent run --force --plan valid.json "$FILTER" --dry`, `agent run --force --plan valid.json "$FILTER" --dry`},
		{`add "Call Bob (urgent)" --pri`, `add "Call Bob (urgent)" --priority`},
		{`agent run --force --instruction "${opts[@]}" --dry`, `agent run --force --instruction "${opts[@]}" --dry`},
		{`--dry| agent run --force --instruction "${opts[@]}"`, `--dry agent run --force --instruction "${opts[@]}"`},
		{`agent run --force --dry| --instruction "${opts[@]}"`, `agent run --force --dry --instruction "${opts[@]}"`},
		{"agent run --instruction 'fix?' --dry", "agent run --instruction 'fix?' --dry-run"},
		{`agent run --force --plan valid.json "${opts[@]}" --dry`, `agent run --force --plan valid.json "${opts[@]}" --dry`},
		{`agent run --force --dry| "${opts[@]}" --plan valid.json`, `agent run --force --dry "${opts[@]}" --plan valid.json`},
		{`agent schedule print --weekly "sat 09:00" --plan - --for`, `agent schedule print --weekly "sat 09:00" --plan - --for`},
		{`agent schedule print --weekly nope --plan foo --for`, `agent schedule print --weekly nope --plan foo --for`},
		{"agent schedule print extra --weekly 'sat 09:00' --plan plan.json --for", "agent schedule print extra --weekly 'sat 09:00' --plan plan.json --for"},
		{"agent schedule print --weekly 'sat 09:00' --plan plan.json --for| -- extra", "agent schedule print --weekly 'sat 09:00' --plan plan.json --for -- extra"},
		{"agent schedule print extra --confir", "agent schedule print extra --confir"},
		{"agent plann| --set --cmd=", "agent plann --set --cmd="},
		{"plann| --set --cmd=", "plann --set --cmd="},
		{"planner --cmd= --se", "planner --cmd= --se"},
		{"agent planner --cmd '' --se", "agent planner --cmd '' --se"},
		{"planner --se| --cmd=", "planner --se --cmd="},
		{"agent planner --cmd demo --se", "agent planner --cmd demo --set"},
		{"agent schedule print --weekly 'sat 09:00' --plan foo --for", "agent schedule print --weekly 'sat 09:00' --plan foo --force"},
		{"task sho| 123 --sort due --include-children=false", "task sho 123 --sort due --include-children=false"},
		{"task sho| 123 --sort due --include-children", "task show  123 --sort due --include-children"},
		{"task add --priority 2 --nat| -- Buy milk", "task add --priority 2 --natural  -- Buy milk"},
		{"task view 123 --include-children=false --sort pri", "task view 123 --include-children=false --sort pri"},
		{"task view 123 --sort pri", "task view 123 --sort pri"},
		{"task view 123 --include-children --include-children=false --sort pri", "task view 123 --include-children --include-children=false --sort pri"},
		{"task ad| Buy --due-date tomorrow", "task ad Buy --due-date tomorrow"},
		{"task up| 123 --deadline 2027-02-30", "task up 123 --deadline 2027-02-30"},
		{"task ad| Buy --due-date 2100-02-29", "task ad Buy --due-date 2100-02-29"},
		{"task ad| Buy --due-datetime 2026-01-01T22:00:00", "task ad Buy --due-datetime 2026-01-01T22:00:00"},
		{"task res| 123 --due-local-datetime 2026-01-01T22:00:00Z", "task res 123 --due-local-datetime 2026-01-01T22:00:00Z"},
		{"task update id:123 --clear-description --description --dry", "task update id:123 --clear-description --description --dry"},
		{"task view 123 --include-children --sort pri", "task view 123 --include-children --sort priority"},
		{"task ad| Buy --due-date 2000-02-29", "task add  Buy --due-date 2000-02-29"},
		{"task ad| Buy --due-datetime 2028-02-29T22:00:00.05+02:00", "task add  Buy --due-datetime 2028-02-29T22:00:00.05+02:00"},
		{"task view 123 --sort-o", "task view 123 --sort-o"},
		{"task view 123 --sor", "task view 123 --sor"},
		{"task lis| --completed --since 2027-02-30", "task lis --completed --since 2027-02-30"},
		{"comp| --since 2024-02-29T12:00:00.1234567890Z", "completed  --since 2024-02-29T12:00:00.1234567890Z"},
		{"comp| --since 2024-03-01T1:00:00,123+02:00 --until 2024-02-29", "completed  --since 2024-03-01T1:00:00,123+02:00 --until 2024-02-29"},
		{"task ad| Buy --due-datetime 2024-02-29T12:00:00.1234567890Z", "task ad Buy --due-datetime 2024-02-29T12:00:00.1234567890Z"},
		{"comp| --since 2026-03-01 --until 2026-01-01", "comp --since 2026-03-01 --until 2026-01-01"},
		{"task add '* * Buy milk' --ref", "task add '* * Buy milk' --ref"},
		{"task ad| '* * Buy milk' --reference=false", "task ad '* * Buy milk' --reference=false"},
		{"task update id:123 --content '* * Buy' --ref", "task update id:123 --content '* * Buy' --ref"},
		{"comp| --since tomorrow --until today", "comp --since tomorrow --until today"},
		{"comp| --since '2 weeks ago' --until yesterday", "completed  --since '2 weeks ago' --until yesterday"},
		{"comp| --since 2024-02-29 --until 2024-03-01", "completed  --since 2024-02-29 --until 2024-03-01"},
		{"comp| --since 2024-03-01T01:00:00+02:00 --until 2024-02-29", "completed  --since 2024-03-01T01:00:00+02:00 --until 2024-02-29"},
		{"task add '* Buy' --ref", "task add '* Buy' --reference"},
		{"task add --proje| Work", "task add --proje Work"},
		{"agent plan --ou| README.md summarize tasks", "agent plan --ou README.md summarize tasks"},
		{"agent run --ou| README.md summarize tasks", "agent run --ou README.md summarize tasks"},
		{"task update --desc| Buy milk", "task update --desc Buy milk"},
		{"task move --proje| Buy milk", "task move --proje Buy milk"},
		{"task add --proje", "task add --project"},
		{"completion install zs| -- --help", "completion install zs -- --help"},
		{"skill list co| ''", "skill list co ''"},
		{"auth logo| --dry-run", "auth logo --dry-run"},
		{"profile rem| -n", "profile rem -n"},
		{"au| logout --dry-run", "au logout --dry-run"},
		{"planner --se| --cmd demo --dry-run", "planner --se --cmd demo --dry-run"},
		{"--dry-run completion install --pa", "--dry-run completion install --pa"},
		{"--dry-run skill update --bac", "--dry-run skill update --bac"},
		{"skill update --bac| --force", "skill update --bac --force"},
		{"profile --ids-only l", "profile --ids-only l"},
		{"skill --ids-only l", "skill --ids-only l"},
		{"skill --force i", "skill --force i"},
		{"skill --dry-run i", "skill --dry-run i"},
		{"skill -n --help i", "skill -n --help install"},
		{"--ids-only task a", "--ids-only task a"},
		{"--ids-only task li", "--ids-only task list"},
		{"--ids-only --help task a", "--ids-only --help task add"},
		{"--ids-only help task a", "--ids-only help task add"},
		{"--json --task-output-version 2 task m", "--json --task-output-version 2 task m"},
		{"--json --task-output-version 2 task v", "--json --task-output-version 2 task view"},
		{"task -- list --he", "task -- list --help"},
		{"--progress-jsonl --help=false completion uninstall zsh ba", "--progress-jsonl --help=false completion uninstall zsh ba"},
		{"--progress-jsonl --help=false completion uninstall zs", "--progress-jsonl --help=false completion uninstall zsh"},
		{"--progress-jsonl --quiet --quiet completion install bash zs", "--progress-jsonl --quiet --quiet completion install bash zs"},
		{"--progress-jsonl agen", "--progress-jsonl agen"},
		{"--progress-jsonl sampleF", "--progress-jsonl sampleF"},
		{"agent run --plan sampleFile --progress-jsonl sampleF", "agent run --plan sampleFile --progress-jsonl sampleF"},
		{"agent run --plan sampleFile --progress-jsonl=sampleF", "agent run --plan sampleFile --progress-jsonl=sampleF"},
		{"completion uninstall --pa| --force", "completion uninstall --pa --force"},
		{"completion uninstall --pa", "completion uninstall --path"},
		{"task update hello --desc", "task update hello --description"},
		{"task update hello --desc| --force", "task update hello --desc --force"},
		{"task list --filter= --fil", "task list --filter= --fil"},
		{"task list --filter= --preset n", "task list --filter= --preset next7"},
		{`task list --filter " " --preset n`, `task list --filter " " --preset next7`},
		{"task move id:123 --fil", "task move id:123 --fil"},
		{"notification read id:123 --al", "notification read id:123 --al"},
		{"task view id:123 --id", "task view id:123 --id"},
		{"task add test --cont", "task add test --cont"},
		{"skill update --backup=true co", "skill update --backup=true codex"},
		{"skill update --backup=false co", "skill update --backup=false codex"},
		{"skill uninstall --keep-modified=true co", "skill uninstall --keep-modified=true codex"},
		{"inbox -sort due --sort-o", "inbox -sort due --sort-order"},
		{"view https://app.todoist.com/app/project/123 --json --task-o", "view https://app.todoist.com/app/project/123 --json --task-o"},
		{"view https://app.todoist.com/app/task/123 --json --task-o", "view https://app.todoist.com/app/task/123 --json --task-output-version"},
		{"view https://app.todoist.com/app/%74ask/123 --json --task-o", "view https://app.todoist.com/app/%74ask/123 --json --task-output-version"},
		{"skill list -- co", "skill list -- codex"},
		{"completion install -- zs", "completion install -- zsh"},
		{"skill list codex -- co", "skill list codex -- co"},
		{"task add --content -project --proj", "task add --content -project --project"},
		{"task add -content -- --pri", "task add -content -- --priority"},
		{"today --json --pla", "today --json --pla"},
		{"task list --project Work --pre", "task list --project Work --pre"},
		{"task list --filter today --pre", "task list --filter today --pre"},
		{"task list --completed --pre", "task list --completed --pre"},
		{"task list --completed=true --pre", "task list --completed=true --pre"},
		{"task list --completed=false --pre", "task list --completed=false --preset"},
		{"task move --parent 1 --proj", "task move --parent 1 --proj"},
		{"auth login --oauth --token-s", "auth login --oauth --token-s"},
		{"task list --project Work --se", "task list --project Work --section"},
		{"task add --content -- --pri", "task add --content -- --priority"},
		{"task list --filter --sort=none --sort-o", "task list --filter --sort=none --sort-order"},
		{"task -h=true vi", "task -h=true view"},
		{"task list --sort=pr", "task list --sort=priority"},
		{"agent schedule pr", "agent schedule print"},
	}
	var queries [][]string
	for _, tc := range cases {
		queries = append(queries, strings.Split(tc.query, " "))
	}
	for i, line := range runZshEditor(t, queries, true, false, 1) {
		if strings.TrimSpace(line) != "todoist "+cases[i].want {
			t.Errorf("%q got %q want %q", cases[i].query, line, cases[i].want)
		}
	}
}

func TestZshShellDestinations(t *testing.T) {
	got := runZshEditor(t, [][]string{{"completion install zs"}, {"completion install ba"}, {"completion unin"}, {"completion ins| zsh"}, {"completion install pw"}}, true, false, 1, "LINK_SCRIPT=true")
	want := []string{"completion install zs", "completion install bash", "completion unin", "completion ins zsh", "completion install pwsh"}
	for i, line := range got {
		if strings.TrimSpace(line) != "todoist "+want[i] {
			t.Errorf("got %q want %q", line, want[i])
		}
	}
}

func TestZshLinkedDefaultScript(t *testing.T) {
	got := runZshEditor(t, [][]string{{"completion ins| bash"}, {"completion ins| zsh"}}, true, false, 1, "XDG_DATA_HOME=xdg")
	if got[0] != "todoist completion ins bash" || got[1] != "todoist completion install  zsh" {
		t.Errorf("offered install over a symlink: %q", got)
	}
}

func TestZshUnexportedConfigHome(t *testing.T) {
	query := "agent run --plan input.json --progress-jsonl .config/todoist/config.json --for"
	got := runZshEditor(t, [][]string{{query}}, true, false, 1, "LOCAL_XDG=true")
	if got[0] != "todoist "+query {
		t.Errorf("unexported XDG setting hid default config: %q", got)
	}
}

func TestZshReadOnlySiblings(t *testing.T) {
	queries := [][]string{{"todoist help && todoist completion zs"}, {"TODOIST_CONFIG=demo/config.json todoist agent st"},
		{"todoist help && todoist skill list codex --path /tmp/.agents/skills/todoist-cli --scope lo"}}
	got := runZshEditor(t, queries, true, false, 1)
	if strings.TrimSpace(got[0]) != "todoist help && todoist completion zsh" || strings.TrimSpace(got[1]) != "TODOIST_CONFIG=demo/config.json todoist agent status" ||
		strings.TrimSpace(got[2]) != "todoist help && todoist skill list codex --path /tmp/.agents/skills/todoist-cli --scope local" {
		t.Errorf("missing read-only suggestions: %q", got)
	}
}

func TestZshReadOnlyRootWithAmbiguousState(t *testing.T) {
	for _, prefix := range []string{"true && todoist ", "TODOIST_CONFIG=demo/config.json todoist "} {
		got := runZshEditor(t, [][]string{{prefix + "tod"}, {prefix + "rev"}}, true, false, 1)
		if strings.TrimSpace(got[0]) != prefix+"today" || got[1] != prefix+"rev" {
			t.Errorf("unexpected root choices: %q", got)
		}
	}
}

func TestZshConditionalIsNotPipeline(t *testing.T) {
	got := runZshEditor(t, [][]string{{"false || todoist --dry-run rev"}}, true, false, 1)
	if strings.TrimSpace(got[0]) != "false || todoist --dry-run review" {
		t.Errorf("conditional: %q", got)
	}
}

func TestZshInlineConfigWrites(t *testing.T) {
	queries := [][]string{
		{"TODOIST_CONFIG=config.json todoist agent st| >config.json"},
		{"TODOIST_CONFIG=config.json todoist agent status --he| >config.json"},
		{"cat README.md | todoist --dry-run rev"},
		{"cat README.md |& todoist --dry-run rev"},
		{"cat README.md | todoist --profile todoist rev"},
		{"cat README.md | todoist review --fil"},
		{"preview=$(todoist agent apply --plan plan.json --force --dry| >plan.json)"},
		{"preview=$(todoist agent run --force --plan plan.json --dry| 2>plan.json)"},
		{"cd ~/.config/todoist && todoist completion unin| zsh --path config.json"},
		{"TODOIST_CONFIG=demo/config.json todoist completion unin| zsh --path demo/credentials.json"},
		{"todoist help && TODOIST_CONFIG=demo/config.json todoist completion unin| zsh --path demo/credentials.json"},
		{"XDG_CONFIG_HOME=demo todoist completion ins| zsh --path demo/todoist/config.json"},
	}
	for i, line := range runZshEditor(t, queries, true, false, 1) {
		want := queries[i][0]
		if !strings.Contains(want, "| todoist ") && !strings.Contains(want, "|& todoist ") {
			want = strings.ReplaceAll(want, "|", "")
		}
		if line != want {
			t.Errorf("got %q want %q", line, want)
		}
	}
}

func TestZshOperandFlagsMatchParsers(t *testing.T) {
	checkOperandFlags(t, zshReplies, []string{"auth login", "auth logout", "auth migrate", "auth repair", "profile use", "profile remove", "planner", "agent planner", "agent plan"}, true)
}
func TestZshValueDomains(t *testing.T) { checkValueDomains(t, zshReplies, false) }

func TestZshCommandTraversal(t *testing.T) {
	queries := [][]string{{""}}
	wants := []string{strings.Join(commandNames(""), " ")}
	for _, cmd := range commandCatalog {
		if cmd.group {
			queries = append(queries, append(strings.Fields(cmd.path), ""))
			wants = append(wants, strings.Join(commandNames(cmd.path), " "))
		}
	}
	for _, tc := range []struct{ line, want string }{
		{"--profile task task ls --pre", "--preset"},
		{"--progress-jsonl out.jsonl task l", "list ls"},
		{"--progress-jsonl --json task l", "list ls"},
		{"--task-output-version 2 --help auth l", "login logout"},
		{"--task-output-version=2 --help auth l", "login logout"},
		{"--ids-only --help auth l", "login logout"},
		{"--force --help skill i", "install"},
		{"--dry-run --help completion i", "install"},
		{"--task-output-version 2 task l", "list ls"},
		{"task list -- --pr", ""},
		{"task add --label foo --lab", "--label"},
		{"skill install codex --path sample", ""},
		{"--progress-jsonl sample", "sampleDirectory"},
		{"completion uninstall zsh --path sample", ""},
		{"completion install zsh --path sample", "sampleDirectory"},
		{"review --out sample", "sampleDirectory"},
		{"review --out sampleF", ""},
		{"skill install codex --path sampleF", ""},
		{"agent plan demo --out sample", "sampleDirectory"},
		{"agent run --plan sample", "sampleDirectory sampleFile"},
		{"task --config=demo show --ful", "--full"},
		{"agent schedule p", "print"},
		{"skill install c", "codex claude-code"},
		{"completion install z", "zsh"},
		{"task list --sort=none --sort-o", ""},
		{"task list --sort none --sort-o", ""},
		{"task list --sort-order asc --sort n", ""},
		{"task list --sort=pr", "priority"},
		{"-- task list --pre", "--preset"},
		{"task -- l", "list ls"},
		{"task add --reference --pri", "--priority"},
		{"help task v", "view"},
		{"help ", strings.Join(commandNames(""), " ") + " examples"},
		{"auth login --credential-store n", "native"},
		{"project create --na", "--name"},
		{"task list --fore", ""},
	} {
		queries = append(queries, strings.Split(tc.line, " "))
		wants = append(wants, tc.want)
	}
	for i, got := range zshReplies(t, queries) {
		if strings.Join(got, " ") != wants[i] {
			t.Errorf("%v got %v, want %s", queries[i], got, wants[i])
		}
	}
}
