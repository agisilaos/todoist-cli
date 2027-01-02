package cli

import (
	"errors"
	"fmt"
	"strings"

	"github.com/agisilaos/todoist-cli/internal/api"
	"github.com/agisilaos/todoist-cli/internal/config"
	"github.com/agisilaos/todoist-cli/internal/credentials"
)

const (
	pendingRecoveryMessage  = "Identify the interrupted profile in this configuration directory and repair that profile before retrying login."
	missingTokenNextSteps   = "Follow login_storage.hint and auth login --help before signing in. Use --token-stdin for scripts or set TODOIST_TOKEN."
	missingTokenJSONMessage = "missing auth token. Use details.status_command to run auth status --json for this profile. " + missingTokenNextSteps
)

// Classify authentication errors by identity, never by provider text.
var (
	errMissingTaskDeleteRef  = errors.New("task delete requires --id or a reference")
	errMissingTaskViewRef    = errors.New("task view requires id or text reference")
	errMissingToken          = errors.New("missing auth token. Run auth status --json with the same executable, profile and config. " + missingTokenNextSteps)
	errInvalidManualToken    = errors.New("Invalid API token format. Paste only the API token without spaces, quotes or a Bearer prefix.")
	errRejectedManualToken   = errors.New("The API token was not accepted by Todoist.")
	errUnverifiedManualToken = errors.New("Could not verify the API token. Check your connection and API endpoint.")
)

// Retain the input method without storing the token or reconstructing argv.
type manualLoginFailure struct {
	error
	stdin bool
}

func (e *manualLoginFailure) Unwrap() error { return e.error }

func tokenErrorCode(err error) string {
	switch {
	case errors.Is(err, errMissingToken):
		return "AUTH_TOKEN_MISSING"
	case errors.Is(err, errInvalidManualToken):
		return "AUTH_TOKEN_INVALID"
	case errors.Is(err, errRejectedManualToken):
		return "AUTH_TOKEN_REJECTED"
	case errors.Is(err, errUnverifiedManualToken):
		return "AUTH_TOKEN_UNVERIFIED"
	default:
		return ""
	}
}

func (e *manualLoginFailure) Error() string {
	retry := "Repeat the same command and paste a valid token at the hidden prompt."
	if e.stdin {
		retry = "Repeat the same command with a valid token on stdin. For scripts, use --no-input --token-stdin."
	}
	return e.error.Error() + " Saved credentials are unchanged. " + retry
}

const credentialSelectionHint = "Keep the same --config, --profile and --base-url selections. TODOIST_TOKEN overrides stored credentials even after login."

func (ctx *Context) commandName() string {
	if ctx.executable != "" {
		return ctx.executable
	}
	return "todoist"
}

func writeLoginFailure(ctx *Context, err error) bool {
	var login *manualLoginFailure
	switch {
	case errors.As(err, &login):
		fmt.Fprintf(ctx.Stderr, "error: %s\n", login)
	case errors.Is(err, errMissingToken):
		fmt.Fprintln(ctx.Stderr, "error: missing auth token. The authenticated operation did not start.")
		fmt.Fprintf(ctx.Stderr, "Check this profile offline: %s\n", statusCommand(ctx))
		fmt.Fprintln(ctx.Stderr, credentialSelectionHint)
		if pendingCredentialRecovery(ctx) {
			fmt.Fprintln(ctx.Stderr, pendingRecoveryMessage)
			return true
		}
		loginCommand := loginRetryCommand(ctx)
		if !ctx.Global.NoInput && isTTYReader(ctx.Stdin) {
			fmt.Fprintf(ctx.Stderr, "Sign in at the hidden prompt with %s\n", loginCommand)
		} else {
			fmt.Fprintf(ctx.Stderr, "Use a protected token file with %s --no-input --token-stdin < token.txt\n", loginCommand)
		}
		fmt.Fprintln(ctx.Stderr, "For a new profile without Keychain, add --credential-store=file only if you accept plaintext storage.")
	default:
		return false
	}
	return true
}

func loginRetryCommand(ctx *Context) string {
	if ctx.Global.BaseURL != "" {
		return setupCommand(ctx, "--base-url", ctx.Global.BaseURL, "auth", "login")
	}
	return setupCommand(ctx, "auth", "login")
}

func statusCommand(ctx *Context) string {
	command := setupCommand(ctx, "auth", "status", "--json")
	if ctx.TokenSource == "env" || ctx.getenv("TODOIST_TOKEN") != "" {
		return "(unset TODOIST_TOKEN && " + command + ")"
	}
	return command
}

func setupCommand(ctx *Context, args ...string) string {
	path := ctx.ConfigPath
	if ctx.defaultConfig {
		path = ""
	}
	return formatCredentialCommand(ctx.commandName(), path, ctx.Profile, args...)
}

