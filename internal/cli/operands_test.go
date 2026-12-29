package cli

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestInvalidOperandsStopBeforeDispatch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected request %s %s", r.Method, r.URL)
		http.Error(w, "unexpected", 400)
	}))
	defer server.Close()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("TODOIST_PLANNER_CMD", "")
	t.Setenv("TODOIST_TOKEN", "fixture")
	t.Setenv("TODOIST_BASE_URL", server.URL)
	config := filepath.Join(t.TempDir(), "config.json")
	tests := [][]string{
		{"activity", "stray"},
		{"--config=unused", "profile", "current"},
		{"--profile", "work", "auth", "logout", "--profile=personal"},
		{"--base-url=http://127.0.0.1:1", "task", "list", "--base-url", "http://127.0.0.1:2"},
		{"schema", "--name", "task_item", "--name=error"},
		{"agent", "run", "--plan", "missing", "--instruction", "ignored", "--force"},
		{"agent", "run", "--plan", "missing", "ignored"},
		{"agent", "apply", "--plan", "missing", "ignored"},
		{"agent", "schedule", "print", "--weekly", "sat 09:00", "--plan", "missing", "--confirm", "reviewed", "--instruction", "ignored"},
		{"agent", "status", "stray"},
		{"agent", "examples", "stray"},
		{"project", "delete", "--id", "123", "--id=456", "--force"},
		{"task", "move", "id:12", "--project", "1", "--project", "2"},
		{"task", "list", "--id=1", "--id=2"},
		{"notification", "read", "--id=1", "--id", "2"},
		{"reminder", "list", "--task", "one", "--task", "two"},
		{"task", "complete", "--filter", "p1", "--filter", "p2", "--yes"},
		{"agent", "planner", "stray"},
		{"agent", "schedule", "print", "--weekly=sat 09:00", "--instruction=plan", "stray"},
		{"comment", "list", "--task", "t1", "stray"},
		{"comment", "add", "--task", "t1", "--content", "hi", "stray"},
		{"comment", "update", "--id", "c1", "--content", "hi", "stray"},
		{"comment", "delete", "--id", "c1", "stray"},
		{"doctor", "stray"},
		{"filter", "list", "stray"},
		{"filter", "add", "--name", "f", "--query", "today", "stray"},
		{"label", "list", "stray"},
		{"label", "add", "--name", "x", "stray"},
		{"label", "update", "--id", "12", "--name", "x", "stray"},
		{"label", "delete", "--id", "12", "stray"},
		{"project", "list", "stray"},
		{"project", "add", "--name", "x", "stray"},
		{"project", "update", "--id", "12", "--name", "x", "stray"},
		{"project", "archive", "--id", "12", "stray"},
		{"project", "unarchive", "--id", "12", "stray"},
		{"project", "delete", "--id", "12", "stray"},
		{"schema", "stray"},
		{"section", "list", "stray"},
		{"section", "add", "--project", "12", "--name", "x", "stray"},
		{"section", "update", "--id", "12", "--name", "x", "stray"},
		{"section", "delete", "--id", "12", "stray"},
		{"settings", "view", "stray"},
		{"settings", "update", "--timezone", "UTC", "stray"},
		{"settings", "themes", "stray"},
		{"stats", "goals", "--daily", "4", "stray"},
		{"stats", "vacation", "--on", "stray"},
		{"task", "list", "stray"},
		{"workspace", "list", "stray"},
		{"notification", "list", "stray"},
		{"project", "view", "--id", "12", "Other"},
		{"project", "collaborators", "A", "B"},
		{"project", "browse", "A", "B"},
		{"project", "move", "--id", "12", "Other", "--to-personal"},
		{"notification", "view", "a", "b"},
		{"notification", "read", "--id", "x", "y"},
		{"notification", "unread", "a", "b"},
		{"notification", "accept", "--id", "a", "b"},
		{"notification", "reject", "a", "b"},
		{"reminder", "update", "--id", "a", "b", "--before", "15"},
		{"reminder", "delete", "a", "b"},
		{"filter", "update", "--id", "a", "b", "--name", "c"},
		{"filter", "delete", "--id", "a", "b"},
		{"reminder", "list", "--task", "a", "b"},
		{"reminder", "add", "--task", "a", "b", "--before", "5"},
		{"add", "--content", "a", "b"},
		{"inbox", "add", "--content", "a", "b"},
		{"agent", "run", "--instruction", "a", "b"},
		{"completion", "install", "bash", "fish"},
		{"completion", "uninstall", "bash", "fish"},
		{"completion", "install", "bash"},
		{"completion", "uninstall", "bash"},
		{"completion", "bash", "fish"},
		{"view", "https://todoist.com/app/today", "extra"},
		{"notification", "read", "--all", "--yes", "x"},
		{"notification", "read", "--all", "--id=", "--yes"},
		{"notification", "list", "--read", "--unread"},
		{"inbox", "add", "x", "--due", "tomorrow", "--due-date", "2030-01-02"},
		{"inbox", "add", "x", "--priority", "5"},
		{"inbox", "add", "x", "--priority", "0"},
		{"inbox", "add", "x", "--duration", "3"},
		{"inbox", "add", "x", "--duration-unit", "minute"},
		{"inbox", "add", "x", "--duration", "3", "--duration-unit", "hour"},
		{"inbox", "add", "x", "--duration", "0", "--duration-unit", "day"},
		{"inbox", "add", "--content= "},
		{"inbox", "add", "x", "--label="},
		{"section", "delete", "--id=id:"},
		{"comment", "delete", "--id=id:"},
		{"task", "view", "--id=", "title"},
		{"task", "delete", "--id=", "title"},
		{"task", "reopen", "--id=", "title"},
	}
	for _, args := range tests {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			argv := append([]string{"--no-input", "--dry-run", "--json"}, args...)
			code, out, stderr := executeAuthorization(t, config, argv...)
			if slices.Contains(args, "--plan") && !strings.Contains(stderr, "accepts either --plan or an instruction") {
				t.Errorf("plan source conflict was not reported: %s", stderr)
			}
			if code != exitUsage || out != "" || !json.Valid([]byte(stderr)) {
				t.Errorf("exit %d, stdout %.100q, stderr %.100q", code, out, stderr)
			}
		})
	}
}

