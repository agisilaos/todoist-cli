package cli

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/agisilaos/todoist-cli/internal/api"
	apprefs "github.com/agisilaos/todoist-cli/internal/app/refs"
	apptasks "github.com/agisilaos/todoist-cli/internal/app/tasks"
	"github.com/agisilaos/todoist-cli/internal/authorization"
	"github.com/agisilaos/todoist-cli/internal/credentials"
	"github.com/agisilaos/todoist-cli/internal/output"
	"github.com/agisilaos/todoist-cli/internal/skillinstall"
)

type multiValue []string

func newFlagSet(name string) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	return fs
}

func bindHelpFlag(fs *flag.FlagSet, help *bool) {
	if fs == nil || help == nil {
		return
	}
	fs.BoolVar(help, "help", false, "Show help")
	fs.BoolVar(help, "h", false, "Show help")
}

func (m *multiValue) String() string {
	return strings.Join(*m, ",")
}

func (m *multiValue) Set(value string) error {
	if value == "" {
		return nil
	}
	*m = append(*m, value)
	return nil
}

func requireIDArg(name string, args []string) (string, error) {
	fs := newFlagSet(name)
	var id string
	fs.StringVar(&id, "id", "", "ID")
	if err := parseFlagsOnly(fs, args); err != nil {
		return "", &CodeError{Code: exitUsage, Err: err}
	}
	if id == "" {
		return "", &CodeError{Code: exitUsage, Err: fmt.Errorf("%s requires --id", name)}
	}
	return stripIDPrefix(id), nil
}

func requireEntityIDArg(name, entity string, args []string) (string, error) {
	fs := newFlagSet(name)
	var id string
	fs.StringVar(&id, "id", "", "ID")
	if err := parseFlagsOnly(fs, args); err != nil {
		return "", &CodeError{Code: exitUsage, Err: err}
	}
	if id == "" {
		return "", &CodeError{Code: exitUsage, Err: fmt.Errorf("%s requires --id", name)}
	}
	normalized, directID, err := apprefs.NormalizeEntityRef(id, entity)
	if err != nil {
		return "", &CodeError{Code: exitUsage, Err: err}
	}
	if strings.TrimSpace(normalized) == "" {
		return "", &CodeError{Code: exitUsage, Err: fmt.Errorf("%s requires --id", name)}
	}
	if !directID {
		return strings.TrimSpace(id), nil
	}
	return normalized, nil
}

func requireTaskID(ctx *Context, name string, args []string) (string, error) {
	fs := newFlagSet(name)
	var id string
	fs.StringVar(&id, "id", "", "Task ID")
	if err := parseFlagSetInterspersed(fs, args); err != nil {
		return "", &CodeError{Code: exitUsage, Err: err}
	}
	if len(fs.Args()) > 0 && supplied(fs, "id") {
		return "", &CodeError{Code: exitUsage, Err: errors.New("--id cannot be combined with a positional task reference")}
	}
	if id != "" {
		normalized, directID, err := apprefs.NormalizeEntityRef(id, "task")
		if err != nil {
			return "", &CodeError{Code: exitUsage, Err: err}
		}
		if strings.TrimSpace(normalized) == "" {
			return "", &CodeError{Code: exitUsage, Err: fmt.Errorf("%s requires --id or a reference", name)}
		}
		if !directID {
			return strings.TrimSpace(id), nil
		}
		return normalized, nil
	}
	if len(fs.Args()) == 0 {
		return "", &CodeError{Code: exitUsage, Err: fmt.Errorf("%s requires --id or a reference", name)}
	}
	if err := ensureClient(ctx); err != nil {
		return "", err
	}
	ref := strings.Join(fs.Args(), " ")
	svc := apptasks.Service{Resolver: cliTaskResolver{ctx: ctx}}
	resolvedID, err := svc.ResolveTaskTarget(operationContext(ctx), apptasks.ResolveTaskTargetInput{Ref: ref})
	if err != nil {
		return "", err
	}
	return resolvedID, nil
}

// writeStructuredValue emits a single result, preserving the JSON payload in NDJSON.
func writeStructuredValue(ctx *Context, value any) error {
	if ctx.Mode == output.ModeNDJSON {
		return output.WriteNDJSON(ctx.Stdout, []any{value})
	}
	return output.WriteJSON(ctx.Stdout, value)
}

