package cli

import (
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type scheduleSpec struct {
	Weekday int
	Hour    int
	Minute  int
}

func agentSchedule(ctx *Context, args []string) error {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" {
		printAgentScheduleHelp(ctx.Stdout)
		if len(args) == 0 {
			return &CodeError{Code: exitUsage, Err: errors.New("subcommand is required")}
		}
		return nil
	}
	switch args[0] {
	case "print":
		return agentSchedulePrint(ctx, args[1:])
	default:
		return unknownCommand("agent schedule", args[0])
	}
}

func agentSchedulePrint(ctx *Context, args []string) error {
	fs := newFlagSet("agent schedule print")
	var weekly string
	var planner string
	var instruction string
	var planPath string
	var policyPath string
	var confirm string
	var force bool
	var dryRun bool
	var onError string
	var expectedVersion int
	var contextProjects multiValue
	var contextLabels multiValue
	var contextCompleted string
	var cron bool
	var binPath string
	var help bool
	fs.StringVar(&weekly, "weekly", "", `Weekly schedule, e.g. "sat 09:00"`)
	fs.StringVar(&planner, "planner", "", "Planner command")
	fs.StringVar(&instruction, "instruction", "", "Instruction to plan/apply")
	fs.StringVar(&policyPath, "policy", "", "Policy file path")
	fs.StringVar(&planPath, "plan", "", "Plan file for the scheduled run (stdin unavailable)")
	fs.StringVar(&confirm, "confirm", "", "Confirmation token")
	fs.BoolVar(&force, "force", false, "Skip confirmation prompts")
	fs.BoolVar(&dryRun, "dry-run", false, "Preview only")
	fs.StringVar(&onError, "on-error", "fail", "On error: fail|continue")
	fs.IntVar(&expectedVersion, "plan-version", 1, "Expected plan version")
	fs.Var(&contextProjects, "context-project", "Project context (repeatable)")
	fs.Var(&contextLabels, "context-label", "Label context (repeatable)")
	fs.StringVar(&contextCompleted, "context-completed", "", "Include completed tasks from last Nd (e.g. 7d)")
	fs.BoolVar(&cron, "cron", false, "Print cron entry")
	fs.StringVar(&binPath, "bin", "", "Path to todoist binary (defaults to current executable)")
	bindHelpFlag(fs, &help)
	if err := parseFlagsOnly(fs, args); err != nil {
		return &CodeError{Code: exitUsage, Err: err}
	}
	if help {
		printAgentScheduleHelp(ctx.Stdout)
		return nil
	}
	if err := checkPlanSource(fs); err != nil {
		return err
	}
	if weekly == "" {
		return &CodeError{Code: exitUsage, Err: errors.New("--weekly is required")}
	}
	if strings.TrimSpace(planPath) == "" && strings.TrimSpace(instruction) == "" {
		return &CodeError{Code: exitUsage, Err: errors.New("schedule requires a nonblank --plan or --instruction")}
	}
	if planPath == "-" {
		return &CodeError{Code: exitUsage, Err: errors.New("schedule requires a plan file instead of stdin (--plan -)")}
	}
	force = force || ctx.Global.Force
	if !force && strings.TrimSpace(confirm) == "" {
		return &CodeError{Code: exitUsage, Err: errors.New("--confirm is required (or use --force)")}
	}
	spec, err := parseWeeklySpec(weekly)
	if err != nil {
		return err
	}
	if binPath == "" {
		exe, err := os.Executable()
		if err == nil && exe != "" {
			binPath = exe
		}
	}
	if binPath == "" {
		binPath = "todoist"
	}
	if onError != "fail" && onError != "continue" {
		return &CodeError{Code: exitUsage, Err: errors.New("invalid --on-error; must be fail or continue")}
	}
	if policyPath != "" {
		absolute, err := filepath.Abs(policyPath)
		if err != nil {
			return err
		}
		policyPath = absolute
	}
	if planPath != "" {
		absolute, err := filepath.Abs(planPath)
		if err != nil {
			return err
		}
		planPath = absolute
	}
	runArgs := buildAgentRunArgs(agentExecutionOptions{
		PlanPath:         planPath,
		PolicyPath:       policyPath,
		Instruction:      instruction,
		Planner:          planner,
		Confirm:          confirm,
		OnError:          onError,
		ExpectedVersion:  expectedVersion,
		Force:            force,
		DryRun:           dryRun || ctx.Global.DryRun,
		ContextProjects:  contextProjects,
		ContextLabels:    contextLabels,
		ContextCompleted: contextCompleted,
	})
	globals := []string{}
	if ctx.Profile != "" {
		globals = append(globals, "--profile", ctx.Profile)
	}
	if ctx.ConfigPath != "" {
		path, err := filepath.Abs(ctx.ConfigPath)
		if err != nil {
			return err
		}
		globals = append(globals, "--config", path)
	}
	if ctx.Global.BaseURL != "" {
		globals = append(globals, "--base-url", ctx.Global.BaseURL)
	}
	runArgs = append(globals, runArgs...)
	if cron {
		for _, arg := range append([]string{binPath}, runArgs...) {
			if strings.ContainsAny(arg, "\r\n") {
				return &CodeError{Code: exitUsage, Err: errors.New("cron schedule arguments cannot contain line breaks")}
			}
		}
		line := cronLine(spec, binPath, runArgs)
		_, writeErr := fmt.Fprintln(ctx.Stdout, line)
		return writeErr
	}
	_, writeErr := fmt.Fprint(ctx.Stdout, launchdPlist(spec, binPath, runArgs))
	return writeErr
}

