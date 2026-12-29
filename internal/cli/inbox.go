package cli

import (
	"errors"
	"flag"
	"strings"
)

func inboxCommand(ctx *Context, args []string) error {
	if len(args) == 0 || strings.HasPrefix(args[0], "-") && args[0] != "--help" && args[0] != "-h" {
		fs := newFlagSet("inbox")
		var sorting taskSortOptions
		sorting.bind(fs)
		var help bool
		bindHelpFlag(fs, &help)
		if err := parseFlagSetInterspersed(fs, args); err != nil {
			return &CodeError{Code: exitUsage, Err: err}
		}
		if help {
			printInboxHelp(ctx.Stdout)
			return nil
		}
		if len(fs.Args()) > 0 {
			return &CodeError{Code: exitUsage, Err: errors.New("inbox listing accepts no positional arguments")}
		}
		if err := sorting.validate(); err != nil {
			return err
		}
		if err := ensureClient(ctx); err != nil {
			return err
		}
		return taskListActive(ctx, "", "", "", "", "", "", 50, true, false, false, sorting)
	}
	if args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		printInboxHelp(ctx.Stdout)
		return nil
	}
	switch args[0] {
	case "add":
		return inboxAdd(ctx, args[1:])
	default:
		return unknownCommand("inbox", args[0])
	}
}

type inboxLabels []string

func (l *inboxLabels) String() string { return strings.Join(*l, ",") }
func (l *inboxLabels) Set(label string) error {
	if strings.TrimSpace(label) == "" {
		return errors.New("label cannot be empty")
	}
	*l = append(*l, label)
	return nil
}

func inboxAdd(ctx *Context, args []string) error {
	fs := newFlagSet("inbox add")
	var content string
	var description string
	var section string
	var labels inboxLabels
	var priority int
	var dueString string
	var dueDate string
	var dueDatetime string
	var dueLang string
	var duration int
	var durationUnit string
	var deadline string
	var assignee string
	var help bool
	fs.StringVar(&content, "content", "", "Task content")
	fs.StringVar(&description, "description", "", "Task description")
	fs.StringVar(&section, "section", "", "Section")
	fs.Var(&labels, "label", "Label")
	fs.IntVar(&priority, "priority", 0, "Priority")
	fs.StringVar(&dueString, "due", "", "Due string")
	fs.StringVar(&dueDate, "due-date", "", "Due date")
	fs.StringVar(&dueDatetime, "due-datetime", "", "Due datetime")
	fs.StringVar(&dueLang, "due-lang", "", "Due language")
	fs.IntVar(&duration, "duration", 0, "Duration")
	fs.StringVar(&durationUnit, "duration-unit", "", "Duration unit")
	fs.StringVar(&deadline, "deadline", "", "Deadline date")
	fs.StringVar(&assignee, "assignee", "", "Assignee ID")
	bindHelpFlag(fs, &help)
	if err := parseFlagSetInterspersed(fs, args); err != nil {
		return &CodeError{Code: exitUsage, Err: err}
	}
	if help {
		printInboxHelp(ctx.Stdout)
		return nil
	}
	if err := checkOperand(fs, "content", true); err != nil {
		return err
	}
	if content == "" && len(fs.Args()) > 0 {
		content = strings.Join(fs.Args(), " ")
	}
	present := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { present[f.Name] = true })
	fail := func(msg string) error { return &CodeError{Code: exitUsage, Err: errors.New(msg)} }
	if present["priority"] && (priority < 1 || priority > 4) {
		return fail("--priority must be 1 through 4")
	}
	if present["duration"] != present["duration-unit"] {
		return fail("--duration and --duration-unit must be supplied together")
	}
	if present["duration"] {
		if duration <= 0 {
			return fail("--duration must be positive")
		}
		if durationUnit != "minute" && durationUnit != "day" {
			return fail("--duration-unit must be minute or day")
		}
	}
	dueSet := false
	for _, name := range []string{"due", "due-date", "due-datetime"} {
		if !present[name] {
			continue
		}
		if dueSet {
			return fail("choose only one of --due, --due-date and --due-datetime")
		}
		if strings.TrimSpace(fs.Lookup(name).Value.String()) == "" {
			return fail("--" + name + " cannot be empty")
		}
		dueSet = true
	}
	if content == "-" {
		val, err := readAllTrim(ctx.Stdin)
		if err != nil {
			return err
		}
		content = val
	}
	if strings.TrimSpace(content) == "" {
		if humanCommandHints(ctx.Global) {
			printInboxHelp(ctx.Stderr)
		}
		return &CodeError{Code: exitUsage, Err: errors.New("--content is required (or pass as positional text)")}
	}

	// Apply defaults from config when not explicitly set.
	if len(labels) == 0 && len(ctx.Config.DefaultInboxLabels) > 0 {
		labels = append(labels, ctx.Config.DefaultInboxLabels...)
	}
	if dueString == "" && dueDate == "" && dueDatetime == "" && ctx.Config.DefaultInboxDue != "" {
		dueString = ctx.Config.DefaultInboxDue
	}

	body := map[string]any{
		"content": content,
	}
	inboxID := ""
	if !ctx.Global.DryRun || strings.TrimSpace(section) != "" {
		if err := ensureClient(ctx); err != nil {
			return err
		}
		id, err := inboxProjectID(ctx)
		if err != nil || id == "" {
			return &CodeError{Code: exitError, Err: errors.New("failed to resolve Inbox project")}
		}
		inboxID = id
		body["project_id"] = inboxID
	}
	if description != "" {
		body["description"] = description
	}
	if section != "" {
		id, err := resolveSectionID(ctx, section, "id:"+inboxID)
		if err != nil {
			return err
		}
		body["section_id"] = id
	}
	if len(labels) > 0 {
		body["labels"] = []string(labels)
	}
	if priority > 0 {
		body["priority"] = priority
	}
	if dueString != "" {
		body["due_string"] = dueString
	}
	if dueDate != "" {
		body["due_date"] = dueDate
	}
	if dueDatetime != "" {
		body["due_datetime"] = dueDatetime
	}
	if dueLang != "" {
		body["due_lang"] = dueLang
	}
	if duration > 0 {
		body["duration"] = duration
	}
	if durationUnit != "" {
		body["duration_unit"] = durationUnit
	}
	if deadline != "" {
		body["deadline_date"] = deadline
	}
	if assignee != "" {
		body["assignee_id"] = assignee
	}
	if ctx.Global.DryRun {
		return writeCapturePreview(ctx, "inbox add", body)
	}
	reqCtx, cancel := requestContext(ctx)
	raw, reqID, err := ctx.Client.PostWithOptionalResponse(reqCtx, "/tasks", body)
	cancel()
	if err != nil {
		return err
	}
	setRequestID(ctx, reqID)
	return writeReturnedTask(ctx, raw, "", "task_add", true)
}
