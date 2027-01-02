package cli

import (
	"slices"
	"testing"
)

func TestGlobalArgumentStorage(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want []string
	}{
		{nil, []string{}},
		{[]string{"--json", "--profile", "work"}, []string{}},
		{[]string{"--profile", "work", "task", "list", "--json"}, []string{"task", "list"}},
		{[]string{"--", "task", "list", "--json"}, []string{"task", "list", "--json"}},
		{[]string{"task", "--", "list", "--json"}, []string{"task", "list", "--json"}},
		{[]string{"task", "--json", "view", "--", "-q"}, []string{"task", "view", "--", "-q"}},
		{[]string{"task", "--json", "add", "--content", "--", "-q", "--project", "--profile", "--no-input", "note"},
			[]string{"task", "add", "--content", "--", "--project", "--profile", "note"}},
	} {
		original := slices.Clone(tc.args)
		_, rest, err := parseGlobalFlags(tc.args, nil)
		if err != nil || rest == nil || !slices.Equal(rest, tc.want) {
			t.Fatalf("%q: got %q, %v; want %q", original, rest, err, tc.want)
		}
		// Appending downstream must never overwrite a skipped global.
		rest = append(rest, "extra")
		if !slices.Equal(tc.args, original) {
			t.Fatalf("caller arguments changed from %q to %q", original, tc.args)
		}
	}
}

func TestInterspersedArgumentStorage(t *testing.T) {
	for _, tc := range []struct {
		args     []string
		operands []string
		project  string
		all      bool
	}{
		{[]string{"-=x"}, []string{"-=x"}, "", false},
		{[]string{"--=x"}, []string{"--=x"}, "", false},
		{[]string{"-=x", "--", "b", "c"}, []string{"-=x", "b", "c"}, "", false},
		{[]string{"--project", "work", "--=x", "--", "-d"}, []string{"--=x", "-d"}, "work", false},
		{[]string{"--=x", "--all", "-=y"}, []string{"--=x", "-=y"}, "", true},
		{[]string{"-", ""}, []string{"-", ""}, "", false},
		{[]string{"--project", "--all", "a", "b"}, []string{"a", "b"}, "--all", false},
		{[]string{"a", "--", "b", "c"}, []string{"a", "b", "c"}, "", false},
		{[]string{"a", "--all", "b", "--project", "--", "c", "--", "--all", "-d"},
			[]string{"a", "b", "c", "--all", "-d"}, "--", true},
		{[]string{"--all", "-", "", "-project=home", "x", "--all=false", "y"},
			[]string{"-", "", "x", "y"}, "home", false},
	} {
		original := slices.Clone(tc.args)
		fs := newFlagSet("example")
		project := fs.String("project", "", "")
		all := fs.Bool("all", false, "")
		if err := parseFlagSetInterspersed(fs, tc.args); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(fs.Args(), tc.operands) || *project != tc.project || *all != tc.all {
			t.Errorf("%q: operands=%q project=%q all=%v", original, fs.Args(), *project, *all)
		}
		if !slices.Equal(tc.args, original) {
			t.Fatalf("caller arguments changed from %q to %q", original, tc.args)
		}
	}
}

func BenchmarkArgumentStorage(b *testing.B) {
	for _, tc := range []struct {
		name string
		args []string
	}{
		{"List", []string{"task", "list", "--filter", "today", "--json"}},
		{"Edit", []string{"--profile", "work", "task", "update", "--id", "42", "--content", "--json", "--dry-run"}},
		{"Mixed", []string{"task", "--profile", "work", "list", "--filter", "today", "--json", "--limit", "3"}},
		{"Help", []string{"task", "list", "--help"}},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				_, _, err := parseGlobalFlags(tc.args, nil)
				if err != nil {
					b.Fatal(err)
				}
			}
		})
	}
	for _, tc := range []struct {
		name string
		args []string
	}{
		{"Trailing", []string{"--project", "work", "buy", "milk"}},
		{"Interspersed", []string{"buy", "--project", "work", "milk", "--", "-today"}},
		{"Ordered", []string{"--project", "work"}},
	} {
		b.Run(tc.name, func(b *testing.B) {
			fs := newFlagSet("add")
			fs.String("project", "", "")
			b.ReportAllocs()
			for b.Loop() {
				if _, err := normalizeInterspersedArgs(fs, tc.args); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
