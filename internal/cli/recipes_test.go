package cli

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// Read examples must reach the intended endpoint and selection. Leave relative
// dates and pagination defaults free to vary.
var recipeReads = map[int]string{
	1: "/tasks?project_id=p100", 2: "/tasks?limit=25", 3: "/tasks?project_id=p200",
	4: "/tasks?section_id=s300", 5: "/tasks?parent_id=t101", 6: "/tasks?ids=t101",
	7: "/tasks?label=focus", 8: "/tasks/filter?query=p1 %26 (today | overdue)",
	9: "/tasks/filter?query=overdue", 10: "/tasks/filter?query=next 7 days",
	11: "/tasks", 12: "/tasks?project_id=p200", 13: "/tasks/filter?query=overdue | today",
	14: "/tasks?project_id=p200", 15: "/tasks?label=errands", 16: "/tasks/t101",
	17: "/tasks/completed/by_completion_date?since=2026-03-01&until=2026-03-07",
	18: "/tasks/completed/by_due_date?since=2026-03-01&until=2026-03-07",
	19: "/tasks/completed/by_completion_date?project_id=p200&since=2026-03-06&until=2026-03-07",
	20: "/tasks/completed/by_completion_date?since=2026-03-01&until=2026-03-07",
	21: "/activities?object_type=item&event_type=completed", 22: "/activities?object_type=note&parent_project_id=p200",
	23: "/activities?object_type=project&date_from=2026-03-01&date_to=2026-03-07", 24: "/activities?initiator_id=u401&limit=10",
	57: "/projects/archived", 58: "/projects/p200/collaborators", 59: "/sections?project_id=p200",
	68: "/labels", 77: "/comments?task_id=t101", 78: "/comments?project_id=p200",
}

func recipeNow() time.Time { return time.Date(2026, 3, 7, 12, 0, 0, 0, time.UTC) }

func recipeAPI(w http.ResponseWriter, r *http.Request, paginate bool, id int) {
	w.Header().Set("Content-Type", "application/json")
	switch r.URL.Path {
	case "/projects":
		fmt.Fprint(w, `{"results":[{"id":"p100","name":"Inbox","inbox_project":true},{"id":"997","name":"p100"},{"id":"999","name":"p201"}]}`)
	case "/tasks/t101":
		fmt.Fprint(w, `{"id":"t101","content":"* Note","project_id":"p200","section_id":"s300","parent_id":"t103"}`)
	case "/tasks/t102", "/tasks/t103":
		fmt.Fprintf(w, `{"id":%q,"project_id":"p200","section_id":"s300","parent_id":null}`, strings.TrimPrefix(r.URL.Path, "/tasks/"))
	case "/sync":
		fmt.Fprint(w, `{"filters":[{"id":"998","name":"f701","query":"p1"},{"id":"f701","name":"Demo","query":"today"}]}`)
	default:
		key := "results"
		if strings.HasPrefix(r.URL.Path, "/tasks/completed/") {
			key = "items"
		}
		name, next := "First", ""
		if r.URL.Query().Get("cursor") == "more" {
			name = "Second"
		} else if paginate {
			next = "more"
		}
		day := recipeNow()
		if id == 14 && name == "Second" {
			day = day.AddDate(0, 0, 10)
		}
		row := map[string]any{"id": name, "name": name, "event_type": name, "object_id": name, "content": name}
		if strings.HasPrefix(r.URL.Path, "/tasks") {
			row["due"] = map[string]string{"date": day.Format(time.DateOnly)}
			// Make the second page sort before the first for each explicit sort.
			if name == "First" {
				row["content"], row["priority"], row["child_order"] = "Zulu First", 1, 2
				row["deadline"] = map[string]string{"date": "2026-03-08"}
				row["updated_at"], row["completed_at"] = "2026-03-02T00:00:00Z", "2026-03-05T00:00:00Z"
			} else {
				row["content"], row["priority"], row["child_order"] = "Alpha Second", 4, 1
				row["deadline"] = map[string]string{"date": "2026-03-09"}
				row["updated_at"], row["completed_at"] = "2026-03-05T00:00:00Z", "2026-03-02T00:00:00Z"
			}
			if key != "items" {
				delete(row, "completed_at")
			}
		}
		if r.URL.Path == "/sections" {
			row["name"] = "s301"
			row["project_id"] = "p200"
		}
		json.NewEncoder(w).Encode(map[string]any{key: []any{row}, "next_cursor": next})
	}
}

