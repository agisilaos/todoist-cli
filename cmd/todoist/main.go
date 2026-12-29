package main

import (
	"os"
	"os/signal"
	"syscall"

	"github.com/agisilaos/todoist-cli/internal/cli"
)

func main() {
	// Let the CLI report EPIPE even when a mutation completed before the reader closed.
	signal.Notify(make(chan os.Signal, 1), syscall.SIGPIPE)
	os.Exit(cli.Execute(os.Args[1:], os.Stdout, os.Stderr))
}
