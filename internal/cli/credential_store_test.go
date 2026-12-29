package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/agisilaos/todoist-cli/internal/config"
	"github.com/agisilaos/todoist-cli/internal/credentials"
	"github.com/agisilaos/todoist-cli/internal/output"
)

type cliSecrets struct {
	values       map[string]string
	inaccessible bool
}

func (s *cliSecrets) Probe(context.Context) error {
	if s.inaccessible {
		return &credentials.Error{Kind: credentials.Locked}
	}
	return nil
}
func (s *cliSecrets) Read(_ context.Context, id string) (string, error) {
	if s.inaccessible {
		return "", errors.New("untrusted-secret-from-adapter")
	}
	v, ok := s.values[id]
	if !ok {
		return "", &credentials.Error{Kind: credentials.Missing}
	}
	return v, nil
}
func (s *cliSecrets) Write(_ context.Context, id, token string) error {
	s.values[id] = token
	return nil
}
func (s *cliSecrets) Delete(_ context.Context, id string) error { delete(s.values, id); return nil }
func TestNoActiveBackendWithoutCredentials(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	env := Environment{Getenv: func(string) string { return "" }}
	for _, tc := range []struct {
		args []string
		exit int
	}{
		{[]string{"auth", "status", "--json"}, exitOK},
		{[]string{"auth", "status", "--ndjson"}, exitOK},
		{[]string{"profile", "current", "--json"}, exitNotFound},
	} {
		code, out, _ := executeAuthorizationWithEnvironment(t, path, env, tc.args...)
		var status map[string]any
		if code != tc.exit || json.Unmarshal([]byte(out), &status) != nil || status["configured"] != false ||
			status["backend"] != "none" || status["accessibility"] != "unchecked" {
			t.Errorf("%v: exit %d, backend %q", tc.args, code, status["backend"])
		}
	}
	if _, err := os.Stat(config.CredentialsPathFromConfig(path)); !os.IsNotExist(err) {
		t.Fatal("status should not create credentials")
	}
}

func TestStatusExplainsLoginStorageBeforeSaving(t *testing.T) {
	for _, tc := range []struct {
		config, wantDefault, wantHint string
	}{
		{`{}`, "native", ""},
		{`{"credential_store":"native"}`, "native", ""},
		{`{"credential_store":"file"}`, "file", "plaintext"},
		{`{"credential_store":"invalid"}`, "", "credential_store"},
	} {
		path := filepath.Join(t.TempDir(), "config.json")
		if err := os.WriteFile(path, []byte(tc.config), 0600); err != nil {
			t.Fatal(err)
		}
		env := Environment{Getenv: func(string) string { return "" }}
		for _, mode := range []string{"--json", "--ndjson"} {
			code, out, stderr := executeAuthorizationWithEnvironment(t, path, env, "auth", "status", "--no-input", mode)
			var status struct {
				Backend string
				Storage struct {
					Default         string
					NativeSupported *bool `json:"native_supported"`
					Hint            string
				} `json:"login_storage"`
			}
			if code != 0 || stderr != "" || json.Unmarshal([]byte(out), &status) != nil ||
				status.Backend != "none" || status.Storage.NativeSupported == nil || status.Storage.Default != tc.wantDefault {
				t.Fatalf("incorrect status before login for %s %s: %s", tc.config, mode, out)
			}
			hint := status.Storage.Hint
			if !strings.Contains(hint, tc.wantHint) {
				t.Errorf("missing storage guidance for %s: %s", tc.config, hint)
			}
			if tc.wantDefault == "native" {
				if *status.Storage.NativeSupported {
					if !strings.Contains(hint, "Keychain") {
						t.Errorf("missing Keychain default: %s", hint)
					}
				} else if !strings.Contains(hint, "--credential-store=file") || !strings.Contains(hint, "plaintext") {
					t.Errorf("missing portable opt-in: %s", hint)
				}
			}
			_, human, _ := executeAuthorizationWithEnvironment(t, path, env, "auth", "status")
			if hint == "" || !strings.Contains(human, hint) {
				t.Errorf("human status should explain the same storage choice: %s", human)
			}
		}
	}
}

