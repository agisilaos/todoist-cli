package cli

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/agisilaos/todoist-cli/internal/api"
	"github.com/agisilaos/todoist-cli/internal/authorization"
	"github.com/agisilaos/todoist-cli/internal/config"
	"github.com/agisilaos/todoist-cli/internal/output"
)

func TestCompletedCommandUsesCompletionDateEndpointByDefault(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/tasks/completed/by_completion_date" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("project_id") != "p1" || q.Get("section_id") != "s1" || q.Get("parent_id") != "t2" || q.Get("filter_query") != "@work" {
			t.Errorf("completed selection lost: %v", q)
		}
		_, _ = w.Write([]byte(`{"items":[{"id":"t1","content":"Done"}],"next_cursor":""}`))
	}))
	defer ts.Close()

	var out bytes.Buffer
	ctx := &Context{
		Stdout: &out,
		Stderr: &bytes.Buffer{},
		Mode:   output.ModeJSON,
		Token:  "token",
		Client: api.NewClient(ts.URL, "token", time.Second, authorization.Resolve(nil, "credentials", true)),
		Config: config.Config{TimeoutSeconds: 2},
	}
	args := []string{"--project", "id:p1", "--section", "id:s1", "--parent", "t2", "--filter", "@work"}
	if err := completedCommand(ctx, args); err != nil {
		t.Fatalf("completedCommand: %v", err)
	}
	if out.Len() == 0 {
		t.Fatalf("expected output")
	}
}

func TestCompletedCommandSupportsByDue(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/tasks/completed/by_due_date" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"items":[{"id":"t1","content":"Done"}],"next_cursor":""}`))
	}))
	defer ts.Close()

	ctx := &Context{
		Stdout: &bytes.Buffer{},
		Stderr: &bytes.Buffer{},
		Mode:   output.ModeJSON,
		Token:  "token",
		Client: api.NewClient(ts.URL, "token", time.Second, authorization.Resolve(nil, "credentials", true)),
		Config: config.Config{TimeoutSeconds: 2},
	}
	if err := completedCommand(ctx, []string{"--completed-by", "due"}); err != nil {
		t.Fatalf("completedCommand: %v", err)
	}
}

func TestCompletedShortcutParsesFlagShapedValues(t *testing.T) {
	const history = "/tasks/completed/by_completion_date"
	for _, tc := range []struct {
		args               []string
		path, cursor, want string
	}{
		{[]string{"--cursor", "--completed"}, history, "--completed", "done\n"},
		{[]string{"--cursor=--completed"}, history, "--completed", "done\n"},
		{[]string{"--", "--completed"}, "", "", ""},
		{[]string{"--completed=false", "--completed", "--completed=true"}, history, "", "done\n"},
		{[]string{"--completed", "--completed=false", "--all-projects"}, "/tasks", "", "active\n"},
	} {
		t.Run(strings.Join(tc.args, " "), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != tc.path || r.URL.Query().Get("cursor") != tc.cursor {
					t.Errorf("got %s, want %s with cursor %q", r.URL, tc.path, tc.cursor)
					http.NotFound(w, r)
					return
				}
				if r.URL.Path == history {
					_, _ = w.Write([]byte(`{"items":[{"id":"done"}]}`))
				} else {
					_, _ = w.Write([]byte(`{"results":[{"id":"active"}]}`))
				}
			}))
			defer server.Close()
			values := map[string]string{"TODOIST_TOKEN": "synthetic", "TODOIST_BASE_URL": server.URL}
			env := Environment{Getenv: func(key string) string { return values[key] }}
			args := append([]string{"completed", "--ids-only"}, tc.args...)
			code, out, errOut := executeAuthorizationWithEnvironment(t, filepath.Join(t.TempDir(), "config.json"), env, args...)
			if tc.path == "" {
				if code != 2 || out != "" || !strings.Contains(errOut, "task list accepts no positional arguments") {
					t.Fatalf("exit=%d stdout=%q stderr=%q", code, out, errOut)
				}
				return
			}
			if code != 0 || out != tc.want || errOut != "" {
				t.Fatalf("exit=%d stdout=%q stderr=%q, want %q", code, out, errOut, tc.want)
			}
		})
	}
}