func TestDocumentationRecipes(t *testing.T) {
	data, err := os.ReadFile("../../docs/recipes.md")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("TODOIST_TOKEN", "recipe-fixture")
	config := filepath.Join(t.TempDir(), "config.json")
	examples := strings.Split(string(data), "\n### ")[1:]
	if len(examples) != 100 {
		t.Fatalf("found %d recipes", len(examples))
	}
	for index, example := range examples {
		title, body, _ := strings.Cut(example, "\n")
		id := index + 1
		t.Run(title, func(t *testing.T) {
			if !strings.HasPrefix(title, fmt.Sprintf("%d. ", id)) {
				t.Fatal("unexpected recipe number")
			}
			_, block, ok := strings.Cut(body, "```sh\ntodoist ")
			command, rest, closed := strings.Cut(block, "\n```")
			if !ok || !closed || strings.Contains(command, "\n") {
				t.Fatal("expected a single todoist command")
			}
			// Recipes use space-separated words and double-quoted arguments only.
			parser := csv.NewReader(strings.NewReader(command))
			parser.Comma = ' '
			args, err := parser.Read()
			if err != nil {
				t.Fatal(err)
			}
			wantRead, read := recipeReads[id]
			if !read && !slices.Contains(args, "--dry-run") {
				t.Fatal("change examples must use --dry-run")
			}
			switch args[0] {
			case "task", "today", "upcoming", "inbox", "completed", "activity", "add", "project", "section", "label", "filter", "comment", "reminder", "settings", "stats":
			default:
				t.Fatal("unsupported cookbook command")
			}
			for _, arg := range args {
				flag, _, _ := strings.Cut(strings.TrimLeft(arg, "-"), "=")
				switch flag {
				case "base-url", "config", "profile", "token":
					t.Fatal("recipe must use fixture configuration")
				}
			}
			path, query, _ := strings.Cut(wantRead, "?")
			selection, err := url.ParseQuery(query)
			if err != nil {
				t.Fatal(err)
			}
			all := slices.Contains([]int{1, 4, 7, 8, 9, 11, 12, 13, 14, 15, 17, 18, 19, 20, 59, 68}, id)
			var matched atomic.Bool
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method == http.MethodPost && r.URL.Path == "/sync" {
					if err := r.ParseForm(); err != nil || len(r.PostForm) != 2 || r.PostForm.Get("resource_types") != `["filters"]` || r.PostForm.Get("sync_token") != "*" {
						t.Error("expected a read-only filter lookup")
					}
				} else if r.Method != http.MethodGet {
					t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
				}
				if r.URL.Path == path {
					matched.Store(true)
					q := r.URL.Query()
					if !all && q.Has("cursor") {
						t.Errorf("unexpected extra page: %s", r.URL)
					}
					for key := range selection {
						if q.Get(key) != selection.Get(key) {
							t.Errorf("want %s, got %s", wantRead, r.URL)
						}
					}
					if (id == 2 || id == 11) && q.Has("project_id") {
						t.Error("unexpected project scope")
					}
				}
				recipeAPI(w, r, r.URL.Path == path, id)
			}))
			defer server.Close()
			t.Setenv("TODOIST_BASE_URL", server.URL)
			code, out, stderr := executeAuthorizationWithEnvironment(t, config, Environment{Now: recipeNow}, append([]string{"--no-input"}, args...)...)
			if code != 0 {
				t.Fatalf("exit %d: %s", code, stderr)
			}
			if read {
				marker := "First"
				if id == 16 {
					marker = "* Note"
					var task struct {
						Reference struct {
							IsReference bool `json:"is_reference"`
						} `json:"reference_item"`
					}
					if json.Unmarshal([]byte(out), &task) != nil || !task.Reference.IsReference {
						t.Errorf("missing v2 reference evidence: %q", out)
					}
				}
				if !strings.Contains(out, marker) || (all && !strings.Contains(out, "Second")) {
					t.Errorf("missing rows: %q", out)
				}
				switch id {
				case 4, 9, 11, 12, 13, 15, 20:
					if strings.Index(out, "Second") > strings.Index(out, "First") {
						t.Errorf("unexpected sort order: %q", out)
					}
				case 2:
					if out != "First\n" {
						t.Errorf("expected one raw ID: %q", out)
					}
				case 59, 68:
					if out != "First\nSecond\n" {
						t.Errorf("expected both raw IDs: %q", out)
					}
				case 1:
					lines := strings.Split(strings.TrimSpace(out), "\n")
					if len(lines) != 2 || !json.Valid([]byte(lines[0])) || !json.Valid([]byte(lines[1])) {
						t.Errorf("invalid NDJSON: %q", out)
					}
				case 17:
					if !json.Valid([]byte(out)) {
						t.Errorf("invalid JSON: %q", out)
					}
				}
				if !matched.Load() {
					t.Fatalf("missing request for %s", wantRead)
				}
				return
			}
			_, payload, found := strings.Cut(rest, "Payload `")
			raw, _, end := strings.Cut(payload, "`")
			var expected any
			var preview struct {
				DryRun  bool `json:"dry_run"`
				Payload any
			}
			if !found || !end || json.Unmarshal([]byte(raw), &expected) != nil {
				t.Fatal("missing or invalid example payload")
			}
			if json.Unmarshal([]byte(out), &preview) != nil || !preview.DryRun || !reflect.DeepEqual(preview.Payload, expected) {
				t.Fatalf("expected dry run with %s, got %s", raw, out)
			}
		})
	}
}
