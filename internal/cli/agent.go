package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"

	appagent "github.com/agisilaos/todoist-cli/internal/app/agent"
	"github.com/agisilaos/todoist-cli/internal/output"
)

func agentCommand(ctx *Context, args []string) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		printAgentHelp(ctx.Stdout)
		return nil
	}
	if (args[0] == "status" || args[0] == "examples") && hasExtraOperands(args[1:]) {
		return &CodeError{Code: exitUsage, Err: fmt.Errorf("agent %s accepts no arguments", args[0])}
	}
	switch args[0] {
	case "plan":
		return agentPlan(ctx, args[1:])
	case "apply":
		return agentApply(ctx, args[1:])
	case "status":
		return agentStatus(ctx)
	case "run":
		return agentRun(ctx, args[1:])
	case "schedule":
		return agentSchedule(ctx, args[1:])
	case "examples":
		return agentExamples(ctx)
	case "planner":
		return agentPlanner(ctx, args[1:])
	default:
		return unknownCommand("agent", args[0])
	}
}

func agentPlan(ctx *Context, args []string) error {
	fs := newFlagSet("agent plan")
	var outPath string
	var planner string
	var expectedVersion int
	var contextProjects multiValue
	var contextLabels multiValue
	var contextCompleted string
	var help bool
	fs.StringVar(&outPath, "out", "", "Output plan file")
	fs.StringVar(&planner, "planner", "", "Planner command")
	fs.IntVar(&expectedVersion, "plan-version", 1, "Expected plan version")
	fs.Var(&contextProjects, "context-project", "Project context (repeatable)")
	fs.Var(&contextLabels, "context-label", "Label context (repeatable)")
	fs.StringVar(&contextCompleted, "context-completed", "", "Include completed tasks from last Nd (e.g. 7d)")
	bindHelpFlag(fs, &help)
	if err := parseFlagSetInterspersed(fs, args); err != nil {
		return &CodeError{Code: exitUsage, Err: err}
	}
	if help {
		printAgentHelp(ctx.Stdout)
		return nil
	}
	instruction := strings.Join(fs.Args(), " ")
	if instruction == "" {
		printAgentHelp(ctx.Stderr)
		return &CodeError{Code: exitUsage, Err: errors.New("instruction is required")}
	}
	ctxOpts, err := parseContextOptions(ctx, contextProjects, contextLabels, contextCompleted)
	if err != nil {
		return err
	}
	plan, err := runPlanner(ctx, planner, instruction, expectedVersion, ctxOpts)
	if err != nil {
		return err
	}
	if outPath != "" && outPath != "-" {
		if err := writePlanFile(outPath, plan); err != nil {
			return err
		}
	}
	if err := writePlanFile(lastPlanPath(ctx), plan); err != nil {
		return err
	}
	return writePlanOutput(ctx, plan)
}

