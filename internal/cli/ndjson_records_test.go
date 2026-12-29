package cli

import (
	"bytes"
	"testing"

	"github.com/agisilaos/todoist-cli/internal/api"
	"github.com/agisilaos/todoist-cli/internal/app/settings"
	"github.com/agisilaos/todoist-cli/internal/output"
)

func checkRecordEncoding[T any](t *testing.T, item T) {
	t.Helper()
	var zero T
	records := []T{zero, item}
	var want, got bytes.Buffer
	if err := output.WriteNDJSON(&want, records); err != nil {
		t.Fatal(err)
	}
	if err := output.WriteNDJSONRecords(&got, records); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got.Bytes(), want.Bytes()) {
		t.Errorf("%T: got %q want %q", item, got.String(), want.String())
	}
}

func TestListRecordEncodingMatchesValues(t *testing.T) {
	const text = "line\n<&>λ"
	checkRecordEncoding(t, api.ActivityEvent{EventType: text})
	checkRecordEncoding(t, api.Comment{Content: text})
	checkRecordEncoding(t, api.Filter{Query: text})
	checkRecordEncoding(t, api.Label{Name: text})
	checkRecordEncoding(t, api.Notification{Type: text})
	checkRecordEncoding(t, api.Project{Name: text})
	checkRecordEncoding(t, api.Reminder{Due: &api.ReminderDue{Date: text}})
	checkRecordEncoding(t, api.Section{Name: text})
	checkRecordEncoding(t, settings.Theme{Label: text})
	checkRecordEncoding(t, api.Collaborator{Name: text})
	checkRecordEncoding(t, api.Workspace{Name: text})
	checkRecordEncoding(t, skillListItem{Status: text})
}
