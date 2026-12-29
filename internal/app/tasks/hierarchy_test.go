package tasks

import (
	"encoding/json"
	"testing"

	"github.com/agisilaos/todoist-cli/internal/api"
)

func TestCycleBeyondSelectedAncestorTakesPrecedence(t *testing.T) {
	var chain map[string]api.Task
	if err := json.Unmarshal([]byte(`{"a":{"id":"a","parent_id":"b"},"b":{"id":"b","parent_id":"c"},"c":{"id":"c","parent_id":"c"}}`), &chain); err != nil {
		t.Fatal(err)
	}
	err := CheckHierarchySelection([]api.Task{chain["a"], chain["b"]}, "", func(id string) (api.Task, error) { return chain[id], nil })
	if err == nil || err.Error() != "task ancestry cycle" {
		t.Fatalf("expected cycle, got %v", err)
	}
}
