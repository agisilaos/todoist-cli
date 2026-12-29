package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/agisilaos/todoist-cli/internal/api"
	"github.com/agisilaos/todoist-cli/internal/output"
)

func TestPageOwnershipAndEmptyCollections(t *testing.T) {
	ctx, _ := captureTestContext(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("cursor") {
		case "start":
			io.WriteString(w, `{"results":["one"],"next_cursor":"more"}`)
		case "more":
			io.WriteString(w, `{"results":["two"]}`)
		default:
			io.WriteString(w, `{"results":null}`)
		}
	})
	q := url.Values{"cursor": {"start"}}
	items, cursor, err := fetchPaginated[string](ctx, "/tasks", q, true)
	if err != nil || cursor != "" || !slices.Equal(items, []string{"one", "two"}) || q.Get("cursor") != "start" {
		t.Fatalf("%v %q %v %v", items, cursor, q, err)
	}
	items, _, err = fetchPaginated[string](ctx, "/tasks", nil, false)
	if err != nil || items == nil || len(items) != 0 {
		t.Fatalf("non-nil empty collection required, got %#v %v", items, err)
	}
}

func TestListsSkipUnusedMetadata(t *testing.T) {
	ctx, _ := captureTestContext(t, func(w http.ResponseWriter, r *http.Request) { t.Errorf("unused lookup %s", r.URL) })
	if err := writeActivityList(ctx, []api.ActivityEvent{{ID: "event"}}, ""); err != nil {
		t.Fatal(err)
	}
	for _, rows := range [][]api.Task{nil, {{ID: "task", Content: "test"}}} {
		if err := writeTaskList(ctx, rows, "", true); err != nil {
			t.Fatal(err)
		}
	}
}

func TestTaskPermutationPreservesDuplicateOrder(t *testing.T) {
	var tasks []api.Task
	for i := range 137 {
		tasks = append(tasks, api.Task{ID: fmt.Sprintf("t%d", i*53%19), Content: fmt.Sprint(i)})
	}
	want := slices.Clone(tasks)
	slices.SortStableFunc(want, func(a, b api.Task) int { return strings.Compare(a.ID, b.ID) })
	if err := (taskSortOptions{key: "deadline"}).apply(tasks); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(tasks, want) {
		t.Fatal("sort lost a row or changed equal ID order")
	}
}

func TestTaskNDJSONMatchesMaterializedProjections(t *testing.T) {
	var tasks []api.Task
	if err := json.Unmarshal([]byte(`[{"id":"a","content":"a&b <c>","description":"one\ntwo","priority":4},{"id":"b","content":"第二","due":null}]`), &tasks); err != nil {
		t.Fatal(err)
	}
	for _, version := range []int{1, 2} {
		var got, want bytes.Buffer
		ctx := &Context{Stdout: &got, Stderr: io.Discard, Mode: output.ModeNDJSON, Global: GlobalOptions{TaskOutputVersion: version}}
		items := []any{taskResourceValue(ctx, tasks[0]), taskResourceValue(ctx, tasks[1])}
		if err := output.WriteNDJSON(&want, items); err != nil {
			t.Fatal(err)
		}
		if err := writeTaskNDJSON(ctx, tasks); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got.Bytes(), want.Bytes()) {
			t.Errorf("v%d: got %q, want %q", version, got.String(), want.String())
		}
	}
}
