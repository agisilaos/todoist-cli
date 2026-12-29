package output

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestDetectMode(t *testing.T) {
	cases := []struct {
		name       string
		jsonFlag   bool
		plainFlag  bool
		ndjsonFlag bool
		stdoutTTY  bool
		wantMode   Mode
		wantErr    bool
	}{
		{"json wins", true, false, false, true, ModeJSON, false},
		{"plain flag", false, true, false, true, ModePlain, false},
		{"ndjson flag", false, false, true, true, ModeNDJSON, false},
		{"json and plain conflict", true, true, false, true, "", true},
		{"json and ndjson conflict", true, false, true, true, "", true},
		{"non-tty defaults to plain", false, false, false, false, ModePlain, false},
		{"tty defaults to human", false, false, false, true, ModeHuman, false},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			mode, err := DetectMode(tc.jsonFlag, tc.plainFlag, tc.ndjsonFlag, false, tc.stdoutTTY)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if mode != tc.wantMode {
				t.Fatalf("mode=%s, want %s", mode, tc.wantMode)
			}
		})
	}
}

func TestWriteJSONArrayValue(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteJSON(&buf, []string{"a", "b"}); err != nil {
		t.Fatalf("write json array: %v", err)
	}
	var got []string
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatalf("decode json array: %v", err)
	}
	if !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Fatalf("unexpected array: %#v", got)
	}
}

func TestWriteNDJSONTypedSlice(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteNDJSON(&buf, []string{"a", "b"}); err != nil {
		t.Fatalf("write ndjson slice: %v", err)
	}
	lines := bytes.Split(bytes.TrimSpace(buf.Bytes()), []byte("\n"))
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines, got %d", len(lines))
	}
	var first string
	if err := json.Unmarshal(lines[0], &first); err != nil {
		t.Fatalf("decode first line: %v", err)
	}
	if first != "a" {
		t.Fatalf("unexpected first value: %q", first)
	}
}

func TestDetectModePlainAndNDJSONConflict(t *testing.T) {
	if _, err := DetectMode(false, true, true, false, true); err == nil {
		t.Fatalf("expected conflict error")
	}
}

func TestWriteJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteJSON(&buf, map[string]any{"ok": true}); err != nil {
		t.Fatalf("WriteJSON: %v", err)
	}
	var got map[string]any
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatalf("decode json: %v", err)
	}
	if got["ok"] != true {
		t.Fatalf("unexpected payload: %#v", got)
	}
}

func TestWritePlain(t *testing.T) {
	var buf bytes.Buffer
	if err := WritePlain(&buf, [][]string{{"a", "b"}, {"c", "d"}}); err != nil {
		t.Fatalf("WritePlain: %v", err)
	}
	got := buf.String()
	if !strings.Contains(got, "a\tb") || !strings.Contains(got, "c\td") {
		t.Fatalf("unexpected plain output: %q", got)
	}
}

func TestWriteNDJSON(t *testing.T) {
	var buf bytes.Buffer
	items := []any{map[string]any{"id": "1"}, map[string]any{"id": "2"}}
	if err := WriteNDJSON(&buf, items); err != nil {
		t.Fatalf("WriteNDJSON: %v", err)
	}
	lines := bytes.Split(bytes.TrimSpace(buf.Bytes()), []byte("\n"))
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines, got %d", len(lines))
	}
}

func TestWriteTableWithSanitizationAndPadding(t *testing.T) {
	var buf bytes.Buffer
	headers := []string{"ID", "Title"}
	rows := [][]string{
		{"1", "Hello\tWorld"},
		{"22", "Line1\nLine2"},
	}
	if err := WriteTable(&buf, headers, rows); err != nil {
		t.Fatalf("WriteTable: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "Hello World") || !strings.Contains(out, "Line1 Line2") {
		t.Fatalf("expected sanitized cells, got %q", out)
	}
	if !strings.Contains(out, "ID  Title") {
		t.Fatalf("expected header row, got %q", out)
	}
}

func TestWriteTableNoColumns(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteTable(&buf, nil, nil); err != nil {
		t.Fatalf("WriteTable: %v", err)
	}
	if buf.Len() != 0 {
		t.Fatalf("expected empty output, got %q", buf.String())
	}
}

func TestIsTTYForRegularFile(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "output-test-*")
	if err != nil {
		t.Fatalf("CreateTemp: %v", err)
	}
	defer f.Close()
	if IsTTY(f) {
		t.Fatalf("expected temp file to not be tty")
	}
}

