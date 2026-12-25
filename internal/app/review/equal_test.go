package review

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestEqual(t *testing.T) {
	field := func(raw string) Snapshot { return Snapshot{"x": json.RawMessage(raw)} }
	for _, tc := range []struct {
		name string
		a, b Snapshot
		want bool
	}{
		{"nil map", nil, Snapshot{}, false},
		{"nil raw", Snapshot{"x": nil}, field("null"), true},
		{"invalid empty", Snapshot{"x": nil}, field(""), false},
		{"missing", field("null"), Snapshot{"y": nil}, false},
		{"extra", field("1"), Snapshot{"x": []byte("1"), "y": nil}, false},
		{"indent", field("[\n  1, 2\n]"), field("[1,2]"), true},
		{"order and numbers", field(`{"x":1.0,"y":2}`), field(`{"y":2,"x":1}`), true},
		{"escaped", field(`"\u00e9"`), field(`"é"`), true},
		{"string spaces", field(`[ "a b" ]`), field(`["ab"]`), false},
		{"invalid spaces", field("[1 2]"), field("[12]"), false},
		{"array order", field("[1,2]"), field("[2,1]"), false},
		{"conflict after indent", Snapshot{"labels": []byte("[ 1 ]"), "checked": []byte("true")}, Snapshot{"labels": []byte("[1]"), "checked": []byte("false")}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if Equal(tc.a, tc.b) != tc.want || Equal(tc.b, tc.a) != tc.want {
				t.Fatalf("want equality %v in both directions", tc.want)
			}
		})
	}
}

func TestEqualAllocations(t *testing.T) {
	a, b := comparisonPair(t, "Draft", false)
	if n := testing.AllocsPerRun(100, func() {
		if !Equal(a, b) {
			t.Fatal("unchanged snapshot")
		}
	}); n != 0 {
		t.Fatalf("identical fields allocated %.0f times", n)
	}
}

func comparisonPair(t testing.TB, description string, nested bool) (Snapshot, Snapshot) {
	t.Helper()
	fields := `"labels":[],"due":null`
	if nested {
		fields = `"labels":["work","docs"],"due":{"date":"2026-12-30","string":"Dec 30","is_recurring":false}`
	}
	raw := []byte(`{"id":"123456789","content":"Draft release notes","description":"` + description + `","priority":3,"project_id":"123","checked":false,"updated_at":"2026-12-01T10:00:00Z",` + fields + `}`)
	var saved, current Snapshot
	if err := json.Unmarshal(raw, &current); err != nil {
		t.Fatal(err)
	}
	data, err := json.MarshalIndent(current, "        ", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(data, &saved); err != nil {
		t.Fatal(err)
	}
	return saved, current
}

func BenchmarkEqual(b *testing.B) {
	long := strings.Repeat("Review all changes. ", 100)
	for _, tc := range []struct {
		name, description string
		nested, changed   bool
	}{
		{"short", "", false, false},
		{"long", long, false, false},
		{"cjk4000", strings.Repeat("确认修改。", 800), false, false},
		{"nested", long, true, false},
		{"changed", long, true, true},
	} {
		b.Run(tc.name, func(b *testing.B) {
			saved, current := comparisonPair(b, tc.description, tc.nested)
			if tc.changed {
				current["content"] = bytes.Replace(current["content"], []byte("Draft"), []byte("Publish"), 1)
			}
			b.ReportAllocs()
			for b.Loop() {
				if Equal(saved, current) == tc.changed {
					b.Fatal("unexpected comparison")
				}
			}
		})
	}
}

func FuzzEqual(f *testing.F) {
	f.Add([]byte("[ 1, 2 ]"), []byte("[1,2]"))
	f.Add([]byte(`{"a":1,"b":2}`), []byte(`{"b":2,"a":1}`))
	f.Add([]byte("1 2"), []byte("12"))
	f.Fuzz(func(t *testing.T, x, y []byte) {
		a, b := Snapshot{"due": x}, Snapshot{"due": y}
		if Equal(a, b) != equalCanonical(a, b) {
			t.Fatalf("comparison diverged for %q and %q", x, y)
		}
	})
}
