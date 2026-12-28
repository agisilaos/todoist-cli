package cli

import "fmt"

func completedCommand(ctx *Context, args []string) error {
	if len(args) > 0 && (args[0] == "-h" || args[0] == "--help") {
		printCompletedHelp(ctx.Stdout)
		return nil
	}
	return taskList(ctx, append([]string{"--completed"}, args...))
}

func printCompletedHelp(out interface{ Write([]byte) (int, error) }) {
	fmt.Fprint(out, "Usage:\n  todoist completed [--completed-by completion|due] [--since <date>] [--until <date>] [--project <id|name>] [--section <id|name>] [--parent <id>] [--filter <query>] [--sort <key>] [--sort-order asc|desc] [--json|--plain|--ndjson|--ids-only]\n\nNotes:\n  - Shortcut for: todoist task list --completed ...\n  - Completed lists reject --id, --label, and --preset. Use --filter to narrow results.\n  - If --since is set without --until, --until defaults to today.\n\nExamples:\n  todoist completed\n  todoist completed --since \"2 weeks ago\" --completed-by due\n  todoist completed --project Home --json\n")
}