func buildAgentRunArgs(opts agentExecutionOptions) []string {
	args := []string{"agent", "run"}
	if opts.PolicyPath != "" {
		args = append(args, "--policy", opts.PolicyPath)
	}
	if opts.PlanPath != "" {
		args = append(args, "--plan", opts.PlanPath)
	}
	if opts.Instruction != "" {
		args = append(args, "--instruction", opts.Instruction)
	}
	if opts.Planner != "" {
		args = append(args, "--planner", opts.Planner)
	}
	if opts.Confirm != "" {
		args = append(args, "--confirm", opts.Confirm)
	}
	for _, proj := range opts.ContextProjects {
		args = append(args, "--context-project", proj)
	}
	for _, label := range opts.ContextLabels {
		args = append(args, "--context-label", label)
	}
	if opts.ContextCompleted != "" {
		args = append(args, "--context-completed", opts.ContextCompleted)
	}
	if opts.Force {
		args = append(args, "--force")
	}
	if opts.DryRun {
		args = append(args, "--dry-run")
	}
	if opts.OnError != "" && opts.OnError != "fail" {
		args = append(args, "--on-error", opts.OnError)
	}
	if opts.ExpectedVersion > 0 {
		args = append(args, "--plan-version", strconv.Itoa(opts.ExpectedVersion))
	}
	return args
}

func parseWeeklySpec(input string) (scheduleSpec, error) {
	parts := strings.Fields(strings.ToLower(strings.TrimSpace(input)))
	if len(parts) != 2 {
		return scheduleSpec{}, &CodeError{Code: exitUsage, Err: errors.New("weekly spec must be like \"sat 09:00\"")}
	}
	weekday, ok := mapWeekday(parts[0])
	if !ok {
		return scheduleSpec{}, &CodeError{Code: exitUsage, Err: fmt.Errorf("invalid weekday: %s", parts[0])}
	}
	hour, minute, err := parseTime(parts[1])
	if err != nil {
		return scheduleSpec{}, err
	}
	return scheduleSpec{Weekday: weekday, Hour: hour, Minute: minute}, nil
}

func mapWeekday(day string) (int, bool) {
	switch day {
	case "sun", "sunday":
		return 1, true
	case "mon", "monday":
		return 2, true
	case "tue", "tues", "tuesday":
		return 3, true
	case "wed", "weds", "wednesday":
		return 4, true
	case "thu", "thur", "thurs", "thursday":
		return 5, true
	case "fri", "friday":
		return 6, true
	case "sat", "saturday":
		return 7, true
	default:
		return 0, false
	}
}

