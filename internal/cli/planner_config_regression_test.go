package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestPlannerSetPreservesUserConfiguration(t *testing.T) {
	root := t.TempDir()
	project := filepath.Join(root, "project")
	if err := os.Mkdir(project, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "config.json")
	initial := `{"default_profile":"personal","timeout_seconds":10,"future_setting":{"enabled":true},"PLANNER_CMD":"old"}`
	if err := os.WriteFile(path, []byte(initial), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, ".todoist.json"), []byte(`{"default_profile":"work","default_inbox_due":"tomorrow"}`), 0600); err != nil {
		t.Fatal(err)
	}
	env := Environment{Getenv: func(key string) string {
		switch key {
		case "TODOIST_TOKEN":
			return "synthetic-planner-config-token"
		case "TODOIST_TIMEOUT":
			return "27"
		default:
			return ""
		}
	}}
	t.Chdir(project)
	var out, errOut bytes.Buffer
	code := executeTestWithEnvironment([]string{"--config", path, "agent", "planner", "--set", "--cmd", "cat", "--json"}, &out, &errOut, env)
	if code != 0 {
		t.Fatalf("set planner exit=%d stderr=%s", code, errOut.String())
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"default_profile": "personal", "timeout_seconds": float64(10), "future_setting": map[string]any{"enabled": true}, "planner_cmd": "cat"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("setting planner changed unrelated user configuration: got %s; want only planner_cmd=cat with personal profile and original fields", data)
	}
	t.Chdir(root)
	out.Reset()
	errOut.Reset()
	code = executeTestWithEnvironment([]string{"--config", path, "profile", "current", "--json"}, &out, &errOut, env)
	if code != 0 {
		t.Fatalf("inspect profile exit=%d stderr=%s", code, errOut.String())
	}
	var current struct {
		SelectedProfile string `json:"selected_profile"`
	}
	if err := json.Unmarshal(out.Bytes(), &current); err != nil {
		t.Fatal(err)
	}
	if current.SelectedProfile != "personal" {
		t.Errorf("profile outside project=%q, want personal", current.SelectedProfile)
	}
}

func TestPlannerInspectionReportsEnvironmentOverride(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, []byte(`{"planner_cmd":"configured-planner"}`), 0600); err != nil {
		t.Fatal(err)
	}
	env := Environment{Getenv: func(key string) string {
		if key == "TODOIST_PLANNER_CMD" {
			return "environment-planner"
		}
		return ""
	}}
	for _, command := range [][]string{{"planner"}, {"agent", "planner"}} {
		for _, mode := range []string{"--json", "--ndjson"} {
			args := append([]string{"--config", path, mode}, command...)
			var out, errOut bytes.Buffer
			code := executeTestWithEnvironment(args, &out, &errOut, env)
			if code != 0 {
				t.Fatalf("%v exit=%d stderr=%s", args, code, errOut.String())
			}
			var result struct {
				Command string `json:"planner_cmd"`
				Source  string `json:"source"`
			}
			if err := json.Unmarshal(out.Bytes(), &result); err != nil {
				t.Fatal(err)
			}
			if result.Command != "environment-planner" || result.Source != "env" {
				t.Errorf("%v shows command=%q source=%q, want environment-planner from env", args, result.Command, result.Source)
			}
		}
	}
}

func TestPlannerCommandRequiresSet(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	path := filepath.Join(dir, "config.json")
	env := Environment{Getenv: func(string) string { return "" }}
	for _, command := range [][]string{{"planner"}, {"agent", "planner"}} {
		for _, mode := range []string{"--json", "--ndjson"} {
			for _, flags := range [][]string{{"--cmd", "test"}, {"--cmd="}} {
				args := append([]string{mode}, command...)
				args = append(args, flags...)
				code, out, errOut := executeAuthorizationWithEnvironment(t, path, env, args...)
				var failure struct{ Error string }
				if code != exitUsage || out != "" || json.Unmarshal([]byte(errOut), &failure) != nil || failure.Error != "--cmd requires --set" {
					t.Errorf("%v: exit=%d stdout=%q stderr=%q", args, code, out, errOut)
				}
			}
		}
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
		t.Fatalf("unexpected configuration changes: entries=%v err=%v", entries, err)
	}
}
