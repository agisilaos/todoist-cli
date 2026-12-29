package cli

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/agisilaos/todoist-cli/internal/output"
)

func TestAgentExecutionPreservesUsageHelpDifferences(t *testing.T) {
	for _, command := range []string{"apply", "run"} {
		t.Run(command, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "invalid.json")
			if err := os.WriteFile(path, []byte(`{"version":1,"confirm_token":"abcd","actions":[{"type":"unsupported"}]}`), 0o600); err != nil {
				t.Fatal(err)
			}
			var out, stderr bytes.Buffer
			ctx := &Context{Stdout: &out, Stderr: &stderr, Stdin: strings.NewReader(""), Global: GlobalOptions{DryRun: true}, Now: time.Now}
			err := agentCommand(ctx, []string{command, "--plan", path, "--confirm", "abcd"})
			var codeErr *CodeError
			if !errors.As(err, &codeErr) || codeErr.Code != exitUsage {
				t.Fatalf("validation classification changed: %v", err)
			}
			if (stderr.Len() > 0) != (command == "apply") || out.Len() != 0 {
				t.Fatalf("command-specific help changed: stdout=%q stderr=%q", out.String(), stderr.String())
			}
		})
	}
}

func TestAgentRunExportsPlanBeforeDryRun(t *testing.T) {
	dir := t.TempDir()
	path, exported := filepath.Join(dir, "plan.json"), filepath.Join(dir, "export.json")
	if err := os.WriteFile(path, []byte(`{"version":1,"confirm_token":"abcd","actions":[{"type":"task_add","content":"Do"}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	ctx := &Context{Stdout: &out, Stderr: io.Discard, Stdin: strings.NewReader(""), Global: GlobalOptions{DryRun: true}, Mode: output.ModeJSON, Now: time.Now}
	if err := agentRun(ctx, []string{"--plan", path, "--confirm", "abcd", "--out", exported}); err != nil {
		t.Fatal(err)
	}
	plan, err := readPlanFile(exported, nil)
	if err != nil || plan.ConfirmToken != "abcd" || len(plan.Actions) != 1 || plan.AppliedAt != "" {
		t.Fatalf("dry-run export changed: plan=%#v err=%v", plan, err)
	}
	if !strings.Contains(out.String(), `"dry_run": true`) || ctx.Client != nil {
		t.Fatalf("dry run acquired client or lost preview: %s", out.String())
	}
}