func removeRetryCommand(ctx *Context, profile string) string {
	if strings.HasPrefix(profile, "-") {
		return credentialCommand(ctx, "", "profile", "remove", "--", profile)
	}
	return credentialCommand(ctx, "", "profile", "remove", profile)
}

func credentialCommand(ctx *Context, profile string, args ...string) string {
	today := len(args) > 0 && args[0] == "today"
	executable, path := ctx.commandName(), ctx.ConfigPath
	if today {
		if ctx.defaultConfig {
			path = ""
		}
		if ctx.SelectionSource == "fallback" {
			profile = ""
		}
	}
	if ctx.Global.BaseURL != "" && today {
		args = append([]string{"--base-url", ctx.Global.BaseURL}, args...)
	}
	return formatCredentialCommand(executable, path, profile, args...)
}

func formatCredentialCommand(executable, path, profile string, args ...string) string {
	words := []string{executable}
	if path != "" {
		if anchored, err := config.AnchorPath(path); err == nil {
			path = anchored
		}
		words = append(words, "--config", path)
	}
	if profile != "" {
		words = append(words, "--profile", profile)
	}
	return strings.Join(escapeArgs(append(words, args...)), " ")
}

const oauthRecoveryHint = "If reauthorization is needed, repeat the original OAuth login with the same profile, client and scope options, including --read-only if used."

func storedOAuth(ctx *Context) bool {
	switch currentAuthorization(ctx).Origin {
	case "oauth-device", "oauth-pkce":
		return true
	}
	return false
}

func selectedRepair(ctx *Context, storage *credentials.Error) bool {
	return !storage.OtherProfilePending && (storage.Kind == credentials.Cleanup ||
		(storage.Kind == credentials.Recovery && ctx.CredentialInfo.Recovery != ""))
}

// Use the same value syntax as the command's help. Root commands and
// commands without a detailed flag entry use the parser's description.
func optionValueHint(option *optionValueError) string {
	syntax, description := "value", option.usage
	// Shortcuts such as completed use the underlying task list parser.
	_, flags, _ := strings.Cut(string(leafHelpText[option.command]), "\nFlags:\n")
	flags, _, _ = strings.Cut(flags, "\n\n")
	if _, entry, ok := strings.Cut("\n"+flags, "\n  --"+option.name+" <"); ok {
		entry, _, _ = strings.Cut(entry, "\n  --")
		if value, detail, found := strings.Cut(entry, ">"); found {
			syntax = value
			description = strings.Join(strings.Fields(detail), " ")
		}
	}
	return fmt.Sprintf("  --%s <%s> — %s", option.name, syntax, description)
}

