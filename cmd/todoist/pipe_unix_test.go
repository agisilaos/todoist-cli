//go:build unix

package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"testing"
)

func TestClosedStdout(t *testing.T) {
	if os.Getenv("TODOIST_TEST_CLOSED_STDOUT") == "1" {
		os.Args = []string{"todoist", "--version"}
		main()
		return
	}
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	var diagnostic bytes.Buffer
	child := exec.Command(os.Args[0], "-test.run=^TestClosedStdout$")
	child.Env = append(os.Environ(), "TODOIST_TEST_CLOSED_STDOUT=1")
	child.Stdout = w
	child.Stderr = &diagnostic
	err = child.Run()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 1 || !bytes.Contains(diagnostic.Bytes(), []byte("stdout")) {
		t.Fatalf("%v: %s", err, diagnostic.String())
	}
}
