package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/agisilaos/todoist-cli/internal/output"
)

type failedOutput struct {
	calls int
	short bool
}

func (w *failedOutput) Write(p []byte) (int, error) {
	w.calls++
	if w.short {
		return 0, nil
	}
	return 0, errors.New("private writer details")
}

func TestIgnoredOutputErrorsFailCommand(t *testing.T) {
	t.Setenv("TODOIST_TOKEN", "synthetic")
	for _, args := range [][]string{{"--version"}, {"help", "task", "add"}, {"auth", "status"}, {"profile", "current"}, {"profile", "list"}} {
		for _, short := range []bool{false, true} {
			out := &failedOutput{short: short}
			var diagnostic bytes.Buffer
			code := executeTest(args, out, &diagnostic)
			if code != exitError || out.calls != 1 || !strings.Contains(diagnostic.String(), "stdout") || strings.Contains(diagnostic.String(), "private writer details") {
				t.Errorf("%v short=%v: code %d, writes %d, stderr %q", args, short, code, out.calls, diagnostic.String())
			}
		}
	}
}

func TestLostReceiptDoesNotRepeatMutation(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Method != "DELETE" || r.URL.Path != "/labels/123" {
			t.Errorf("%s %s", r.Method, r.URL)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	t.Setenv("TODOIST_TOKEN", "synthetic")
	var diagnostic bytes.Buffer
	code := executeTest([]string{"--base-url", server.URL, "--force", "label", "delete", "--id", "123"}, &failedOutput{}, &diagnostic)
	if code != exitError || calls.Load() != 1 || !strings.Contains(diagnostic.String(), "before retrying") {
		t.Fatalf("code %d, requests %d, stderr %q", code, calls.Load(), diagnostic.String())
	}
}

func TestOutputFailurePreservesPrimaryError(t *testing.T) {
	t.Setenv("TODOIST_TOKEN", "")
	var diagnostic bytes.Buffer
	code := executeTest([]string{"profile", "current"}, &failedOutput{}, &diagnostic)
	if code != exitNotFound || strings.Contains(diagnostic.String(), "stdout") {
		t.Fatalf("%d: %s", code, diagnostic.String())
	}
}

func TestCheckedOutputErrorIsSafeJSON(t *testing.T) {
	var diagnostic bytes.Buffer
	code := executeTest([]string{"--json", "settings", "themes"}, &failedOutput{}, &diagnostic)
	var envelope struct {
		Code  string
		Error string
	}
	if code != exitError || json.Unmarshal(diagnostic.Bytes(), &envelope) != nil || envelope.Code != "OUTPUT_WRITE_FAILED" || envelope.Error != errStdout.Error() {
		t.Fatalf("%d: %s", code, diagnostic.String())
	}
}

func TestLostJSONDoesNotMaskProfileError(t *testing.T) {
	t.Setenv("TODOIST_TOKEN", "")
	var diagnostic bytes.Buffer
	code := executeTest([]string{"--json", "profile", "current"}, &failedOutput{}, &diagnostic)
	var envelope struct{ Code string }
	if code != exitNotFound || json.Unmarshal(diagnostic.Bytes(), &envelope) != nil || envelope.Code != "PROFILE_NOT_FOUND" {
		t.Fatalf("%d: %s", code, diagnostic.String())
	}
}

func TestLostJSONDoesNotMaskIncompleteWrites(t *testing.T) {
	ctx := &Context{Mode: output.ModeJSON, Stdout: &failedOutput{}}
	cause := errors.New("update rejected")
	if err := writePartialTaskEdit(ctx, "123", nil, cause); !errors.Is(err, cause) || !strings.Contains(err.Error(), "inspect id:123") {
		t.Errorf("partial: %v", err)
	}
	if err := writeTaskBatch(ctx, "today", "task move", nil, cause); err == nil || !strings.Contains(err.Error(), "task batch incomplete; report delivery failed") {
		t.Errorf("batch: %v", err)
	}
}
