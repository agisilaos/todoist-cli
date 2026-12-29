package cli

import (
	"errors"
	"fmt"

	"github.com/agisilaos/todoist-cli/internal/authorization"
	"github.com/agisilaos/todoist-cli/internal/config"
	"github.com/agisilaos/todoist-cli/internal/credentials"
	"github.com/agisilaos/todoist-cli/internal/output"
)

func newCredentialStore(path string) credentials.Store {
	return credentials.New(config.CredentialsPathFromConfig(path), credentials.NewNative(), nil)
}

func profileStore(ctx *Context) credentials.Store {
	if ctx.Credentials == nil {
		ctx.Credentials = ctx.localDeps().credentialStore(ctx.ConfigPath)
	}
	return ctx.Credentials
}
func inspectProfile(ctx *Context) {
	info, err := profileStore(ctx).Inspect(operationContext(ctx), ctx.Profile)
	ctx.CredentialInfo = info
	ctx.CredentialErr = err
	if info.Configured {
		ctx.TokenSource = "credentials"
		report := authorization.Resolve(info.Authorization, "credentials", true)
		ctx.Authorization = &report
	}
}
func pendingCredentialRecovery(ctx *Context) bool {
	return ctx.CredentialInfo.Recovery != "" || ctx.CredentialInfo.OtherProfilePending
}

func configuredCredential(ctx *Context) bool { return ctx.Token != "" || ctx.CredentialInfo.Configured }
func resolveStoredToken(ctx *Context) error {
	if ctx.Token != "" {
		return nil
	}
	if ctx.CredentialErr != nil {
		return ctx.CredentialErr
	}
	if !ctx.CredentialInfo.Configured {
		return nil
	}
	req, cancel := requestContext(ctx)
	defer cancel()
	c, err := profileStore(ctx).Load(req, ctx.Profile)
	if err != nil {
		return err
	}
	ctx.Token = c.Token
	report := authorization.Resolve(c.Authorization, "credentials", c.Token != "")
	ctx.Authorization = &report
	return nil
}

func newProfileSelector(setting string) (string, error) {
	switch setting {
	case "", "native":
		return "native", nil
	case "file":
		return "file", nil
	default:
		return "", &CodeError{Code: exitUsage, Err: errors.New("credential_store must be native or file")}
	}
}

type loginStorage struct {
	Default         string `json:"default,omitempty"`
	NativeSupported bool   `json:"native_supported"`
	Hint            string `json:"hint"`
}

func newProfileStorage(setting string) *loginStorage {
	selector, err := newProfileSelector(setting)
	storage := &loginStorage{Default: selector, NativeSupported: credentials.NativeSupported}
	switch {
	case err != nil:
		storage.Hint = "Set credential_store to native or file in your user configuration before login."
	case selector == "file":
		storage.Hint = "Your configuration saves new logins in a plaintext credential file."
	case credentials.NativeSupported:
		storage.Hint = "New logins use macOS Keychain by default. Access has not been checked."
	default:
		storage.Hint = "This build cannot use Keychain. To save a login, add --credential-store=file only if you accept plaintext storage."
	}
	return storage
}

func loginBackend(ctx *Context, explicit string) (string, error) {
	if explicit != "" && explicit != "native" && explicit != "file" {
		return "", &CodeError{Code: exitUsage, Err: fmt.Errorf("--credential-store must be native or file")}
	}
	info, err := profileStore(ctx).Inspect(operationContext(ctx), ctx.Profile)
	if err != nil {
		var e *credentials.Error
		if !errors.As(err, &e) || e.Kind != credentials.Namespace {
			return "", err
		}
	}
	requested := explicit
	if requested == "" && !info.Configured {
		requested, err = newProfileSelector(ctx.Config.CredentialStore)
		if err != nil {
			return "", err
		}
	}
	selected, err := credentials.SelectBackend(info, requested)
	if err != nil {
		return "", err
	}
	// Fail before prompting or starting OAuth. The writer rechecks under lock.
	if info.Recovery != "" || info.OtherProfilePending {
		ctx.CredentialInfo = info
		return "", &credentials.Error{Kind: credentials.Recovery, OtherProfilePending: info.OtherProfilePending}
	}
	return selected, nil
}
func authStorageCommand(ctx *Context, operation string, args []string) error {
	fs := newFlagSet("auth migrate")
	var target string
	var help bool
	bindHelpFlag(fs, &help)
	if operation == "migrate" {
		fs.StringVar(&target, "credential-store", "", "Destination: native or file")
	}
	if err := parseFlagSetInterspersed(fs, args); err != nil {
		return &CodeError{Code: exitUsage, Err: err}
	}
	if help {
		printAuthStorageHelp(ctx.Stdout, operation)
		return nil
	}
	if len(fs.Args()) != 0 {
		return &CodeError{Code: exitUsage, Err: fmt.Errorf("auth %s accepts no positional arguments", operation)}
	}
	if operation == "migrate" && target != "native" && target != "file" {
		return &CodeError{Code: exitUsage, Err: fmt.Errorf("auth migrate requires --credential-store=native|file")}
	}
	req, cancel := requestContext(ctx)
	defer cancel()
	var err error
	if operation == "migrate" {
		err = profileStore(ctx).Migrate(req, ctx.Profile, target)
	} else {
		err = profileStore(ctx).Repair(req, ctx.Profile)
	}
	if err != nil {
		return err
	}
	info, err := profileStore(ctx).Inspect(req, ctx.Profile)
	if err != nil {
		return err
	}
	payload := map[string]any{"profile": ctx.Profile, "operation": operation, "completed": true, "backend": info.Backend}
	if ctx.Mode == output.ModeJSON {
		return output.WriteJSON(ctx.Stdout, payload)
	}
	if ctx.Mode == output.ModeNDJSON {
		return output.WriteNDJSON(ctx.Stdout, []any{payload})
	}
	fmt.Fprintf(ctx.Stdout, "%s completed for profile %q; backend: %s\n", operation, ctx.Profile, info.Backend)
	return nil
}
func storageErrorDetails(err error) map[string]any {
	var e *credentials.Error
	if !errors.As(err, &e) {
		return nil
	}
	details := map[string]any{}
	if e.Committed != nil {
		details["committed"] = *e.Committed
	}
	return details
}
func credentialBackend(ctx *Context) string {
	if ctx.TokenSource == "env" {
		return "environment"
	}
	return ctx.CredentialInfo.Backend
}