func writeDryRun(ctx *Context, action string, payload any) error {
	if ctx.Mode == output.ModeJSON || ctx.Mode == output.ModeNDJSON {
		return writeStructuredValue(ctx, map[string]any{
			"action":        action,
			"payload":       payload,
			"dry_run":       true,
			"authorization": currentAuthorization(ctx),
		})
	}
	_, writeErr := fmt.Fprintf(ctx.Stdout, "dry run: %s; %s\n", action, currentAuthorization(ctx).Summary())
	return writeErr
}

func writeSimpleResult(ctx *Context, status, id string) error {
	if ctx.Mode == output.ModeJSON || ctx.Mode == output.ModeNDJSON {
		return writeStructuredValue(ctx, map[string]any{
			"id":     id,
			"status": status,
		})
	}
	fmt.Fprintf(ctx.Stdout, "%s %s\n", status, id)
	return nil
}

func setRequestID(ctx *Context, requestID string) {
	if requestID != "" {
		ctx.RequestID = requestID
		if ctx != nil && ctx.Global.Verbose && ctx.Stderr != nil {
			fmt.Fprintf(ctx.Stderr, "request_id=%s\n", requestID)
		}
	}
}

func writeError(ctx *Context, err error) {
	if err == nil {
		return
	}
	requestID := ctx.RequestID
	var taskErr *api.TaskWriteError
	if errors.As(err, &taskErr) && taskErr.RequestID != "" {
		requestID = taskErr.RequestID
	}
	if requestID == "" {
		var apiErr *api.APIError
		if errors.As(err, &apiErr) && apiErr.RequestID != "" {
			requestID = apiErr.RequestID
		}
	}
	var skillErr *skillinstall.Error
	isSkillError := errors.As(err, &skillErr)
	structuredNDJSON := ctx.Mode == output.ModeNDJSON && (isSkillError || errors.Is(err, errPlannerCmdRequiresSet))
	if ctx.Mode == output.ModeJSON || ctx.Mode == output.ModeIDsOnly || structuredNDJSON {
		details := map[string]any(nil)
		var ambiguousErr *AmbiguousMatchError
		if errors.As(err, &ambiguousErr) {
			details = map[string]any{
				"type":    "ambiguous_match",
				"entity":  ambiguousErr.Entity,
				"input":   ambiguousErr.Input,
				"matches": ambiguousErr.Matches,
			}
		}
		meta := map[string]string{}
		if requestID != "" {
			meta["request_id"] = requestID
		}
		enc := json.NewEncoder(ctx.Stderr)
		if !ctx.Global.QuietJSON && ctx.Mode != output.ModeNDJSON {
			enc.SetIndent("", "  ")
		}
		payload := map[string]any{
			"error": safeErrorText(ctx, err),
			"meta":  meta,
		}
		if errors.Is(err, errStdout) {
			payload["code"] = "OUTPUT_WRITE_FAILED"
		}
		if code := tokenErrorCode(err); code != "" {
			payload["code"] = code
			if errors.Is(err, errMissingToken) {
				payload["error"] = missingTokenJSONMessage
				if pendingCredentialRecovery(ctx) {
					payload["error"] = "missing auth token. Use details.status_command to inspect the selected profile offline. " + pendingRecoveryMessage
				}
				details = map[string]any{"profile": ctx.Profile, "status_command": statusCommand(ctx)}
			}
		}
		var authorizationErr *authorization.Error
		if errors.As(err, &authorizationErr) {
			payload["code"] = authorizationErr.Code
			details = map[string]any{"profile": ctx.Profile, "source": ctx.TokenSource, "authorization": currentAuthorization(ctx)}
			if authorizationErr.Code == "OAUTH_SCOPE_INVALID" {
				// Scope rejection describes a new grant, not the credential it would replace.
				details = map[string]any{"profile": ctx.Profile}
			}
			if authorizationErr.Reason != "" {
				details["reason"] = authorizationErr.Reason
			}
		}
		var storageErr *credentials.Error
		if errors.As(err, &storageErr) {
			payload["code"] = storageErr.Kind
			details = storageErrorDetails(err)
			var targetErr *profileStorageError
			if errors.As(err, &targetErr) {
				if details == nil {
					details = map[string]any{}
				}
				details["profile"] = targetErr.Profile
				details["operation"] = "remove"
				if !storageErr.OtherProfilePending && (storageErr.Kind == credentials.Cleanup || targetErr.verifiedRecovery) {
					if storageErr.Kind == credentials.Cleanup {
						details["retry_command"] = removeRetryCommand(ctx, targetErr.Profile)
					}
					details["repair_command"] = credentialCommand(ctx, targetErr.Profile, "auth", "repair")
				}
			} else if selectedRepair(ctx, storageErr) {
				details["repair_command"] = credentialCommand(ctx, ctx.Profile, "auth", "repair")
			}
		}
		var profileErr *profileCommandError
		if errors.As(err, &profileErr) {
			payload["code"] = profileErr.Code
			details = map[string]any{"profile": profileErr.Profile}
			if profileErr.Authorization != nil {
				details["authorization"] = profileErr.Authorization
			}
		}
		var oauthErr *oauthError
		if errors.As(err, &oauthErr) {
			payload["code"] = oauthErr.Code
			// This failure concerns the candidate grant, never the active credential.
			details = nil
		}
		if isSkillError {
			payload["code"] = skillErr.Code
			files := skillErr.Files
			if files == nil {
				files = []string{}
			}
			details = map[string]any{"path": skillErr.Path, "files": files, "committed": skillErr.Committed, "recovery_required": skillErr.RecoveryRequired}
			if skillErr.BackupPath != "" {
				details["backup_path"] = skillErr.BackupPath
			}
			if skillErr.RecoveryPath != "" {
				details["recovery_path"] = skillErr.RecoveryPath
			}
			if skillErr.LockPath != "" {
				details["lock_path"] = skillErr.LockPath
			}
		}
		if details != nil {
			payload["details"] = details
		}
		_ = enc.Encode(payload)
		return
	}
	if humanCommandHints(ctx.Global) && writeLoginFailure(ctx, err) {
		return
	}
	if requestID != "" {
		fmt.Fprintf(ctx.Stderr, "error: %s (request_id=%s)\n", safeErrorText(ctx, err), requestID)
	} else {
		fmt.Fprintf(ctx.Stderr, "error: %s\n", safeErrorText(ctx, err))
	}
	if isSkillError {
		fmt.Fprintf(ctx.Stderr, "Code: %s\n", skillErr.Code)
		for _, field := range []struct{ label, path string }{{"Path", skillErr.Path}, {"Backup", skillErr.BackupPath}, {"Recovery", skillErr.RecoveryPath}, {"Lock", skillErr.LockPath}} {
			if field.path != "" {
				fmt.Fprintf(ctx.Stderr, "%s: %s\n", field.label, strconv.Quote(field.path))
			}
		}
		for _, path := range skillErr.Files {
			fmt.Fprintf(ctx.Stderr, "Affected file: %s\n", strconv.Quote(path))
		}
		if skillErr.Committed {
			fmt.Fprintln(ctx.Stderr, "File changes committed; inspect state before retrying.")
		}
		if skillErr.RecoveryRequired {
			fmt.Fprintln(ctx.Stderr, "Recovery required; preserve the reported copies and reconcile state before retrying.")
		}
		return
	}
	var unknown *unknownCommandError
	if humanCommandHints(ctx.Global) && errors.As(err, &unknown) {
		printCommandHints(ctx.Stderr, unknown.parent, unknown.input)
	}
	writeRecoveryHints(ctx, err)
	var denied *authorization.Error
	if errors.As(err, &denied) && denied.Code == "READ_ONLY" {
		fmt.Fprintln(ctx.Stderr, "Select a write-capable profile, or log in with --oauth without --read-only. --force cannot override authorization.")
	}
}