func TestStatusOmitsLoginStorageDuringRecovery(t *testing.T) {
	for _, recovery := range []string{"cleanup", "rollback"} {
		ctx := newAuthTestContext(t)
		ctx.Mode = output.ModeJSON
		ctx.CredentialInfo.Recovery = recovery
		if err := authStatus(ctx); err != nil {
			t.Fatal(err)
		}
		var status map[string]any
		if err := json.Unmarshal(ctx.Stdout.(*bytes.Buffer).Bytes(), &status); err != nil {
			t.Fatal(err)
		}
		if _, present := status["login_storage"]; present || status["configured"] != false || status["recovery"] != recovery {
			t.Errorf("unexpected status during %s: %v", recovery, status)
		}
	}
}

func TestNativeStatusAndHelpNeverRetrieveSecrets(t *testing.T) {
	t.Setenv("TODOIST_TOKEN", "")
	t.Setenv("TODOIST_PROFILE", "")
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	native := &cliSecrets{values: map[string]string{}}
	store := credentials.New(filepath.Join(dir, "credentials.json"), native, nil)
	if err := store.Save(context.Background(), "default", config.Credential{Token: "fixture-native-token"}, "native"); err != nil {
		t.Fatal(err)
	}
	native.inaccessible = true
	env := profileStoreEnvironment(store)
	for _, args := range [][]string{{"auth", "status", "--json"}, {"auth", "--help"}, {"--help"}} {
		code, out, errOut := executeAuthorizationWithEnvironment(t, path, env, args...)
		if code != 0 || strings.Contains(out+errOut, "fixture-native-token") || strings.Contains(out, "login_storage") {
			t.Fatal("metadata-only command failed or leaked a token")
		}
	}
	code, _, errOut := executeAuthorizationWithEnvironment(t, path, env, "task", "list", "--json")
	if code != 3 || !strings.Contains(errOut, "CREDENTIAL_STORE_IO") || strings.Contains(errOut, "untrusted-secret") {
		t.Fatal("native error contract failed")
	}
	t.Setenv("TODOIST_TOKEN", "environment-fixture")
	code, out, _ := executeAuthorizationWithEnvironment(t, path, env, "auth", "status", "--json")
	if code != 0 || !strings.Contains(out, `"source": "env"`) || !strings.Contains(out, `"backend": "environment"`) || strings.Contains(out, "login_storage") {
		t.Fatal("environment did not bypass native store")
	}
}

func TestCredentialCLISelectionMigrationAndRecoveryCommands(t *testing.T) {
	probe := newAuthTestContext(t)
	authValidationServer(t, probe, 200, "cli-synthetic-token")
	t.Setenv("TODOIST_BASE_URL", probe.Config.BaseURL)
	t.Setenv("TODOIST_TOKEN", "")
	t.Setenv("TODOIST_PROFILE", "")
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	native := &cliSecrets{values: map[string]string{}}
	env := Environment{local: localDependencies{credentialStore: func(configPath string) credentials.Store {
		return credentials.New(config.CredentialsPathFromConfig(configPath), native, nil)
	}}}
	resetInput := func() { env.Stdin = strings.NewReader("cli-synthetic-token\n") }
	resetInput()
	code, out, errOut := executeAuthorizationWithEnvironment(t, path, env, "auth", "login", "--token-stdin", "--json")
	if code != 0 || !strings.Contains(out, `"backend": "keychain"`) || !strings.Contains(out, `"replaced": false`) || strings.Contains(out+errOut, "cli-synthetic-token") {
		t.Fatal("new login did not use native storage safely")
	}
	resetInput()
	code, out, errOut = executeAuthorizationWithEnvironment(t, path, env, "auth", "login", "--token-stdin", "--json")
	if code != 0 || !strings.Contains(out, `"replaced": true`) || strings.Contains(out+errOut, "cli-synthetic-token") || len(native.values) != 1 {
		t.Fatal("native login did not report replacement of the prior credential")
	}
	resetInput()
	code, _, errOut = executeAuthorizationWithEnvironment(t, path, env, "auth", "login", "--token-stdin", "--credential-store=file", "--json")
	if code != 2 || !strings.Contains(errOut, "CREDENTIAL_STORE_SELECTION_CONFLICT") {
		t.Fatal("login silently changed backend")
	}
	code, out, _ = executeAuthorizationWithEnvironment(t, path, env, "auth", "migrate", "--credential-store=file", "--json")
	if code != 0 || !strings.Contains(out, `"backend": "file"`) || len(native.values) != 0 {
		t.Fatal("explicit migration failed")
	}
	code, _, _ = executeAuthorizationWithEnvironment(t, path, env, "auth", "repair", "--json")
	if code != 0 {
		t.Fatal("idempotent repair failed")
	}
	code, _, _ = executeAuthorizationWithEnvironment(t, path, env, "auth", "logout", "--json")
	if code != 0 {
		t.Fatal("logout failed")
	}
	code, out, _ = executeAuthorizationWithEnvironment(t, path, env, "auth", "status", "--json")
	if code != 0 || !strings.Contains(out, `"configured": false`) || !strings.Contains(out, `"backend": "none"`) {
		t.Fatal("logout left profile configured")
	}
	native.inaccessible = true
	resetInput()
	code, _, errOut = executeAuthorizationWithEnvironment(t, path, env, "auth", "login", "--token-stdin", "--json")
	if code != 3 || !strings.Contains(errOut, "CREDENTIAL_STORE_LOCKED") {
		t.Fatal("locked new login did not fail explicitly")
	}
}