func TestIsTTYForDevNull(t *testing.T) {
	f, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	if err != nil {
		t.Fatalf("open null device: %v", err)
	}
	t.Cleanup(func() { _ = f.Close() })
	if IsTTY(f) {
		t.Fatalf("expected %s to not be a terminal", os.DevNull)
	}
}

type failWriter struct{}

func (f failWriter) Write(_ []byte) (int, error) {
	return 0, errors.New("write fail")
}

func TestWritePlainPropagatesWriterError(t *testing.T) {
	err := WritePlain(failWriter{}, [][]string{{"a"}})
	if err == nil {
		t.Fatalf("expected writer error")
	}
}

func TestWriteNDJSONPropagatesWriterError(t *testing.T) {
	err := WriteNDJSON(failWriter{}, []any{"a"})
	if err == nil {
		t.Fatalf("expected writer error")
	}
}

func TestWriteTableUsesTrimmedRuneWidths(t *testing.T) {
	var out bytes.Buffer
	rows := [][]string{{"\u2002界\tA\n", "1"}, {"\tB\r\nC\u00a0", "2"}, {"🙂", "3"}, {"  ", "4"}}
	if err := WriteTable(&out, nil, rows); err != nil {
		t.Fatal(err)
	}
	const want = "界 A   1\nB  C  2\n🙂     3\n      4\n"
	if out.String() != want {
		t.Fatalf("got %q, want %q", out.String(), want)
	}
}
func TestProjectedRowsMatchMaterializedOutput(t *testing.T) {
	rows := [][]string{{"one", "two\nλ"}, {"", "🙂", "third"}, {" tail "}, {}, {"a\tb", "\r"}}
	for _, mode := range []Mode{ModeHuman, ModePlain} {
		for n := 0; n <= len(rows); n++ {
			var want, got bytes.Buffer
			headers := []string{"A", "B"}
			var err error
			if mode == ModePlain {
				err = WritePlain(&want, rows[:n])
			} else {
				err = WriteTable(&want, headers, rows[:n])
			}
			if err != nil {
				t.Fatal(err)
			}
			calls := 0
			err = WriteRows(&got, mode, headers, n, func(dst []string, i int) []string {
				if i != calls || len(dst) != 0 {
					t.Fatalf("row %d: calls %d, dst %q", i, calls, dst)
				}
				calls++
				return append(dst, rows[i]...)
			})
			if err != nil || calls != n || got.String() != want.String() {
				t.Fatalf("%v/%d: %v, got %q want %q", mode, n, err, got.String(), want.String())
			}
		}
	}
}

func TestPlainRowsStopAtFirstFailure(t *testing.T) {
	calls := 0
	err := WriteRows(failWriter{}, ModePlain, []string{"ID"}, 5, func(dst []string, i int) []string { calls++; return append(dst, "1") })
	if err == nil || calls != 1 {
		t.Fatalf("err=%v calls=%d", err, calls)
	}
}

type shortTableWriter struct{ remaining int }

func (w *shortTableWriter) Write(b []byte) (int, error) {
	if w.remaining == 0 {
		return len(b) - 1, nil
	}
	w.remaining--
	return len(b), nil
}

func TestTableReportsShortWrites(t *testing.T) {
	for i := range 3 {
		err := WriteTable(&shortTableWriter{i}, []string{"ID"}, [][]string{{"one"}})
		if !errors.Is(err, io.ErrShortWrite) {
			t.Fatalf("write %d: %v", i, err)
		}
	}
}
