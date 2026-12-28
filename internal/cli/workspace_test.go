package cli

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/agisilaos/todoist-cli/internal/api"
	"github.com/agisilaos/todoist-cli/internal/output"
)

func TestWriteWorkspaceListJSON(t *testing.T) {
	ctx := &Context{
		Stdout:    &bytes.Buffer{},
		Mode:      output.ModeJSON,
		RequestID: "req-1",
	}
	workspaces := []api.Workspace{
		{ID: "w1", Name: "Team", Role: "ADMIN", Plan: "pro"},
	}
	if err := writeWorkspaceList(ctx, workspaces); err != nil {
		t.Fatalf("writeWorkspaceList: %v", err)
	}
	got := ctx.Stdout.(*bytes.Buffer).String()
	if !strings.Contains(got, `"id": "w1"`) || !strings.Contains(got, `"name": "Team"`) {
		t.Fatalf("unexpected workspace json output: %q", got)
	}
}

func TestWriteProjectCollaboratorsNDJSON(t *testing.T) {
	ctx := &Context{
		Stdout: &bytes.Buffer{},
		Mode:   output.ModeNDJSON,
	}
	collaborators := []api.Collaborator{
		{ID: "u1", Name: "Ada", Email: "ada@example.com"},
	}
	if err := writeProjectCollaborators(ctx, collaborators, ""); err != nil {
		t.Fatalf("writeProjectCollaborators: %v", err)
	}
	got := strings.TrimSpace(ctx.Stdout.(*bytes.Buffer).String())
	if !strings.Contains(got, `"id":"u1"`) || !strings.Contains(got, `"email":"ada@example.com"`) {
		t.Fatalf("unexpected collaborator ndjson output: %q", got)
	}
}

func TestWorkspaceHelpIsAvailable(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	code := executeTest([]string{"help", "workspace"}, &stdout, &stderr)
	if code != exitOK {
		t.Fatalf("expected exit %d, got %d (stderr=%q)", exitOK, code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "todoist workspace list") {
		t.Fatalf("unexpected workspace help output: %q", stdout.String())
	}
}

func TestCollaboratorAndWorkspacePlainLists(t *testing.T) {
	for _, tc := range []struct {
		command              []string
		path, response, want string
	}{
		{[]string{"project", "collaborators", "id:12"}, "/projects/12/collaborators",
			`{"results":[{"id":"u1","name":"Faye Lee\tJr","email":"f@example.invalid"}]}`, "u1\tFaye Lee Jr\tf@example.invalid\n"},
		{[]string{"workspace", "list"}, "/sync",
			`{"workspaces":[{"id":"w1","name":"Design Team\nNorth","role":"admin","plan":"pro"}]}`, "w1\tDesign Team North\tadmin\tpro\n"},
		{[]string{"project", "collaborators", "id:12"}, "/projects/12/collaborators", `{"results":[]}`, ""},
		{[]string{"workspace", "list"}, "/sync", `{"workspaces":[]}`, ""},
	} {
		t.Run(fmt.Sprintf("%s/empty=%t", tc.command[0], tc.want == ""), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != tc.path {
					t.Errorf("unexpected request: %s", r.URL)
				}
				fmt.Fprint(w, tc.response)
			}))
			defer server.Close()
			values := map[string]string{"TODOIST_TOKEN": "synthetic", "TODOIST_BASE_URL": server.URL}
			env := Environment{Getenv: func(key string) string { return values[key] }}
			path := filepath.Join(t.TempDir(), "config.json")
			for _, args := range [][]string{tc.command, append([]string{"--plain"}, tc.command...)} {
				code, out, errOut := executeAuthorizationWithEnvironment(t, path, env, args...)
				if code != exitOK || out != tc.want || errOut != "" {
					t.Errorf("%v: exit=%d stdout=%q stderr=%q, want %q", args, code, out, errOut, tc.want)
				}
			}
		})
	}
}