func TestProjectConfigurationCannotSelectCredentialBackend(t *testing.T) {
	dir := t.TempDir()
	project := t.TempDir()
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, []byte(`{"credential_store":"file"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, ".todoist.json"), []byte(`{"credential_store":"native"}`), 0600); err != nil {
		t.Fatal(err)
	}
	previous, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(project); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(previous)
	ctx := newAuthTestContext(t)
	ctx.Global.ConfigPath = path
	if err := loadConfig(ctx); err != nil {
		t.Fatal(err)
	}
	ctx.Stdin = strings.NewReader("synthetic-file-token\n")
	authValidationServer(t, ctx, 200, "synthetic-file-token")
	if err := authLogin(ctx, []string{"--token-stdin"}); err != nil {
		t.Fatal(err)
	}
	info, err := profileStore(ctx).Inspect(context.Background(), ctx.Profile)
	if err != nil || info.Backend != "file" {
		t.Fatal("project config overrode user storage choice")
	}
}

type interruptedLoginDisk struct {
	credentials.Disk
	path string
}

func (d interruptedLoginDisk) Write(path string, data []byte) error {
	if path == d.path {
		return errors.New("interrupted credential save")
	}
	return d.Disk.Write(path, data)
}

func TestStatusOmitsLoginStorageDuringOtherProfileRecovery(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "credentials.json")
	store := credentials.New(path, nil, interruptedLoginDisk{path: path})
	err := store.Save(t.Context(), "interrupted", config.Credential{Token: "fixture"}, "file")
	var failure *credentials.Error
	if !errors.As(err, &failure) || failure.Kind != credentials.Recovery {
		t.Fatalf("want interrupted save, got %v", err)
	}
	env := profileStoreEnvironment(store)
	env.Getenv = func(string) string { return "" }
	for _, profile := range []string{"other", "interrupted"} {
		for _, mode := range []string{"--json", "--no-input", "--plain", "--ndjson", "--quiet-json", "--ids-only"} {
			code, out, stderr := executeAuthorizationWithEnvironment(t, filepath.Join(dir, "config.json"), env, "today", "--profile", profile, mode)
			if code != 3 || out != "" || !strings.Contains(stderr, "interrupted profile") || strings.Contains(stderr, "login_storage") || strings.Contains(stderr, "auth login") {
				t.Errorf("unexpected recovery guidance for %s %s: %d %q %q", profile, mode, code, out, stderr)
			}
		}
	}
	for _, mode := range []string{"--json", "--no-input"} {
		code, out, stderr := executeAuthorizationWithEnvironment(t, filepath.Join(dir, "config.json"), env, "auth", "status", "--profile", "other", mode)
		if code != 0 || stderr != "" || strings.Contains(out, "login_storage") || strings.Contains(out, "Keychain") || strings.Contains(out, "plaintext") || strings.Contains(out, "auth repair") {
			t.Errorf("unexpected login or repair advice for another profile: %d %q %q", code, out, stderr)
		}
	}
}

func TestStatusOmitsLoginStorageAndBlocksReplacement(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "credentials.json")
	if err := credentials.New(path, nil, nil).Save(t.Context(), "work", config.Credential{Token: "original"}, "file"); err != nil {
		t.Fatal(err)
	}
	store := credentials.New(path, nil, interruptedLoginDisk{path: path})
	if err := store.Save(t.Context(), "interrupted", config.Credential{Token: "fixture"}, "file"); err == nil {
		t.Fatal("expected interrupted login")
	}
	env := profileStoreEnvironment(store)
	env.Getenv = func(string) string { return "" }
	for _, mode := range []string{"--json", "--no-input"} {
		code, out, stderr := executeAuthorizationWithEnvironment(t, filepath.Join(dir, "config.json"), env, "--profile", "work", "auth", "status", mode)
		if code != 0 || stderr != "" || !(strings.Contains(out, `"other_profile_pending": true`) || strings.Contains(out, "another profile")) {
			t.Errorf("missing directory recovery warning: %d %q %q", code, out, stderr)
		}
	}
	for _, args := range [][]string{{"profile", "remove", "work", "--json"}, {"auth", "repair", "--profile", "work", "--json"}} {
		code, _, stderr := executeAuthorizationWithEnvironment(t, filepath.Join(dir, "config.json"), env, args...)
		if code != 3 || !strings.Contains(stderr, "another profile") || strings.Contains(stderr, "repair_command") {
			t.Errorf("misdirected recovery %v: %d %q", args, code, stderr)
		}
	}
	code, _, stderr := executeAuthorizationWithEnvironment(t, filepath.Join(dir, "config.json"), env, "--profile", "work", "auth", "login", "--token-stdin", "--credential-store=native", "--json")
	if code != 2 || !strings.Contains(stderr, "CREDENTIAL_STORE_SELECTION_CONFLICT") {
		t.Errorf("recovery masked invalid selection: %d %q", code, stderr)
	}
	env.Executable = "./my cli"
	for _, mode := range []string{"--json", "--no-input"} {
		cfg := filepath.Join(dir, "other config.json")
		code, _, stderr := executeAuthorizationWithEnvironment(t, cfg, env, "--profile", "interrupted", "auth", "login", "--token-stdin", mode)
		if code != 3 || !strings.Contains(stderr, "'./my cli' --config "+shellEscape(cfg)+" --profile interrupted auth repair") || strings.Contains(stderr, "todoist auth repair") {
			t.Errorf("lost selected repair: %d %q", code, stderr)
		}
	}
	for _, profile := range []string{"work", "new", "interrupted"} {
		ctx := newAuthTestContext(t)
		ctx.Profile, ctx.Credentials = profile, store
		input := strings.NewReader("invalid token\n")
		ctx.Stdin = input
		err := authLogin(ctx, []string{"--token-stdin", "--credential-store=file"})
		var failure *credentials.Error
		if !errors.As(err, &failure) || failure.Kind != credentials.Recovery || input.Len() != len("invalid token\n") {
			t.Errorf("%s: expected recovery before reading input, got %v", profile, err)
		}
		ctx.oauth.login = func(*Context, oauthConfig) (oauthToken, error) {
			t.Fatal("started OAuth before pending recovery was resolved")
			return oauthToken{}, nil
		}
		err = authLogin(ctx, []string{"--oauth", "--client-id", "fixture", "--credential-store=file"})
		if !errors.As(err, &failure) || failure.Kind != credentials.Recovery {
			t.Errorf("%s: expected recovery before OAuth, got %v", profile, err)
		}
	}
}
