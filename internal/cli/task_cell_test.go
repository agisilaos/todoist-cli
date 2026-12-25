package cli

import (
	"strings"
	"testing"
)

func TestTaskCell(t *testing.T) {
	for _, tc := range []struct {
		value string
		width int
		want  string
	}{
		{"abc", -1, ""}, {"abc", 0, ""}, {"abc", 2, "ab"}, {"abcde", 4, "a..."},
		{"\u2002\tHello\r\nworld\u00a0", 12, "Hello  world"},
		{"a\tbcd", 2, "a "}, {"a\tbcdef", 5, "a ..."},
		{"👋世界", 3, "👋世界"}, {"👋世界你好", 4, "👋..."},
		{"\xffa", 2, "\xffa"}, {"\xffab", 2, "�a"}, {"ab\xffcd", 4, "a..."},
	} {
		if got := taskCell(tc.value, tc.width); got != tc.want {
			t.Errorf("%q at width %d: got %q, want %q", tc.value, tc.width, got, tc.want)
		}
	}
}

func TestTaskCellAllocations(t *testing.T) {
	for _, tc := range []struct {
		value string
		limit float64
	}{
		{"Draft release notes", 0},
		{"Draft release notes " + strings.Repeat("确认修改。", 796), 1},
	} {
		var got string
		n := testing.AllocsPerRun(100, func() { got = taskCell(tc.value, 20) })
		if n > tc.limit {
			t.Errorf("cell %q allocated %.0f times, want at most %.0f", got, n, tc.limit)
		}
	}
}

func FuzzTaskCell(f *testing.F) {
	f.Add(" \tA界\r\nB 👋 \t", uint8(6))
	f.Add("\xffa\xffb", uint8(2))
	f.Fuzz(func(t *testing.T, value string, width uint8) {
		n := int(width)
		// Original order: replace controls, trim, then truncate by rune count.
		want := strings.TrimSpace(strings.NewReplacer("\n", " ", "\r", " ", "\t", " ").Replace(value))
		if runes := []rune(want); len(runes) > n {
			if n <= 3 {
				want = string(runes[:n])
			} else {
				want = string(runes[:n-3]) + "..."
			}
		}
		if got := taskCell(value, n); got != want {
			t.Fatalf("%q at width %d: got %q, want %q", value, n, got, want)
		}
	})
}

func BenchmarkTaskCell(b *testing.B) {
	for _, tc := range []struct{ name, value string }{
		{"short", "Draft release notes"},
		{"multiline", strings.Repeat("Discuss\tthis\nnext week ", 50)},
		{"ascii500", strings.Repeat("Review all changes. ", 25)},
		{"bilingual4000", "Draft release notes " + strings.Repeat("确认修改。", 796)},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				taskCell(tc.value, 20)
			}
		})
	}
}
