package cli

import (
	"bytes"
	"errors"
	"io"
	"sort"
	"testing"

	"github.com/agisilaos/todoist-cli/internal/output"
)

func TestSchemaCatalogAllocations(t *testing.T) {
	var out bytes.Buffer
	ctx := &Context{Stdout: &out}
	allocs := testing.AllocsPerRun(25, func() {
		out.Reset()
		if err := schemaCommand(ctx, nil); err != nil {
			t.Fatal(err)
		}
	})
	if out.Len() == 0 || allocs != 0 {
		t.Fatalf("catalog used %.0f allocations for %d bytes, want nonempty output in zero allocations after warmup", allocs, out.Len())
	}
}

func BenchmarkSchemaCommand(b *testing.B) {
	for _, name := range []string{"", "task_list_v2", "ids_only"} {
		var args []string
		if name != "" {
			args = []string{"--name", name}
		} else {
			name = "all"
		}
		b.Run(name, func(b *testing.B) {
			var out bytes.Buffer
			ctx := &Context{Stdout: &out}
			b.ReportAllocs()
			for b.Loop() {
				out.Reset()
				if err := schemaCommand(ctx, args); err != nil || out.Len() == 0 {
					b.Fatal("schema rendering failed", err)
				}
			}
		})
	}
}

// Compare with the encoder used by the original schema command, including
// indentation, array envelopes, escaping and the final newline.
func TestSchemaJSONOutput(t *testing.T) {
	definitions := schemaDefinitions()
	sort.Slice(definitions, func(i, j int) bool { return definitions[i].Name < definitions[j].Name })
	check := func(args []string, expected []schemaDef) {
		t.Helper()
		var want, got bytes.Buffer
		if err := output.WriteJSON(&want, expected); err != nil {
			t.Fatal(err)
		}
		if err := schemaCommand(&Context{Stdout: &got}, args); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got.Bytes(), want.Bytes()) {
			t.Fatalf("schema %v differs from the registered definitions", args)
		}
	}
	check(nil, definitions)
	check([]string{"--name="}, definitions)
	for _, def := range definitions {
		check([]string{"--name", def.Name}, []schemaDef{def})
	}
}

func TestSchemaCommandErrors(t *testing.T) {
	var out bytes.Buffer
	err := schemaCommand(&Context{Stdout: &out}, []string{"--name", "missing"})
	var usage *CodeError
	if !errors.As(err, &usage) || usage.Code != exitUsage || usage.Err.Error() != "unknown schema: missing" || out.Len() != 0 {
		t.Fatalf("unknown schema returned %v with output %q", err, out.String())
	}
	for _, args := range [][]string{nil, {"--name", "ids_only"}} {
		w := schemaErrorWriter{}
		if err := schemaCommand(&Context{Stdout: w}, args); !errors.Is(err, io.ErrClosedPipe) {
			t.Fatalf("schema %v write error = %v", args, err)
		}
	}
}

type schemaErrorWriter struct{}

func (schemaErrorWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
