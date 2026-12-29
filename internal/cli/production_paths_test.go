package cli

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/agisilaos/todoist-cli/internal/output"
)

func TestCompletionDryRunCannotCreateTargetViaProgressLog(t *testing.T) {
	for _, op := range []string{"install", "uninstall"} {
		dir := t.TempDir()
		path := filepath.Join(dir, "script")
		code, out, diagnostic := executeAuthorization(t, filepath.Join(dir, "config.json"), "--progress-jsonl="+path, "--dry-run", "completion", op, "bash", "--path", path)
		if code != exitUsage || out != "" || !strings.Contains(diagnostic, "does not support --dry-run") {
			t.Fatalf("%s: %d %q %q", op, code, out, diagnostic)
		}
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatalf("%s touched target: %v", op, err)
		}
	}
}

func TestCompletionRejectsDryRunWithoutFileChanges(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "script")
	ctx := &Context{Stdout: io.Discard, Stderr: io.Discard, Global: GlobalOptions{DryRun: true}}
	args := []string{"bash", "--path", path}
	if err := completionInstall(ctx, args); toExitCode(err) != exitUsage {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("install touched file: %v", err)
	}
	if err := os.WriteFile(path, []byte("existing"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := completionUninstall(ctx, args); toExitCode(err) != exitUsage {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "existing" {
		t.Fatalf("uninstall changed file: %q %v", data, err)
	}
}

func TestInboxCaptureKeepsDiscoveredID(t *testing.T) {
	for _, args := range [][]string{{"task", "add", "--content", "Test", "--quick"}, {"inbox", "add", "Test", "--section", "Later"}} {
		ctx, out := captureTestContext(t, func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/projects":
				io.WriteString(w, `{"results":[{"id":"other","name":"p100"},{"id":"p100","name":"Inbox","inbox_project":true}]}`)
			case "/sections":
				if r.URL.Query().Get("project_id") != "p100" {
					t.Errorf("wrong project %s", r.URL)
				}
				io.WriteString(w, `{"results":[{"id":"s1","name":"Later","project_id":"p100"}]}`)
			default:
				t.Errorf("unexpected request %s", r.URL)
			}
		})
		ctx.Mode = output.ModeJSON
		ctx.Global.DryRun = true
		if code := dispatch(ctx, args); code != 0 {
			t.Fatalf("%v: %d %v", args, code, ctx.Stderr)
		}
		var preview struct{ Payload map[string]any }
		if json.Unmarshal(out.Bytes(), &preview) != nil || preview.Payload["project_id"] != "p100" {
			t.Fatalf("%v: %s", args, out)
		}
	}
}
