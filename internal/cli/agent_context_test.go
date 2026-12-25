package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"

	"github.com/agisilaos/todoist-cli/internal/api"
)

func TestParseDays(t *testing.T) {
	val, err := parseDays("7d")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if val != 7 {
		t.Fatalf("expected 7, got %d", val)
	}
}

func TestAgentPlannerCompletedContextRespectsScope(t *testing.T) {
	for _, tc := range []struct {
		name, project, label string
		want                 []string
	}{
		{"project", "Work", "", []string{"work-urgent", "work-other"}},
		{"label", "", "urgent", []string{"work-urgent", "home-urgent"}},
		{"both", "Work", "urgent", []string{"work-urgent"}},
		{"unscoped", "", "", []string{"work-urgent", "work-other", "home-urgent"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			flags := []string{"--context-completed", "7d"}
			if tc.project != "" {
				flags = append(flags, "--context-project", tc.project)
			}
			if tc.label != "" {
				flags = append(flags, "--context-label", tc.label)
			}
			request := captureAgentPlannerRequest(t, flags...)
			got := make([]string, 0, len(request.Context.CompletedTasks))
			for _, task := range request.Context.CompletedTasks {
				got = append(got, task.(map[string]any)["id"].(string))
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("completed planner tasks = %v, want scoped tasks %v", got, tc.want)
			}
		})
	}
}