func parseTime(value string) (int, int, error) {
	parts := strings.Split(value, ":")
	if len(parts) != 2 {
		return 0, 0, &CodeError{Code: exitUsage, Err: errors.New("time must be HH:MM")}
	}
	h, err := strconv.Atoi(parts[0])
	if err != nil || h < 0 || h > 23 {
		return 0, 0, &CodeError{Code: exitUsage, Err: errors.New("invalid hour in time")}
	}
	m, err := strconv.Atoi(parts[1])
	if err != nil || m < 0 || m > 59 {
		return 0, 0, &CodeError{Code: exitUsage, Err: errors.New("invalid minute in time")}
	}
	return h, m, nil
}

func cronLine(spec scheduleSpec, binPath string, args []string) string {
	weekday := cronWeekday(spec.Weekday)
	cmd := strings.Join(append([]string{shellEscape(binPath)}, escapeArgs(args)...), " ")
	// Cron interprets percent signs before the shell. Quote boundaries keep
	// the cron escape separate from any preceding literal backslashes.
	cmd = strings.ReplaceAll(cmd, "%", `'\%'`)
	return fmt.Sprintf("%d %d * * %d %s", spec.Minute, spec.Hour, weekday, cmd)
}

func cronWeekday(launchdWeekday int) int {
	switch launchdWeekday {
	case 1:
		return 0
	case 2:
		return 1
	case 3:
		return 2
	case 4:
		return 3
	case 5:
		return 4
	case 6:
		return 5
	case 7:
		return 6
	default:
		return 0
	}
}

func launchdPlist(spec scheduleSpec, binPath string, args []string) string {
	label := "com.todoist.agent.weekly"
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">` + "\n")
	b.WriteString(`<plist version="1.0">` + "\n")
	b.WriteString(`  <dict>` + "\n")
	b.WriteString(fmt.Sprintf("    <key>Label</key>\n    <string>%s</string>\n", label))
	b.WriteString("    <key>ProgramArguments</key>\n    <array>\n")
	b.WriteString(fmt.Sprintf("      <string>%s</string>\n", xmlEscape(binPath)))
	for _, arg := range args {
		b.WriteString(fmt.Sprintf("      <string>%s</string>\n", xmlEscape(arg)))
	}
	b.WriteString("    </array>\n")
	b.WriteString("    <key>StartCalendarInterval</key>\n    <dict>\n")
	b.WriteString(fmt.Sprintf("      <key>Weekday</key>\n      <integer>%d</integer>\n", cronWeekday(spec.Weekday)))
	b.WriteString(fmt.Sprintf("      <key>Hour</key>\n      <integer>%d</integer>\n", spec.Hour))
	b.WriteString(fmt.Sprintf("      <key>Minute</key>\n      <integer>%d</integer>\n", spec.Minute))
	b.WriteString("    </dict>\n")
	b.WriteString(fmt.Sprintf("    <key>StandardOutPath</key>\n    <string>%s</string>\n", xmlEscape(filepath.Join(os.TempDir(), "todoist-agent.log"))))
	b.WriteString(fmt.Sprintf("    <key>StandardErrorPath</key>\n    <string>%s</string>\n", xmlEscape(filepath.Join(os.TempDir(), "todoist-agent.err"))))
	b.WriteString("  </dict>\n</plist>\n")
	return b.String()
}

func xmlEscape(value string) string {
	var b strings.Builder
	_ = xml.EscapeText(&b, []byte(value))
	return b.String()
}

func shellEscape(value string) string {
	if value == "" {
		return "''"
	}
	for _, r := range value {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("_@%+=:,./-", r) {
			continue
		}
		return "'" + strings.ReplaceAll(value, "'", "'\"'\"'") + "'"
	}
	return value
}

func escapeArgs(args []string) []string {
	out := make([]string, 0, len(args))
	for _, arg := range args {
		out = append(out, shellEscape(arg))
	}
	return out
}
