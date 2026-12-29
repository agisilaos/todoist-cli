package cli

import (
	"encoding/json"
	"testing"

	"github.com/agisilaos/todoist-cli/internal/api"
)

func TestSortMixedExactOrder(t *testing.T) {
	var tasks []api.Task
	if err := json.Unmarshal([]byte(`[
{"id":"z","child_order":9007199254740993},
{"id":"m"},
{"id":"a","child_order":1e2},
{"id":"x","child_order":-1},
{"id":"a","child_order":0},
{"id":"q","child_order":9007199254740992.0},
{"id":"b","child_order":100},
{"id":"c","child_order":99999999999999999999}
]`), &tasks); err != nil {
		t.Fatal(err)
	}
	for direction, want := range map[string]string{"asc": "xaabqzcm", "desc": "czqabaxm"} {
		if err := (taskSortOptions{key: "order", direction: direction}).apply(tasks); err != nil {
			t.Fatal(err)
		}
		got := ""
		for i := range tasks {
			got += tasks[i].ID
		}
		if got != want {
			t.Errorf("%s order %s, want %s", direction, got, want)
		}
	}
}