func terminalWidth(ctx *Context) int {
	if env := ctx.getenv("COLUMNS"); env != "" {
		if val, err := strconv.Atoi(env); err == nil && val > 0 {
			return val
		}
	}
	return 120
}

func tableWidth(ctx *Context) int {
	if ctx != nil && ctx.Config.TableWidth > 0 {
		return ctx.Config.TableWidth
	}
	return terminalWidth(ctx)
}

var cellControls = strings.NewReplacer("\n", " ", "\r", " ", "\t", " ")

func cleanCell(value string) string {
	return cellControls.Replace(strings.TrimSpace(value))
}

// Replacing tabs and line breaks with spaces preserves rune count and
// whitespace boundaries. Trim first so trailing whitespace cannot cause
// an ellipsis, then replace controls only in the visible text.
func taskCell(value string, width int) string {
	return cellControls.Replace(truncateString(strings.TrimSpace(value), width))
}

func truncateString(value string, max int) string {
	if max <= 0 {
		return ""
	}
	if len(value) <= max {
		return value
	}
	keep, suffix := max, ""
	if max > 3 {
		keep, suffix = max-3, "..."
	}
	count, end := 0, 0
	var hasRuneError bool
	for i, r := range value {
		if count == keep {
			end = i
		}
		if count == max {
			prefix := value[:end]
			// The original rune conversion repaired invalid bytes only on truncation.
			if hasRuneError {
				prefix = string([]rune(prefix))
			}
			return prefix + suffix
		}
		if r == utf8.RuneError {
			hasRuneError = true
		}
		count++
	}
	return value
}