func TestImplicitInboxBypassesProjectNameCollision(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/projects":
			w.Write([]byte(`{"results":[{"id":"other","name":"p100"},{"id":"p100","name":"Inbox","inbox_project":true}]}`))
		case "/tasks":
			if r.URL.Query().Get("project_id") != "p100" {
				t.Errorf("wrong scope %s", r.URL)
			}
			w.Write([]byte(`{"results":[{"id":"t1"}]}`))
		default:
			t.Errorf("unexpected request %s", r.URL)
		}
	}))
	defer server.Close()
	t.Setenv("TODOIST_TOKEN", "fixture")
	t.Setenv("TODOIST_BASE_URL", server.URL)
	for _, cmd := range [][]string{{"inbox", "--ids-only"}, {"task", "list", "--ids-only"}} {
		code, out, stderr := executeAuthorization(t, filepath.Join(t.TempDir(), "config.json"), cmd...)
		if code != 0 || out != "t1\n" {
			t.Errorf("%v: exit %d %q %q", cmd, code, out, stderr)
		}
	}
}

func TestOperandValidationPreservesHelpDelimiterAndRepeatableFlags(t *testing.T) {
	t.Setenv("TODOIST_TOKEN", "fixture")
	t.Setenv("TODOIST_BASE_URL", "http://127.0.0.1:1")
	config := filepath.Join(t.TempDir(), "config.json")
	for _, args := range [][]string{
		{"agent", "status", "--help"}, {"agent", "examples", "-h"}, {"agent", "examples", "--"}, {"completion", "bash", "--"},
		{"agent", "schedule", "print", "--weekly", "sat 09:00", "--cron", "--confirm", "reviewed", "--instruction", "test", "--context-project", "a", "--context-project", "b", "--context-label", "c", "--context-label", "d"},
		{"task", "add", "--content", "x", "--label", "a", "--label", "b", "--dry-run", "--json"},
		{"add", "--dry-run", "--", "--content", "--content"},
	} {
		code, out, stderr := executeAuthorization(t, config, args...)
		if code != 0 || out == "" {
			t.Errorf("%v: exit %d %q", args, code, stderr)
		}
	}
}

func TestDuplicateDestinationsStopBeforeAccess(t *testing.T) {
	dir := t.TempDir()
	plan := filepath.Join(dir, "plan.json")
	if err := os.WriteFile(plan, []byte(`{"version":1,"instruction":"noop","confirm_token":"abcd","actions":[]}`), 0600); err != nil {
		t.Fatal(err)
	}
	existing := filepath.Join(dir, "existing.json")
	if err := os.WriteFile(existing, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(dir, "new")
	t.Setenv("TODOIST_TOKEN", "fixture")
	t.Setenv("TODOIST_BASE_URL", "http://127.0.0.1:1")
	for _, tc := range []struct {
		flag string
		args []string
	}{
		{"out", []string{"agent", "run", "--plan", plan, "--dry-run", "--force", "--out", other, "--out=" + existing}},
		{"policy", []string{"agent", "apply", "--plan", plan, "--dry-run", "--force", "--policy", other, "--policy="}},
		{"by", []string{"activity", "--by", "a", "--by=b"}},
		{"preset", []string{"task", "list", "--preset=today", "--preset", "overdue"}},
		{"scope", []string{"skill", "install", "codex", "--scope", "local", "--scope=global", "--path", other}},
		{"progress-jsonl", []string{"--progress-jsonl", other, "agent", "examples", "--progress-jsonl=" + existing}},
	} {
		code, out, stderr := executeAuthorization(t, filepath.Join(dir, "config.json"), append([]string{"--json", "--no-input"}, tc.args...)...)
		if code != exitUsage || out != "" || !strings.Contains(stderr, "--"+tc.flag+" cannot be repeated") {
			t.Errorf("%s: %d %q %q", tc.flag, code, out, stderr)
		}
	}
	if data, err := os.ReadFile(existing); err != nil || string(data) != "original" {
		t.Fatalf("output changed: %q, %v", data, err)
	}
	if _, err := os.Stat(other); !os.IsNotExist(err) {
		t.Fatalf("unexpected destination: %v", err)
	}
}