func agentApply(ctx *Context, args []string) error {
	fs := newFlagSet("agent apply")
	var planPath string
	var confirm string
	var planner string
	var policyPath string
	var onError string
	var expectedVersion int
	var contextProjects multiValue
	var contextLabels multiValue
	var contextCompleted string
	var help bool
	fs.StringVar(&planPath, "plan", "", "Plan file (or - for stdin)")
	fs.StringVar(&confirm, "confirm", "", "Confirmation token")
	fs.StringVar(&planner, "planner", "", "Planner command")
	fs.StringVar(&policyPath, "policy", "", "Policy file path")
	fs.StringVar(&onError, "on-error", "fail", "On error: fail|continue")
	fs.IntVar(&expectedVersion, "plan-version", 1, "Expected plan version")
	fs.Var(&contextProjects, "context-project", "Project context (repeatable)")
	fs.Var(&contextLabels, "context-label", "Label context (repeatable)")
	fs.StringVar(&contextCompleted, "context-completed", "", "Include completed tasks from last Nd (e.g. 7d)")
	bindHelpFlag(fs, &help)
	if err := parseFlagSetInterspersed(fs, args); err != nil {
		return &CodeError{Code: exitUsage, Err: err}
	}
	if help {
		printAgentHelp(ctx.Stdout)
		return nil
	}
	if err := checkPlanSource(fs); err != nil {
		return err
	}
	if onError != "fail" && onError != "continue" {
		return &CodeError{Code: exitUsage, Err: errors.New("invalid --on-error; must be fail or continue")}
	}
	emitProgress(ctx, "agent_apply_start", map[string]any{
		"command": "agent apply",
	})
	instruction := strings.Join(fs.Args(), " ")
	plan, err := appagent.PreparePlan(appagent.PrepareInput{
		PlanPath:        planPath,
		Instruction:     instruction,
		Confirm:         confirm,
		ExpectedVersion: expectedVersion,
		Force:           ctx.Global.Force,
		DryRun:          ctx.Global.DryRun,
	}, appagent.PrepareDeps{
		LoadPlan: func(path string) (Plan, error) {
			return readPlanFile(path, ctx.Stdin)
		},
		Plan: func(instruction string) (Plan, error) {
			ctxOpts, err := parseContextOptions(ctx, contextProjects, contextLabels, contextCompleted)
			if err != nil {
				return Plan{}, err
			}
			return runPlanner(ctx, planner, instruction, expectedVersion, ctxOpts)
		},
		ValidatePlan: func(plan Plan, expectedVersion int, allowEmptyActions bool) error {
			return validatePlan(plan, expectedVersion, allowEmptyActions)
		},
		EnforcePolicy: func(plan Plan) error {
			policy, err := loadAgentPolicy(ctx, policyPath)
			if err != nil {
				return err
			}
			return enforceAgentPolicy(plan, policy)
		},
	})
	if err != nil {
		if codeErr, ok := err.(*CodeError); ok && codeErr.Code == exitUsage {
			printAgentHelp(ctx.Stderr)
		}
		emitProgress(ctx, "agent_apply_error", map[string]any{"error": err.Error()})
		return err
	}
	source := "planner"
	if strings.TrimSpace(planPath) != "" {
		source = "plan_file"
	}
	emitAgentPlanLoaded(ctx, "agent apply", len(plan.Actions), source)
	if ctx.Global.DryRun {
		if err := writePlanPreview(ctx, plan, true); err != nil {
			emitProgress(ctx, "agent_apply_error", map[string]any{"error": err.Error()})
			return err
		}
		emitAgentApplySummary(ctx, "agent apply", nil, true, nil)
		emitProgress(ctx, "agent_apply_complete", map[string]any{"dry_run": true, "action_count": len(plan.Actions)})
		return nil
	}
	if err := ensureClient(ctx); err != nil {
		emitProgress(ctx, "agent_apply_error", map[string]any{"error": err.Error()})
		return err
	}
	if plan.Review != nil {
		return applyReviewAndReport(ctx, plan, planPath, onError, "agent apply")
	}

	applyMode := applyErrorMode(onError)
	results, err := applyActionsWithMode(ctx, plan.ConfirmToken, plan.Actions, applyMode)
	if shouldAbortApply(ctx, applyMode, err) {
		emitAgentApplySummary(ctx, "agent apply", results, false, err)
		emitProgress(ctx, "agent_apply_error", map[string]any{"error": err.Error()})
		return err
	}
	_, _, replayed := summarizeApplyResults(results)
	if replayed != len(results) {
		plan.AppliedAt = ctx.Now().UTC().Format(time.RFC3339)
		if err := writePlanFile(lastPlanPath(ctx), plan); err != nil {
			emitAgentApplySummary(ctx, "agent apply", results, false, err)
			emitProgress(ctx, "agent_apply_error", map[string]any{"error": err.Error()})
			return err
		}
	}
	emitAgentApplySummary(ctx, "agent apply", results, false, err)
	emitProgress(ctx, "agent_apply_complete", map[string]any{"action_count": len(plan.Actions)})
	return writePlanApplyResult(ctx, plan, results, err)
}

func agentStatus(ctx *Context) error {
	path := lastPlanPath(ctx)
	plannerCmd, plannerSource := resolvePlannerCmd(ctx, "", true)
	if path == "" {
		return writeAgentStatus(ctx, plannerCmd, plannerSource, "", false, nil)
	}
	plan, err := readPlanFile(path, nil)
	if err != nil {
		if isPlanFileNotFoundError(err) {
			return writeAgentStatus(ctx, plannerCmd, plannerSource, path, false, nil)
		}
		return err
	}
	return writeAgentStatus(ctx, plannerCmd, plannerSource, path, true, &plan)
}

