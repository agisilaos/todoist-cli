package cli

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Run the real Zsh line editor in an isolated pseudo-terminal. Observe
// matches through compadd without executing any of the command lines.
func zshReplies(t *testing.T, queries [][]string) [][]string {
	t.Helper()
	shell, err := exec.LookPath("zsh")
	if err != nil {
		t.Skip("zsh unavailable")
	}
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "sampleDirectory"), 0700); err != nil {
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
compadd() {
  local -a matches
  builtin compadd -O matches "$@"
  found+=("${matches[@]}")
  builtin compadd "$@"
}
probe() {
  local -a found
  local query
  while IFS= read -r query; do
    found=()
    BUFFER="todoist $query"
    CURSOR=$#BUFFER
    zle complete-word
    print -r -- "${(uj: :)found}" >>results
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
	for name, body := range map[string]string{"sampleFile": "", "setup": setup, "_todoist": zshCompletion, "queries.txt": input.String()} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, shell, "-f", "-c", harness)
	cmd.Dir = dir
	cmd.Env = []string{"HOME=" + dir, "TERM=dumb", "PATH=" + filepath.Dir(shell) + ":/usr/bin:/bin"}
	buf, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("zsh: %v %s", err, buf)
	}
	lines := strings.Split(strings.TrimSuffix(string(buf), "\n"), "\n")
	if len(lines) != len(queries) {
		t.Fatalf("got %d replies for %d queries", len(lines), len(queries))
	}
	got := make([][]string, len(lines))
	for i, line := range lines {
		seen := map[string]bool{}
		for _, word := range strings.Fields(line) {
			if !seen[word] {
				got[i] = append(got[i], word)
				seen[word] = true
			}
		}
	}
	return got
}

func TestZshOperandFlagsMatchParsers(t *testing.T) { checkOperandFlags(t, zshReplies) }
func TestZshValueDomains(t *testing.T)             { checkValueDomains(t, zshReplies, false) }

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
		{"skill install codex --path sample", "sampleDirectory"},
		{"review --out sampleF", "sampleFile"},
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