func writeRecoveryHints(ctx *Context, err error) {
	if !humanCommandHints(ctx.Global) {
		return
	}
	var storage *credentials.Error
	var remote *api.APIError
	var usage *CodeError
	var target *profileStorageError
	name := shellEscape(ctx.commandName())
	switch {
	case errors.As(err, &target) && errors.As(err, &storage):
		if storage.OtherProfilePending || !(storage.Kind == credentials.Cleanup || target.verifiedRecovery) {
			return
		}
		if storage.Kind == credentials.Cleanup {
			fmt.Fprintf(ctx.Stderr, "Retry the named profile: %s\n", removeRetryCommand(ctx, target.Profile))
		}
		fmt.Fprintf(ctx.Stderr, "Repair that profile: %s\n", credentialCommand(ctx, target.Profile, "auth", "repair"))
	case errors.As(err, &storage) && selectedRepair(ctx, storage):
		fmt.Fprintf(ctx.Stderr, "Repair the selected profile: %s\n", credentialCommand(ctx, ctx.Profile, "auth", "repair"))
	case errors.As(err, &storage) && (storage.Kind == credentials.Unavailable || storage.Kind == credentials.Missing):
		fmt.Fprintln(ctx.Stderr, credentialSelectionHint)
		fmt.Fprintf(ctx.Stderr, "Inspect the selected profile offline with %s\n", statusCommand(ctx))
		if pendingCredentialRecovery(ctx) {
			fmt.Fprintln(ctx.Stderr, pendingRecoveryMessage)
			return
		}
		if ctx.HelpPath == "auth migrate" {
			if storage.Kind == credentials.Missing && !storage.Staging {
				fmt.Fprintln(ctx.Stderr, "There is no credential to migrate. Verify the profile and restore or obtain its credential before migrating.")
			} else {
				fmt.Fprintln(ctx.Stderr, "Keep the original credential. Retry the same auth migrate command on a supported build with access to the original store.")
			}
			return
		}
		if ctx.SavingBackend != "" || ctx.HelpPath == "auth login" {
			fmt.Fprintln(ctx.Stderr, "Repeat the original login command with the same input method and options, including --oauth or --oauth-device and --read-only if used.")
			fmt.Fprintln(ctx.Stderr, "Only for a new or file-backed profile with consent to plaintext storage, change the storage option to --credential-store=file.")
			return
		}
		if storage.Kind == credentials.Unavailable && ctx.CredentialInfo.Configured {
			fmt.Fprintln(ctx.Stderr, "Use a supported build with access to the original credential. Changing storage requires migration.")
			return
		}
		if storedOAuth(ctx) {
			fmt.Fprintln(ctx.Stderr, oauthRecoveryHint)
			return
		}
		retry := loginRetryCommand(ctx)
		input := ""
		if ctx.Global.NoInput || !isTTYReader(ctx.Stdin) {
			input = " --no-input --token-stdin < token.txt"
			fmt.Fprintln(ctx.Stderr, "Keep token.txt private and outside the project.")
		}
		if storage.Kind == credentials.Unavailable {
			fmt.Fprintln(ctx.Stderr, "Existing native profiles need a supported build and access to the original credential for migration.")
			fmt.Fprintf(ctx.Stderr, "Only for a new or file-backed profile with consent to plaintext storage, run %s --credential-store=file%s\n", retry, input)
		} else {
			fmt.Fprintf(ctx.Stderr, "Supply a replacement token with %s%s\n", retry, input)
		}
	case errors.As(err, &remote) && remote.Status == 401:
		fmt.Fprintln(ctx.Stderr, "The request was rejected as unauthenticated. Earlier actions may have succeeded; inspect their results before resubmitting mutations.")
		fmt.Fprintln(ctx.Stderr, credentialSelectionHint)
		if ctx.TokenSource == "env" {
			fmt.Fprintln(ctx.Stderr, "Todoist rejected TODOIST_TOKEN. The stored credential was not used.")
			fmt.Fprintf(ctx.Stderr, "Inspect the stored profile separately: %s\n", statusCommand(ctx))
			return
		}
		fmt.Fprintf(ctx.Stderr, "Inspect credential selection offline with %s\n", statusCommand(ctx))
		if pendingCredentialRecovery(ctx) {
			fmt.Fprintln(ctx.Stderr, pendingRecoveryMessage)
			return
		}
		if storedOAuth(ctx) {
			fmt.Fprintln(ctx.Stderr, oauthRecoveryHint)
			return
		}
		fmt.Fprintf(ctx.Stderr, "For stored login, use a protected token file with %s --no-input --token-stdin < token.txt\n", loginRetryCommand(ctx))
	case errors.As(err, &usage) && usage.Code == exitUsage && ctx.HelpPath != "":
		var option *optionValueError
		if errors.As(err, &option) && !option.omitHint && !strings.HasPrefix(ctx.HelpPath, "completion ") {
			fmt.Fprintln(ctx.Stderr, optionValueHint(option))
		}
		if errors.Is(err, errMissingTaskViewRef) {
			fmt.Fprintln(ctx.Stderr, "Example: todoist task view id:<id> (replace <id> with a task ID)")
		}
		if errors.Is(err, errMissingTaskDeleteRef) {
			fmt.Fprintln(ctx.Stderr, "Example: todoist task delete --id <id> --yes (replace <id> with a task ID)")
		}
		fmt.Fprintf(ctx.Stderr, "See: %s %s --help\n", name, ctx.HelpPath)
	}
}

func writeReviewRecovery(ctx *Context, report reviewReport) {
	if !humanCommandHints(ctx.Global) {
		return
	}
	uncertain := false
	for _, task := range report.Tasks {
		for _, action := range task.Actions {
			if !action.RemoteOutcomeUncertain {
				continue
			}
			if !uncertain {
				fmt.Fprintln(ctx.Stderr, "A Todoist mutation may have happened. Do not reapply this plan or force resubmission. Keep the saved review plan and replay evidence.")
				fmt.Fprintln(ctx.Stderr, "Use the same --config, --profile, credential source (including TODOIST_TOKEN), and --base-url for inspection.")
				uncertain = true
			}
			// Quote the reference as data, never as an executable shell fragment. IDs
			// containing shell metacharacters must be copied as a literal argument.
			fmt.Fprintf(ctx.Stderr, "Inspect with todoist task view --full --no-input and this literal reference: %q\n", "id:"+task.ID)
			break
		}
	}
	if uncertain {
		fmt.Fprintln(ctx.Stderr, "Compare current fields with the saved plan and reported applied actions. A missing task or an advanced recurring due date is not proof of completion; verify the exact task in Todoist's completed history/activity.")
		fmt.Fprintln(ctx.Stderr, "Only after manual reconciliation, start a fresh review for remaining changes. There is no automatic reconciliation command; preserve the old plan and replay evidence. --no-input cannot start an interactive review.")
	}
}
