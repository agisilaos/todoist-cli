package cli

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func unexpectedTaskListRequests(t *testing.T) Environment {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unsupported selector combination accessed API: %s %s", r.Method, r.URL.Path)
		fmt.Fprint(w, `{"results":[{"id":"home","content":"Home task","project_id":"home"}],"next_cursor":null}`)
	}))
	t.Cleanup(server.Close)
	return Environment{Getenv: func(key string) string {
		switch key {
		case "TODOIST_TOKEN":
			return "synthetic-token"
		case "TODOIST_BASE_URL":
			return server.URL
		}
		return ""
	}}
}

func TestCompletedTaskListRejectsIgnoredSelectors(t *testing.T) {
	env := unexpectedTaskListRequests(t)
	for _, command := range [][]string{{"task", "list", "--completed"}, {"completed"}} {
		for _, selector := range []string{"--id=t1", "--label=work", "--preset=today", "--label="} {
			t.Run(strings.Join(command, " ")+"/"+selector, func(t *testing.T) {
				args := append(command, selector, "--json", "--no-input")
				code, out, errOut := executeAuthorizationWithEnvironment(t, filepath.Join(t.TempDir(), "config.json"), env, args...)
				name, _, _ := strings.Cut(selector, "=")
				if code != exitUsage || out != "" || !strings.Contains(errOut, name) || !strings.Contains(errOut, "--completed") || !strings.Contains(errOut, "--filter") {
					t.Fatalf("unsupported selection must fail with filter guidance: exit=%d stdout=%s stderr=%s", code, out, errOut)
				}
			})
		}
	}
}

func TestCompletedSelectorRejectedBeforeAuth(t *testing.T) {
	env := Environment{Getenv: func(string) string { return "" }}
	code, out, errOut := executeAuthorizationWithEnvironment(t, filepath.Join(t.TempDir(), "config.json"), env,
		"completed", "--label", "work", "--no-input")
	if code != exitUsage || out != "" || !strings.Contains(errOut, "--label") {
		t.Fatalf("expected selector error before authentication: exit=%d stdout=%s stderr=%s", code, out, errOut)
	}
}

func TestFilteredTaskListRejectsIgnoredSelectors(t *testing.T) {
	env := unexpectedTaskListRequests(t)
	for _, filterFlag := range []string{"--filter", "--preset"} {
		for _, selector := range []string{"--project", "--section", "--parent", "--label", "--id"} {
			t.Run(filterFlag+"/"+selector, func(t *testing.T) {
				code, out, errOut := executeAuthorizationWithEnvironment(t, filepath.Join(t.TempDir(), "config.json"), env,
					"task", "list", filterFlag, "today", selector, "work", "--all", "--sort", "priority", "--json", "--no-input")
				if code != exitUsage || out != "" || !strings.Contains(errOut, "cannot be combined") || !strings.Contains(errOut, selector) {
					t.Fatalf("unsupported selection must not return broader tasks: exit=%d stdout=%s stderr=%s", code, out, errOut)
				}
			})
		}
	}
}
