package cli

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/agisilaos/todoist-cli/internal/api"
	"github.com/agisilaos/todoist-cli/internal/app/notifications"
	"github.com/agisilaos/todoist-cli/internal/app/stats"
	"github.com/agisilaos/todoist-cli/internal/output"
)

type rejectLine string

func (match rejectLine) Write(p []byte) (int, error) {
	if strings.Contains(string(p), string(match)) {
		return 0, io.ErrClosedPipe
	}
	return len(p), nil
}

func TestReportFailuresReachCaller(t *testing.T) {
	for _, tc := range []struct {
		name, match string
		run         func(*Context) error
	}{
		{"completion", "todoist", func(c *Context) error { return completionCommand(c, []string{"bash"}) }},
		{"examples", "Examples", agentExamples},
		{"cron", "todoist", func(c *Context) error {
			return agentSchedulePrint(c, []string{"--weekly", "sat 09:00", "--cron", "--bin", "todoist"})
		}},
		{"plist", "plist", func(c *Context) error { return agentSchedulePrint(c, []string{"--weekly", "sat 09:00"}) }},
		{"planner", "Planner command", func(c *Context) error { return agentPlanner(c, nil) }},
		{"status", "Planner:", func(c *Context) error { return writeAgentStatus(c, "", "", "", false, nil) }},
		{"preview", "Confirm:", func(c *Context) error { return writePlanPreview(c, Plan{}, true) }},
		{"plain task", "Content:", func(c *Context) error { c.Mode = output.ModePlain; return writeTaskView(c, api.Task{}, true) }},
		{"children", "Direct active children", func(c *Context) error {
			c.Mode = output.ModePlain
			return writeExpandedTaskView(c, api.Task{ID: "t1"}, false, taskSortOptions{})
		}},
		{"notice", "Received:", func(c *Context) error { return notificationView(c, []string{"n1"}) }},
		{"empty notices", "No notifications", func(c *Context) error { return writeNotificationList(c, notifications.ListResult{}) }},
		{"notice offset", "More available", func(c *Context) error {
			return writeNotificationList(c, notifications.ListResult{Items: []api.Notification{{ID: "n1"}}, HasMore: true})
		}},
		{"statistics", "Daily:", func(c *Context) error { return writeStatsSummary(c, stats.Summary{}) }},
		{"settings", "Notifications", func(c *Context) error { return writeSettings(c, api.UserSettings{}, "") }},
		{"activity", "No activity", func(c *Context) error { return writeActivityList(c, nil, "") }},
		{"doctor", "Summary:", func(c *Context) error { return writeDoctorReport(c, nil, 0, 0) }},
		{"dry run", "dry run:", func(c *Context) error { return writeDryRun(c, "test", nil) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, _ := captureTestContext(t, func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/tasks":
					io.WriteString(w, `{"results":[],"next_cursor":null}`)
				case "/sync":
					io.WriteString(w, `{"live_notifications":[{"id":"n1"}]}`)
				default:
					t.Errorf("unexpected request %s", r.URL)
				}
			})
			ctx.Stdout = rejectLine(tc.match)
			if err := tc.run(ctx); !errors.Is(err, io.ErrClosedPipe) {
				t.Fatalf("expected output failure, got %v", err)
			}
		})
	}
}