func captureAgentPlannerRequest(t *testing.T, flags ...string) PlannerRequest {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("external planners currently require /bin/sh")
	}
	dir := t.TempDir()
	capturePath := filepath.Join(dir, "planner-request.json")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "no mutations allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/projects":
			fmt.Fprint(w, `{"results":[{"id":"work","name":"Work"},{"id":"home","name":"Home"}]}`)
		case "/sections":
			fmt.Fprint(w, `{"results":[]}`)
		case "/labels":
			fmt.Fprint(w, `{"results":[{"id":"label-urgent","name":"urgent"}]}`)
		case "/tasks":
			fmt.Fprint(w, `{"results":[{"id":"active-urgent","content":"Active","project_id":"work","labels":["urgent"]}]}`)
		case "/tasks/completed/by_completion_date":
			fmt.Fprint(w, `{"items":[{"id":"work-urgent","content":"One","project_id":"work","labels":["urgent"]},{"id":"work-other","content":"Two","project_id":"work","labels":["other"]},{"id":"home-urgent","content":"Three","project_id":"home","labels":["urgent"]}]}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	planner := "cat > " + shellEscape(capturePath) + `; printf '%s' '{"version":1,"confirm_token":"capture","actions":[]}'`
	args := []string{"--config", filepath.Join(dir, "config.json"), "--base-url", server.URL, "--json", "agent", "plan", "Capture context", "--planner", planner}
	args = append(args, flags...)
	var out, diagnostic bytes.Buffer
	code := executeTestWithEnvironment(args, &out, &diagnostic, Environment{Getenv: func(key string) string {
		if key == "TODOIST_TOKEN" {
			return "synthetic"
		}
		return ""
	}})
	if code != 0 {
		t.Fatalf("planner exited %d: %s", code, diagnostic.String())
	}
	data, err := os.ReadFile(capturePath)
	if err != nil {
		t.Fatal(err)
	}
	var request PlannerRequest
	if err := json.Unmarshal(data, &request); err != nil {
		t.Fatal(err)
	}
	return request
}

func TestAgentPlannerResolvedLabelScopesTasks(t *testing.T) {
	for _, label := range []string{"urgent", "urgen", "label-urgent"} {
		t.Run(label, func(t *testing.T) {
			request := captureAgentPlannerRequest(t, "--context-label", label, "--fuzzy", "--context-completed", "7d")
			if len(request.Context.Labels) != 1 || request.Context.Labels[0].(map[string]any)["name"] != "urgent" {
				t.Fatalf("label did not resolve to urgent: %+v", request.Context.Labels)
			}
			if len(request.Context.ActiveTasks) != 1 || request.Context.ActiveTasks[0].(map[string]any)["id"] != "active-urgent" {
				t.Errorf("resolved label lost matching active task: %+v", request.Context.ActiveTasks)
			}
			var completed []string
			for _, task := range request.Context.CompletedTasks {
				completed = append(completed, task.(map[string]any)["id"].(string))
			}
			if !reflect.DeepEqual(completed, []string{"work-urgent", "home-urgent"}) {
				t.Errorf("resolved label lost matching completed tasks: %v", completed)
			}
		})
	}
}

func TestFilterProjectIDsUnknown(t *testing.T) {
	ctx := &Context{}
	projects := []api.Project{{ID: "1", Name: "Work"}}
	_, err := filterProjectIDs(ctx, projects, []string{"Nope"})
	if err == nil {
		t.Fatalf("expected error for unknown project")
	}
}

func TestFilterActiveTasksForContext(t *testing.T) {
	tasks := []api.Task{
		{ID: "t1", Content: "A", ProjectID: "p1", Labels: []string{"urgent"}},
		{ID: "t2", Content: "B", ProjectID: "p2", Labels: []string{"chore"}},
		{ID: "t3", Content: "C", ProjectID: "p1", Labels: []string{"chore"}},
	}
	projectIDs := map[string]struct{}{"p1": {}}
	got := filterActiveTasksForContext(tasks, projectIDs, []string{"urgent"})
	if len(got) != 1 || got[0].(api.Task).ID != "t1" {
		t.Fatalf("unexpected filtered tasks: %#v", got)
	}
}

func TestFilterActiveTasksForContextCapsAt50(t *testing.T) {
	tasks := make([]api.Task, 0, 60)
	for i := 0; i < 60; i++ {
		tasks = append(tasks, api.Task{ID: time.Now().Add(time.Duration(i) * time.Second).Format("150405.000")})
	}
	got := filterActiveTasksForContext(tasks, nil, nil)
	if len(got) != 50 {
		t.Fatalf("expected cap at 50, got %d", len(got))
	}
}

func TestPlannerTaskLimitAfterFiltering(t *testing.T) {
	tasks := make([]api.Task, 480)
	for i := range tasks {
		tasks[i] = api.Task{ID: fmt.Sprint(i), ProjectID: "other"}
		if i%2 == 0 {
			tasks[i].ProjectID = "work"
		}
		if i%3 == 0 {
			tasks[i].Labels = []string{"other", " UrGENT "}
		}
	}
	projects := map[string]struct{}{"work": {}}
	labels := []string{" ", "urgent"}
	active := filterActiveTasksForContext(tasks, projects, labels)
	completed := filterTasksForContext(tasks, projects, labels, len(tasks))
	if len(active) != 50 || len(completed) != 80 {
		t.Fatalf("active=%d completed=%d", len(active), len(completed))
	}
	for i, item := range completed {
		task := item.(api.Task)
		if task.ID != fmt.Sprint(6*i) || (i < 50 && active[i].(api.Task).ID != task.ID) {
			t.Fatalf("wrong task at %d: %s", i, task.ID)
		}
	}
}

func TestPlannerActiveTaskAllocations(t *testing.T) {
	tasks := make([]api.Task, 1000)
	for i := range tasks {
		tasks[i].Labels = []string{"URGENT"}
	}
	allocs := func(n int) float64 {
		return testing.AllocsPerRun(10, func() { _ = filterActiveTasksForContext(tasks[:n], nil, []string{"urgent"}) })
	}
	if small, large := allocs(50), allocs(1000); large > small+1 {
		t.Fatalf("allocations grew after 50 matches: %.0f to %.0f", small, large)
	}
}

func BenchmarkPlannerActiveTasks(b *testing.B) {
	for _, n := range []int{50, 1000, 10000} {
		tasks := make([]api.Task, n)
		for i := range tasks {
			tasks[i].ID = fmt.Sprint(i)
			tasks[i].Labels = []string{"Urgent"}
		}
		ctx := cachedReferenceContext(tasks)
		for _, tc := range []struct {
			name   string
			labels []string
		}{{"all", nil}, {"label", []string{"urgent"}}, {"miss", []string{"other"}}} {
			b.Run(fmt.Sprintf("%d/%s", n, tc.name), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					snapshot, err := activeTaskSnapshot(ctx)
					if err != nil {
						b.Fatal(err)
					}
					_ = filterActiveTasksForContext(snapshot, nil, tc.labels)
				}
			})
		}
	}
}