func useFuzzy(ctx *Context) bool {
	return ctx != nil && ctx.Fuzzy
}

func useAccessible(ctx *Context) bool {
	return ctx != nil && ctx.Accessible
}

func stripIDPrefix(value string) string { return apprefs.StripIDPrefix(value) }

func isNumeric(value string) bool {
	if value == "" {
		return false
	}
	for _, r := range value {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func canonicalSubcommand(input string, aliases map[string]string) string {
	if aliases == nil {
		return input
	}
	if resolved, ok := aliases[input]; ok {
		return resolved
	}
	return input
}

type boolFlag interface {
	IsBoolFlag() bool
}

func parseFlagSetInterspersed(fs *flag.FlagSet, args []string) error {
	normalized, err := normalizeInterspersedArgs(fs, args)
	if err != nil {
		return err
	}
	return fs.Parse(normalized)
}

func normalizeInterspersedArgs(fs *flag.FlagSet, args []string) ([]string, error) {
	firstOperand := -1
	var buf, flags, tail []string
	var back int
	seenValues := map[string]bool{}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			if firstOperand < 0 {
				return args, nil
			}
			tail = args[i+1:]
			if flags == nil {
				// Parse stops at the first operand, so remove the delimiter.
				return append(args[:i:i], tail...), nil
			}
			break
		}
		name, hasValue := splitFlagName(arg)
		if name == "" && firstOperand < 0 {
			firstOperand = i
		}
		// Once operands begin, a flag needs reordering. Also protect
		// operands like "-=x" that flag.Parse would treat as flags.
		if flags == nil && firstOperand >= 0 && len(arg) > 1 && arg[0] == '-' {
			// Pack flags from the front and operands from the back,
			// reserving one slot for "--".
			buf = make([]string, len(args)+1)
			flags = append(buf[:0], args[:firstOperand]...)
			back = len(buf)
			for _, operand := range args[firstOperand:i] {
				back--
				buf[back] = operand
			}
		}
		if name == "" {
			if flags != nil {
				back--
				buf[back] = arg
			}
			continue
		}
		f := fs.Lookup(name)
		if f == nil {
			return nil, fmt.Errorf("flag provided but not defined: %s", arg)
		}
		if !repeatableFlag(f.Value) {
			if seenValues[name] {
				return nil, &optionValueError{command: fs.Name(), name: f.Name, usage: f.Usage, repeated: true}
			}
			seenValues[name] = true
		}
		start := i
		if !hasValue && !isFlagBool(f.Value) {
			if i+1 >= len(args) {
				return nil, &optionValueError{command: fs.Name(), name: f.Name, usage: f.Usage}
			}
			i++
		}
		if flags != nil {
			flags = append(flags, args[start:i+1]...)
		}
	}
	if flags == nil {
		return args, nil
	}
	operands := buf[back:]
	slices.Reverse(operands)
	flags = append(flags, "--")
	flags = append(flags, operands...)
	return append(flags, tail...), nil
}

func splitFlagName(arg string) (string, bool) {
	if strings.HasPrefix(arg, "--") {
		name := strings.TrimPrefix(arg, "--")
		if name == "" {
			return "", false
		}
		if idx := strings.IndexByte(name, '='); idx >= 0 {
			return name[:idx], true
		}
		return name, false
	}
	if strings.HasPrefix(arg, "-") {
		name := strings.TrimPrefix(arg, "-")
		if name == "" {
			return "", false
		}
		if idx := strings.IndexByte(name, '='); idx >= 0 {
			return name[:idx], true
		}
		return name, false
	}
	return "", false
}

func isFlagBool(v flag.Value) bool {
	bf, ok := v.(boolFlag)
	return ok && bf.IsBoolFlag()
}

func safeErrorText(ctx *Context, err error) string {
	if ctx != nil && errors.Is(err, errMissingToken) && pendingCredentialRecovery(ctx) {
		return "missing auth token. " + pendingRecoveryMessage
	}
	text := err.Error()
	if ctx != nil && ctx.Token != "" {
		text = strings.ReplaceAll(text, ctx.Token, "[REDACTED]")
	}
	return text
}