func runPlanner(ctx *Context, plannerCmd string, instruction string, expectedVersion int, ctxOpts plannerContextOptions) (Plan, error) {
	emitProgress(ctx, "agent_planner_start", map[string]any{"instruction": instruction})
	if plannerCmd == "" {
		plannerCmd, _ = resolvePlannerCmd(ctx, plannerCmd, true)
	}
	if plannerCmd == "" {
		return Plan{}, &CodeError{Code: exitUsage, Err: errors.New("no planner configured; set TODOIST_PLANNER_CMD, pass --planner, or run `todoist agent planner --set --cmd \"<command>\"`")}
	}
	if err := ensureClient(ctx); err != nil {
		return Plan{}, err
	}
	plannerContext, err := buildPlannerContext(ctx, ctxOpts)
	if err != nil {
		return Plan{}, err
	}
	request := PlannerRequest{
		Authorization: currentAuthorization(ctx),
		Instruction:   instruction,
		Profile:       ctx.Profile,
		Context:       plannerContext,
		Now:           ctx.Now().UTC().Format(time.RFC3339),
	}
	payload, err := json.Marshal(request)
	if err != nil {
		return Plan{}, err
	}
	cmdCtx, cancel := requestContext(ctx)
	defer cancel()
	cmd := exec.CommandContext(cmdCtx, "/bin/sh", "-c", plannerCmd)
	cmd.WaitDelay = time.Second
	configurePlannerCancellation(cmd)
	cmd.Stdin = bytes.NewReader(payload)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		// WaitDelay can expire after the shell exits, without invoking Cancel.
		// Stop any remaining planner group before returning that failure.
		if cmd.Process != nil {
			_ = cmd.Cancel()
		}
		if cmdCtx.Err() != nil {
			return Plan{}, fmt.Errorf("planner failed: %w", cmdCtx.Err())
		}
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return Plan{}, fmt.Errorf("planner failed: %s", msg)
	}
	var plan Plan
	if err := json.Unmarshal(stdout.Bytes(), &plan); err != nil {
		return Plan{}, fmt.Errorf("parse planner output: %w (planner must emit `todoist schema --name plan --json`)", err)
	}
	if err := normalizeAndValidatePlan(&plan, instruction, ctx.Now, expectedVersion); err != nil {
		return Plan{}, err
	}
	emitProgress(ctx, "agent_planner_complete", map[string]any{"action_count": len(plan.Actions)})
	return plan, nil
}

func writeAgentStatus(ctx *Context, plannerCmd, plannerSource, planPath string, hasPlan bool, plan *Plan) error {
	if ctx.Mode == output.ModeJSON || ctx.Mode == output.ModeNDJSON {
		payload := map[string]any{
			"planner_cmd":      plannerCmd,
			"planner_source":   plannerSource,
			"last_plan_path":   planPath,
			"last_plan_exists": hasPlan,
			"authorization":    currentAuthorization(ctx),
		}
		if hasPlan && plan != nil {
			payload["plan"] = *plan
		}
		return writeStructuredValue(ctx, payload)
	}
	out := &reportWriter{dest: ctx.Stdout}
	fmt.Fprintf(out, "Current authorization: %s\n", currentAuthorization(ctx).Summary())
	if plannerCmd == "" {
		fmt.Fprintf(out, "Planner: (none) [source: %s]\n", plannerSource)
	} else {
		fmt.Fprintf(out, "Planner: %s [source: %s]\n", plannerCmd, plannerSource)
	}
	if !hasPlan {
		fmt.Fprintln(out, "Last plan: none")
		return out.err
	}
	if planPath != "" {
		fmt.Fprintf(out, "Last plan file: %s\n", planPath)
	}
	if plan != nil {
		if out.err != nil {
			return out.err
		}
		return writePlanOutput(ctx, *plan)
	}
	return out.err
}
