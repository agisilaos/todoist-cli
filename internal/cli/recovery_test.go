package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/agisilaos/todoist-cli/internal/api"
	"github.com/agisilaos/todoist-cli/internal/config"
	"github.com/agisilaos/todoist-cli/internal/credentials"
	"github.com/agisilaos/todoist-cli/internal/output"
)

func TestRecoveryMissingCredentialAndUsage(t *testing.T) {
	t.Setenv("TODOIST_TOKEN", "")
	t.Setenv("TODOIST_PROFILE", "")
	path := filepath.Join(t.TempDir(), "config.json")
	for _, tc := range []struct {
		args []string
		code int
		hint string
	}{
		{[]string{"today", "--no-input"}, 3, "auth login --no-input --token-stdin"},
		{[]string{"task", "add", "--priority", "p9", "--no-input"}, 2, "todoist task add --help"},
		{[]string{"task", "show", "--invalid", "--no-input"}, 2, "todoist task view --help"},
	} {
		code, out, stderr := executeAuthorization(t, path, tc.args...)
		if code != tc.code || out != "" || !strings.Contains(stderr, tc.hint) {
			t.Fatalf("%v: %d %q %q", tc.args, code, out, stderr)
		}
	}
	// The suggested help works before authentication and does not create state.
	code, out, stderr := executeAuthorization(t, path, "task", "add", "--help")
	if code != 0 || !strings.Contains(out, "--priority") || stderr != "" {
		t.Fatalf("help: %d %q %q", code, out, stderr)
	}
	files, err := os.ReadDir(filepath.Dir(path))
	if err != nil || len(files) != 0 {
		t.Fatalf("unexpected state: %v %v", files, err)
	}
	for _, mode := range []string{"--json", "--ndjson", "--plain", "--ids-only", "--quiet-json"} {
		code, out, stderr := executeAuthorization(t, path, "today", "--no-input", mode)
		if code != 3 || out != "" || strings.Contains(stderr, "noninteractive") {
			t.Fatalf("machine contract %s: %d %q %q", mode, code, out, stderr)
		}
		if mode == "--json" || mode == "--ids-only" {
			var value map[string]any
			if json.Unmarshal([]byte(stderr), &value) != nil || len(value) != 4 || value["code"] != "AUTH_TOKEN_MISSING" ||
				value["meta"] == nil {
				t.Fatalf("error envelope: %s", stderr)
			}
			message, _ := value["error"].(string)
			if !strings.Contains(message, "details.status_command") || !strings.Contains(message, "auth status --json") ||
				!strings.Contains(message, "login_storage.hint") ||
				!strings.Contains(message, "--token-stdin") || strings.Contains(message, "auth login --no-input") ||
				strings.Contains(message, "todoist auth login") {
				t.Fatalf("error envelope: %s", stderr)
			}
		} else if stderr != "error: "+errMissingToken.Error()+"\n" || strings.Contains(stderr, "details.status_command") {
			t.Fatalf("text contract: %q", stderr)
		}
	}
}

func TestMissingTokenStatusCommandKeepsSelection(t *testing.T) {
	path := filepath.Join(t.TempDir(), "my config.json")
	env := Environment{Executable: "./my build/todoist", Getenv: func(string) string { return "" }}
	const profile = "Robin's tasks"
	want := `'./my build/todoist' --config '` + path + `' --profile 'Robin'"'"'s tasks' auth status --json`
	for _, mode := range []string{"--json", "--ids-only", "--no-input"} {
		code, out, stderr := executeAuthorizationWithEnvironment(t, path, env, "--profile", profile, "--base-url", "https://unused.invalid", "today", mode)
		if code != 3 || out != "" || (mode != "--no-input" && strings.Contains(stderr, "unused.invalid")) {
			t.Fatalf("%s: %d %q %q", mode, code, out, stderr)
		}
		if mode == "--no-input" {
			if !strings.Contains(stderr, want) || strings.Contains(stderr, "details.status_command") {
				t.Errorf("missing offline command: %s", stderr)
			}
			continue
		}
		var diagnostic struct {
			Details map[string]string `json:"details"`
		}
		if json.Unmarshal([]byte(stderr), &diagnostic) != nil || diagnostic.Details["profile"] != profile || diagnostic.Details["status_command"] != want {
			t.Errorf("%s: %s", mode, stderr)
		}
	}
}

func TestRecoveryUsesSourceExecutableDuringSetup(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	env := Environment{Executable: "./my build/todoist", Stdin: strings.NewReader(""), Getenv: func(string) string { return "" }}
	for _, tc := range []struct {
		args []string
		code int
		hint string
	}{
		{[]string{"today", "--no-input"}, 3, "'./my build/todoist' --config " + shellEscape(path) + " --profile default auth login --no-input --token-stdin"},
		{[]string{"auth", "login"}, 2, "'./my build/todoist' auth login --help"},
	} {
		code, out, stderr := executeAuthorizationWithEnvironment(t, path, env, tc.args...)
		if code != tc.code || out != "" || !strings.Contains(stderr, tc.hint) || strings.Contains(stderr, "todoist auth login") {
			t.Errorf("%v: %d %q %q", tc.args, code, out, stderr)
		}
	}
}

func TestRecoveryManualLoginGuidanceWorks(t *testing.T) {
	for _, tc := range []struct {
		token        string
		status, code int
		sentinel     error
	}{
		{"invalid token", 200, 2, errInvalidManualToken},
		{"synthetic-rejected", 401, 3, errRejectedManualToken},
	} {
		t.Run(tc.token, func(t *testing.T) {
			ctx := newAuthTestContext(t)
			ctx.Global.NoInput = true
			ctx.Mode = output.ModeHuman
			calls := authValidationServer(t, ctx, tc.status, tc.token)
			ctx.Stdin = strings.NewReader(tc.token)
			err := authLogin(ctx, []string{"--token-stdin", "--credential-store=file"})
			if toExitCode(err) != tc.code || !errors.Is(err, tc.sentinel) {
				t.Fatalf("login: %v", err)
			}
			writeError(ctx, err)
			stderr := ctx.Stderr.(*bytes.Buffer).String()
			if !strings.Contains(stderr, "same command") || !strings.Contains(stderr, "on stdin") || !strings.Contains(stderr, "--no-input --token-stdin") ||
				strings.Contains(stderr, "`todoist auth login`") || strings.Contains(stderr, tc.token) {
				t.Fatalf("unsafe diagnostic: %s", stderr)
			}
			if tc.code == 2 && calls.Load() != 0 {
				t.Fatal("invalid input reached API")
			}
			// Repeat the original command with a fresh token on stdin.
			authValidationServer(t, ctx, 200, "synthetic-accepted")
			ctx.Stdin = strings.NewReader("synthetic-accepted")
			if err := authLogin(ctx, []string{"--token-stdin", "--credential-store=file"}); err != nil {
				t.Fatal(err)
			}
			saved, err := credentials.New(config.CredentialsPathFromConfig(ctx.ConfigPath), nil, nil).Load(context.Background(), ctx.Profile)
			if err != nil || saved.Token != "synthetic-accepted" {
				t.Fatalf("credential not saved: %v", err)
			}
		})
	}
}

func TestRecoveryRejectedReplacementKeepsTodayReadable(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.Header.Get("Authorization") != "Bearer accepted" {
			http.Error(w, "provider response", http.StatusUnauthorized)
			return
		}
		switch r.URL.Path {
		case "/projects":
			_, _ = w.Write([]byte(`{"results":[]}`))
		case "/tasks/filter":
			_, _ = w.Write([]byte(`{"results":[{"id":"42","content":"Notebook"}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	configPath := filepath.Join(t.TempDir(), "my config", "config.json")
	run := func(token string, args ...string) (int, string, string) {
		env := Environment{Stdin: strings.NewReader(token), Getenv: func(string) string { return "" }}
		flags := []string{"--profile", "work items", "--base-url", server.URL, "--no-input"}
		return executeAuthorizationWithEnvironment(t, configPath, env, append(flags, args...)...)
	}
	login := []string{"auth", "login", "--token-stdin", "--credential-store=file", "--json", "--quiet-json"}
	if code, _, diagnostic := run("accepted", login...); code != 0 {
		t.Fatal(diagnostic)
	}
	code, out, diagnostic := run("bad-secret", login...)
	var failure struct {
		Code  string
		Error string
		Meta  map[string]string
	}
	if code != 3 || out != "" || strings.Count(diagnostic, "\n") != 1 ||
		json.Unmarshal([]byte(diagnostic), &failure) != nil || failure.Meta == nil ||
		failure.Code != "AUTH_TOKEN_REJECTED" || !strings.Contains(failure.Error, "unchanged") ||
		!strings.Contains(failure.Error, "same command") || !strings.Contains(failure.Error, "on stdin") ||
		strings.Contains(diagnostic, "todoist auth login") || strings.Contains(diagnostic, "bad-secret") ||
		strings.Contains(diagnostic, "provider response") {
		t.Fatal("expected a safe, classified JSON rejection with a usable stdin retry")
	}
	code, out, diagnostic = run("", "today", "--json")
	if code != 0 || !strings.Contains(out, "Notebook") || diagnostic != "" {
		t.Fatalf("saved login no longer usable: %d %q %q", code, out, diagnostic)
	}
	if code, out, diagnostic := run("accepted", login...); code != 0 || !strings.Contains(out, `"stored": true`) || diagnostic != "" {
		t.Fatal("retrying the original invocation with fresh input did not succeed")
	}
}

func TestRecoveryAPI401AndOverride(t *testing.T) {
	t.Setenv("TODOIST_TOKEN", "synthetic-override")
	t.Setenv("TODOIST_PROFILE", "work")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Error("unexpected mutation")
		}
		http.Error(w, "synthetic-override", http.StatusUnauthorized)
	}))
	defer server.Close()
	t.Setenv("TODOIST_BASE_URL", server.URL)
	path := filepath.Join(t.TempDir(), "config.json")
	code, out, stderr := executeAuthorization(t, path, "task", "view", "id:fixture", "--no-input")
	if code != 3 || out != "" || !strings.Contains(stderr, "Earlier actions may have succeeded") || strings.Contains(stderr, "synthetic-override") {
		t.Fatalf("401: %d %q %q", code, out, stderr)
	}
	if strings.Contains(stderr, "auth login") || !strings.Contains(stderr, "unset TODOIST_TOKEN") || !strings.Contains(stderr, "--profile work auth status --json") {
		t.Fatalf("environment rejection suggested replacing the stored credential: %s", stderr)
	}
	code, out, stderr = executeAuthorization(t, path, "auth", "status", "--no-input", "--json")
	if code != 0 || !strings.Contains(out, `"source": "env"`) || !strings.Contains(out, `"profile": "work"`) || stderr != "" {
		t.Fatalf("status: %d %q %q", code, out, stderr)
	}
}

type unavailableRecoverySecrets struct{ cliSecrets }

func (*unavailableRecoverySecrets) Probe(context.Context) error {
	return &credentials.Error{Kind: credentials.Unavailable}
}

func TestRecoveryUnavailableStorage(t *testing.T) {
	ctx := newAuthTestContext(t)
	ctx.Mode = output.ModeHuman
	ctx.Global.NoInput = true
	ctx.Credentials = credentials.New(config.CredentialsPathFromConfig(ctx.ConfigPath), &unavailableRecoverySecrets{}, nil)
	ctx.Stdin = strings.NewReader("synthetic-token")
	authValidationServer(t, ctx, 200, "synthetic-token")
	// Override the fixture's default file selection to request the unavailable backend.
	err := authLogin(ctx, []string{"--token-stdin", "--credential-store=native"})
	var storage *credentials.Error
	if !errors.As(err, &storage) || storage.Kind != credentials.Unavailable || toExitCode(err) != 3 {
		t.Fatalf("storage: %v", err)
	}
	writeError(ctx, err)
	if !strings.Contains(ctx.Stderr.(*bytes.Buffer).String(), "Only for a new or file-backed profile") {
		t.Fatal("missing storage limits")
	}
	if err := authStatus(ctx); err != nil {
		t.Fatalf("offline status: %v", err)
	}
	authValidationServer(t, ctx, 200, "synthetic-token")
	ctx.Stdin = strings.NewReader("synthetic-token")
	if err := authLogin(ctx, []string{"--token-stdin", "--credential-store=file"}); err != nil {
		t.Fatalf("explicit fallback: %v", err)
	}
}

func TestRecoveryMachineErrorContracts(t *testing.T) {
	cases := []struct {
		err  error
		code string
	}{
		{&CodeError{Code: 3, Err: errMissingToken}, "AUTH_TOKEN_MISSING"},
		{&manualLoginFailure{&CodeError{Code: 2, Err: errInvalidManualToken}, true}, "AUTH_TOKEN_INVALID"},
		{&manualLoginFailure{&CodeError{Code: 3, Err: errRejectedManualToken}, true}, "AUTH_TOKEN_REJECTED"},
		{&manualLoginFailure{&CodeError{Code: 1, Err: errUnverifiedManualToken}, false}, "AUTH_TOKEN_UNVERIFIED"},
		{&credentials.Error{Kind: credentials.Unavailable}, "CREDENTIAL_STORE_UNAVAILABLE"},
		{&api.APIError{Status: 401}, ""},
		{&CodeError{Code: 2, Err: errors.New("invalid input")}, ""},
	}
	for _, tc := range cases {
		err := tc.err
		for _, opts := range []GlobalOptions{{JSON: true}, {NDJSON: true}, {Plain: true}, {IDsOnly: true}, {QuietJSON: true}} {
			ctx := newAuthTestContext(t)
			ctx.Global = opts
			ctx.HelpPath = "task add"
			ctx.Mode, _ = output.DetectMode(opts.JSON, opts.Plain, opts.NDJSON, opts.IDsOnly, false)
			writeError(ctx, err)
			got := ctx.Stderr.(*bytes.Buffer).String()
			if opts.JSON || opts.IDsOnly {
				var value map[string]any
				wantMessage := err.Error()
				if tc.code == "AUTH_TOKEN_MISSING" {
					wantMessage = missingTokenJSONMessage
				}
				if json.Unmarshal([]byte(got), &value) != nil || value["error"] != wantMessage {
					t.Fatalf("machine error: %s", got)
				}
				wantKeys := 2
				if tc.code != "" {
					if value["code"] != tc.code || strings.Contains(got, "todoist auth login") {
						t.Fatalf("unexpected recovery for %s: %s", tc.code, got)
					}
					if tc.code == "AUTH_TOKEN_UNVERIFIED" && (!strings.Contains(got, "hidden prompt") || strings.Contains(got, "--token-stdin")) {
						t.Errorf("prompt verification should keep the prompt: %s", got)
					}
					wantKeys = 3
				}
				if tc.code == "AUTH_TOKEN_MISSING" || tc.code == "CREDENTIAL_STORE_UNAVAILABLE" {
					wantKeys = 4
				}
				if tc.code == "CREDENTIAL_STORE_UNAVAILABLE" && (!strings.Contains(got, "--credential-store=file") || !strings.Contains(got, "plaintext")) {
					t.Errorf("missing explicit storage guidance: %s", got)
				}
				if len(value) != wantKeys {
					t.Fatalf("new fields: %s", got)
				}
			} else if got != "error: "+err.Error()+"\n" {
				t.Fatalf("changed text error: %s", got)
			}
		}
	}
}

func TestRecoveryUncertainReviewInspectionDoesNotRepeatMutation(t *testing.T) {
	fixture, ctx := newReviewFixture(t)
	fixture.uncertain = true
	plan := fixtureReviewPlan(t, ctx)
	results, cause := applyReviewPlan(ctx, plan)
	if cause == nil {
		t.Fatal("expected uncertain failure")
	}
	ctx.Mode = output.ModeHuman
	if err := writeReviewReport(ctx, plan, results, "applied", "saved-plan.json", cause); err != nil {
		t.Fatal(err)
	}
	hint := ctx.Stderr.(*bytes.Buffer).String()
	if !strings.Contains(hint, "literal reference: \"id:2\"") || !strings.Contains(hint, "Do not reapply") || !strings.Contains(hint, "completed history") {
		t.Fatalf("guidance: %s", hint)
	}
	before, err := os.ReadFile(replayJournalPath(ctx))
	if err != nil {
		t.Fatal(err)
	}
	count := len(fixture.writes)
	if err := taskView(ctx, []string{"id:2", "--full"}); err != nil {
		t.Fatal(err)
	}
	if len(fixture.writes) != count {
		t.Fatal("inspection mutated")
	}
	if _, err := applyReviewPlan(ctx, plan); toExitCode(err) != 5 {
		t.Fatalf("replay not blocked: %v", err)
	}
	after, err := os.ReadFile(replayJournalPath(ctx))
	if err != nil || !bytes.Equal(before, after) || len(fixture.writes) != count {
		t.Fatal("recovery changed evidence or repeated mutation")
	}
	for _, opts := range []GlobalOptions{{JSON: true}, {NDJSON: true}, {Plain: true}} {
		ctx.Global = opts
		ctx.Mode, _ = output.DetectMode(opts.JSON, opts.Plain, opts.NDJSON, false, false)
		ctx.Stdout = &bytes.Buffer{}
		ctx.Stderr = &bytes.Buffer{}
		if err := writeReviewReport(ctx, plan, results, "applied", "saved-plan.json", cause); err != nil {
			t.Fatal(err)
		}
		if ctx.Stderr.(*bytes.Buffer).Len() != 0 {
			t.Fatal("human hints leaked to machine client")
		}
		if !opts.Plain {
			report := readReviewReport(t, ctx)
			if !report.Tasks[0].Actions[0].RemoteOutcomeUncertain {
				t.Fatal("lost uncertainty")
			}
		}
	}
}

func TestRecoveryMissingNativeCredential(t *testing.T) {
	ctx := newAuthTestContext(t)
	ctx.Global.NoInput = true
	native := &cliSecrets{values: map[string]string{}}
	ctx.Credentials = credentials.New(config.CredentialsPathFromConfig(ctx.ConfigPath), native, nil)
	if err := ctx.Credentials.Save(context.Background(), ctx.Profile, config.Credential{Token: "synthetic-lost"}, "native"); err != nil {
		t.Fatal(err)
	}
	native.values = map[string]string{}
	inspectProfile(ctx)
	err := ensureClient(ctx)
	var storage *credentials.Error
	if !errors.As(err, &storage) || storage.Kind != credentials.Missing {
		t.Fatalf("missing native credential: %v", err)
	}
	writeError(ctx, err)
	if !strings.Contains(ctx.Stderr.(*bytes.Buffer).String(), "auth login --no-input --token-stdin") {
		t.Fatal("no noninteractive recovery")
	}
	if err := authStatus(ctx); err != nil {
		t.Fatal(err)
	}
	authValidationServer(t, ctx, 200, "synthetic-replacement")
	ctx.Stdin = strings.NewReader("synthetic-replacement")
	if err := authLogin(ctx, []string{"--token-stdin"}); err != nil {
		t.Fatal(err)
	}
	saved, err := ctx.Credentials.Load(context.Background(), ctx.Profile)
	if err != nil || saved.Token != "synthetic-replacement" {
		t.Fatalf("replacement not available: %v", err)
	}
}

func TestTaskViewMissingReferenceRecovery(t *testing.T) {
	t.Setenv("TODOIST_TOKEN", "")
	t.Setenv("TODOIST_PROFILE", "")
	path := filepath.Join(t.TempDir(), "config.json")
	for _, command := range []string{"view", "show"} {
		code, out, stderr := executeAuthorization(t, path, "task", command, "--no-input")
		want := "error: task view requires id or text reference\nExample: todoist task view id:<id> (replace <id> with a task ID)\nSee: todoist task view --help\n"
		if code != exitUsage || out != "" || stderr != want {
			t.Fatalf("%s: exit=%d stdout=%q stderr=%q", command, code, out, stderr)
		}
	}
	files, err := os.ReadDir(filepath.Dir(path))
	if err != nil || len(files) != 0 {
		t.Fatalf("unexpected state: %v %v", files, err)
	}
}

func TestTaskDeleteMissingTargetBeforeCredentials(t *testing.T) {
	for _, token := range []string{"", "synthetic"} {
		t.Run(token, func(t *testing.T) {
			t.Setenv("TODOIST_TOKEN", token)
			t.Setenv("TODOIST_PROFILE", "")
			path := filepath.Join(t.TempDir(), "config.json")
			for _, action := range []string{"delete", "rm", "del"} {
				for _, extra := range [][]string{nil, {"--yes"}, {"--dry-run", "--yes"}, {"--id", " "}} {
					args := append([]string{"task", action, "--no-input"}, extra...)
					code, out, stderr := executeAuthorization(t, path, args...)
					want := "error: task delete requires --id or a reference\nExample: todoist task delete --id <id> --yes (replace <id> with a task ID)\nSee: todoist task delete --help\n"
					if code != exitUsage || out != "" || stderr != want {
						t.Fatalf("args=%v exit=%d stdout=%q stderr=%q", args, code, out, stderr)
					}
				}
			}
			files, err := os.ReadDir(filepath.Dir(path))
			if err != nil || len(files) != 0 {
				t.Fatalf("unexpected state: %v %v", files, err)
			}
		})
	}
}

func TestTaskDeleteMissingTargetMachineRecovery(t *testing.T) {
	t.Setenv("TODOIST_TOKEN", "")
	t.Setenv("TODOIST_PROFILE", "")
	path := filepath.Join(t.TempDir(), "config.json")
	for _, mode := range []string{"--json", "--ndjson", "--plain", "--quiet-json"} {
		code, out, stderr := executeAuthorization(t, path, "task", "delete", "--no-input", mode)
		if code != exitUsage || out != "" {
			t.Fatalf("%s: exit=%d stdout=%q stderr=%q", mode, code, out, stderr)
		}
		if mode == "--json" {
			var value map[string]any
			if json.Unmarshal([]byte(stderr), &value) != nil || len(value) != 2 || value["error"] != errMissingTaskDeleteRef.Error() {
				t.Fatalf("%s error envelope: %s", mode, stderr)
			}
		} else if stderr != "error: "+errMissingTaskDeleteRef.Error()+"\n" {
			t.Fatalf("%s text contract: %q", mode, stderr)
		}
	}
}

func TestRecoveryKeepsLoginDestination(t *testing.T) {
	for _, failure := range []error{errMissingToken, &credentials.Error{Kind: credentials.Missing}, &credentials.Error{Kind: credentials.Unavailable}, &api.APIError{Status: 401}} {
		ctx := newAuthTestContext(t)
		ctx.Profile = "team west"
		ctx.executable = "./my cli"
		ctx.Global.NoInput = true
		ctx.Global.BaseURL = "https://example.invalid/api"
		writeError(ctx, failure)
		got := ctx.Stderr.(*bytes.Buffer).String()
		target := "'./my cli' --config " + shellEscape(ctx.ConfigPath) + " --profile 'team west'"
		if !strings.Contains(got, target+" auth status --json") || !strings.Contains(got, target+" --base-url https://example.invalid/api auth login") {
			t.Errorf("%v lost selected destination: %s", failure, got)
		}
	}
}

func TestRecoveryFailedMigrationPreservesLogin(t *testing.T) {
	dir := t.TempDir()
	store := credentials.New(filepath.Join(dir, "credentials.json"), nil, nil)
	if err := store.Save(t.Context(), "work", config.Credential{Token: "fixture"}, "file"); err != nil {
		t.Fatal(err)
	}
	env := profileStoreEnvironment(store)
	env.Getenv = func(string) string { return "" }
	code, out, stderr := executeAuthorizationWithEnvironment(t, filepath.Join(dir, "config.json"), env, "--profile", "work", "auth", "migrate", "--credential-store=native")
	if code != 3 || out != "" || strings.Contains(stderr, "auth login") || !strings.Contains(stderr, "auth migrate") {
		t.Errorf("unsafe migration advice: %d %q %q", code, out, stderr)
	}
	if got, err := store.Load(t.Context(), "work"); err != nil || got.Token != "fixture" {
		t.Fatal("failed migration changed the stored credential")
	}
}

func TestRecoveryOAuthStorageKeepsMethodAndScope(t *testing.T) {
	for _, method := range []string{"--oauth", "--oauth-device"} {
		t.Run(method, func(t *testing.T) {
			ctx := newAuthTestContext(t)
			ctx.Credentials = credentials.New(config.CredentialsPathFromConfig(ctx.ConfigPath), &unavailableRecoverySecrets{}, nil)
			ctx.Global.NoInput = true
			args := []string{method, "--client-id", "fixture", "--read-only", "--credential-store=native"}
			login := func(_ *Context, cfg oauthConfig) (oauthToken, error) {
				if !cfg.ReadOnly {
					t.Fatal("missing read-only request")
				}
				return oauthToken{AccessToken: "fixture"}, nil
			}
			if method == "--oauth-device" {
				args = append(args, "--oauth-device-url", "https://example.invalid/device")
				defer stubPerformOAuthDeviceLogin(ctx, login)()
			} else {
				defer stubPerformOAuthLogin(ctx, login)()
			}
			err := authLogin(ctx, args)
			var storage *credentials.Error
			if !errors.As(err, &storage) || storage.Kind != credentials.Unavailable {
				t.Fatalf("expected unavailable storage, got %v", err)
			}
			writeError(ctx, err)
			got := ctx.Stderr.(*bytes.Buffer).String()
			if !strings.Contains(got, method) || !strings.Contains(got, "--read-only") || strings.Contains(got, "--token-stdin") {
				t.Errorf("retry dropped OAuth options: %s", got)
			}
		})
	}
}

func TestRecoveryAbsentProfileCannotMigrate(t *testing.T) {
	env := Environment{Getenv: func(string) string { return "" }}
	code, out, stderr := executeAuthorizationWithEnvironment(t, filepath.Join(t.TempDir(), "config.json"), env, "--profile", "absent", "auth", "migrate", "--credential-store=native")
	if code != 3 || out != "" || !strings.Contains(stderr, "no credential to migrate") || strings.Contains(stderr, "Retry the same auth migrate") {
		t.Fatalf("unexpected migration guidance: %d %q %q", code, out, stderr)
	}
}

type missingDestinationSecrets struct{ cliSecrets }

func (*missingDestinationSecrets) Read(context.Context, string) (string, error) {
	return "", &credentials.Error{Kind: credentials.Missing}
}

func TestRecoveryFailedMigrationVerificationKeepsSource(t *testing.T) {
	dir := t.TempDir()
	native := &missingDestinationSecrets{cliSecrets{values: map[string]string{}}}
	store := credentials.New(filepath.Join(dir, "credentials.json"), native, nil)
	if err := store.Save(t.Context(), "work", config.Credential{Token: "fixture"}, "file"); err != nil {
		t.Fatal(err)
	}
	env := profileStoreEnvironment(store)
	env.Getenv = func(string) string { return "" }
	code, out, stderr := executeAuthorizationWithEnvironment(t, filepath.Join(dir, "config.json"), env, "--profile", "work", "auth", "migrate", "--credential-store=native")
	if code != 3 || out != "" || strings.Contains(stderr, "no credential to migrate") || !strings.Contains(stderr, "Retry the same auth migrate") {
		t.Errorf("incorrect advice for a missing destination: %d %q %q", code, out, stderr)
	}
	if got, err := store.Load(t.Context(), "work"); err != nil || got.Token != "fixture" || len(native.values) != 0 {
		t.Fatal("failed verification did not roll back to the file credential")
	}
}

func TestRecoveryInspectsStoredProfileWithOverride(t *testing.T) {
	for _, path := range []string{"auth login", "auth migrate"} {
		ctx := newAuthTestContext(t)
		ctx.HelpPath = path
		ctx.Getenv = func(key string) string {
			if key == "TODOIST_TOKEN" {
				return "synthetic-override"
			}
			return ""
		}
		writeError(ctx, &credentials.Error{Kind: credentials.Unavailable})
		got := ctx.Stderr.(*bytes.Buffer).String()
		if !strings.Contains(got, "(unset TODOIST_TOKEN && "+setupCommand(ctx, "auth", "status", "--json")+")") || strings.Contains(got, "synthetic-override") {
			t.Errorf("%s did not isolate stored credentials: %s", path, got)
		}
	}
}

func TestRecoveryPreservesConfigTraversal(t *testing.T) {
	ctx := newAuthTestContext(t)
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	cwd, err = filepath.EvalSymlinks(cwd)
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"config.json", "link/../config.json", cwd + "/link/../config.json"} {
		want := path
		if !filepath.IsAbs(path) {
			want = cwd + string(os.PathSeparator) + path
		}
		ctx.ConfigPath = path
		for _, cmd := range []string{statusCommand(ctx), loginRetryCommand(ctx), credentialCommand(ctx, "work", "today"), credentialCommand(ctx, "work", "auth", "repair"), credentialCommand(ctx, "", "profile", "remove", "work")} {
			if !strings.Contains(cmd, "--config "+shellEscape(want)+" ") {
				t.Errorf("config path %q changed in %q", path, cmd)
			}
		}
	}
}

func TestRecoveryAnchorsToPhysicalCredentialDirectory(t *testing.T) {
	root := t.TempDir()
	real := filepath.Join(root, "physical", "child")
	link := filepath.Join(root, "logical")
	if err := os.MkdirAll(real, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(real, link); err != nil {
		t.Fatal(err)
	}
	t.Chdir(real)
	t.Setenv("PWD", link)
	path := "../config.json"
	want := config.CredentialsPathFromConfig(path)
	if err := os.WriteFile(want, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	original, err := os.Stat(want)
	if err != nil {
		t.Fatal(err)
	}
	retry, err := config.AnchorPath(path)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.Stat(config.CredentialsPathFromConfig(retry))
	if err != nil || !filepath.IsAbs(retry) || !os.SameFile(original, got) {
		t.Fatalf("retry %q changed credential destination: %v", retry, err)
	}
	native := &cliSecrets{values: map[string]string{}}
	relative := credentials.New(want, native, nil)
	absolute := credentials.New(config.CredentialsPathFromConfig(retry), native, nil)
	if err := relative.Save(t.Context(), "work", config.Credential{Token: "original"}, "native"); err != nil {
		t.Fatal(err)
	}
	if c, err := absolute.Load(t.Context(), "work"); err != nil || c.Token != "original" {
		t.Errorf("retry cannot read native login: %v", err)
	}
	interrupted := credentials.New(want, native, interruptedLoginDisk{path: want})
	err = interrupted.Save(t.Context(), "work", config.Credential{Token: "replacement"}, "native")
	var failure *credentials.Error
	if !errors.As(err, &failure) || failure.Kind != credentials.Recovery {
		t.Fatalf("expected interrupted replacement, got %v", err)
	}
	if err := absolute.Repair(t.Context(), "work"); err != nil {
		t.Fatalf("retry cannot repair: %v", err)
	}
	if c, err := relative.Load(t.Context(), "work"); err != nil || c.Token != "original" || len(native.values) != 1 {
		t.Fatal("repair did not preserve the original login")
	}
}

func TestRecoveryKeepsRepairExecutable(t *testing.T) {
	ctx := newAuthTestContext(t)
	ctx.executable = "./my build/todoist"
	for _, cmd := range []string{credentialCommand(ctx, "work", "auth", "repair"), credentialCommand(ctx, "", "profile", "remove", "work")} {
		if !strings.HasPrefix(cmd, "'./my build/todoist' ") {
			t.Errorf("lost executable: %s", cmd)
		}
	}
}

func TestRecoveryConfigParentThroughSymlink(t *testing.T) {
	root := t.TempDir()
	real := filepath.Join(root, "physical")
	if err := os.MkdirAll(filepath.Join(real, "child"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(real, "child"), filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}
	t.Chdir(root)
	if err := os.WriteFile(filepath.Join(real, "config.json"), []byte(`{"credential_store":"file"}`), 0600); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"link/../config.json", root + "/link/../config.json"} {
		ctx := newAuthTestContext(t)
		ctx.Global.ConfigPath = path
		ctx.Getenv = func(string) string { return "" }
		if err := loadConfig(ctx); err == nil || !strings.Contains(err.Error(), "reconcile") {
			t.Fatalf("accepted ambiguous directory: %v", err)
		}
		ctx.Global.ConfigPath = filepath.Join(real, "config.json")
		if err := loadConfig(ctx); err != nil {
			t.Fatal(err)
		}
		if ctx.Config.CredentialStore != "file" {
			t.Fatal("wrong config")
		}
		if err := profileStore(ctx).Save(t.Context(), "work", config.Credential{Token: "fixture"}, "file"); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(filepath.Join(real, "credentials.json")); err != nil {
			t.Errorf("missing physical credential: %v", err)
		}
		if _, err := os.Stat(filepath.Join(root, "credentials.json")); !os.IsNotExist(err) {
			t.Fatal("wrote to unrelated logical directory")
		}
	}
}

func TestRecoveryConfigSelectionAndAgentState(t *testing.T) {
	root := t.TempDir()
	real := filepath.Join(root, "physical")
	for _, dir := range []string{filepath.Join(real, "child"), filepath.Join(real, "todoist"), filepath.Join(root, "todoist")} {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	link := filepath.Join(root, "link")
	if err := os.Symlink(filepath.Join(real, "child"), link); err != nil {
		t.Fatal(err)
	}
	xdg := link + "/.."
	for _, setting := range []string{"XDG_CONFIG_HOME", "TODOIST_CONFIG"} {
		value := xdg
		if setting == "TODOIST_CONFIG" {
			value += "/todoist/config.json"
		}
		env := Environment{Getenv: func(key string) string {
			if key == setting {
				return value
			}
			return ""
		}}
		ctx := newAuthTestContext(t)
		ctx.Getenv = env.Getenv
		if err := loadConfig(ctx); err == nil || !strings.Contains(err.Error(), "reconcile") {
			t.Fatalf("%s accepted ambiguous config", setting)
		}
		for _, state := range []string{"agent_policy.json", "agent_replay.json"} {
			path := filepath.Join(root, "todoist", state)
			if err := os.WriteFile(path, []byte("{}"), 0600); err != nil {
				t.Fatal(err)
			}
			for _, cmd := range []string{"agent", "review"} {
				var out, stderr bytes.Buffer
				code := ExecuteWithEnvironment([]string{cmd, "apply"}, &out, &stderr, env)
				if code == 0 || !strings.Contains(stderr.String(), "reconcile") {
					t.Errorf("%s %s ignored %s: %s", setting, cmd, state, stderr.String())
				}
			}
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestRecoveryRejectsDirectoryConfig(t *testing.T) {
	root := t.TempDir()
	child := filepath.Join(root, "child")
	if err := os.Mkdir(child, 0700); err != nil {
		t.Fatal(err)
	}
	t.Chdir(child)
	path := filepath.Join(root, "credentials.json")
	store := credentials.New(path, nil, nil)
	if err := store.Save(t.Context(), "work", config.Credential{Token: "original"}, "file"); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"../missing/", "../missing/.", "../missing/..", "../", "..", "."} {
		env := Environment{Getenv: func(string) string { return "" }}
		code, _, _ := executeAuthorizationWithEnvironment(t, path, env, "--profile", "work", "auth", "logout")
		if code == 0 {
			t.Errorf("accepted directory path %q", path)
		}
		if c, err := store.Load(t.Context(), "work"); err != nil || c.Token != "original" {
			t.Fatal("parent credential changed")
		}
	}
}

func TestRecoveryAmbiguousProfile(t *testing.T) {
	root := t.TempDir()
	real := filepath.Join(root, "physical")
	if err := os.MkdirAll(filepath.Join(real, "child"), 0700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "link")
	if err := os.Symlink(filepath.Join(real, "child"), link); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{root, real} {
		store := credentials.New(filepath.Join(dir, "credentials.json"), nil, nil)
		if err := store.Save(t.Context(), "work", config.Credential{Token: "fixture"}, "file"); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{{"auth", "logout"}, {"profile", "remove", "work"}, {"planner"}, {"agent", "planner"}} {
		code, _, stderr := executeAuthorizationWithEnvironment(t, link+"/../config.json", Environment{Getenv: func(string) string { return "" }}, append([]string{"--profile", "work"}, args...)...)
		if code == 0 || !strings.Contains(stderr, "reconcile") {
			t.Errorf("did not stop %v: %s", args, stderr)
		}
	}
	for _, dir := range []string{root, real} {
		store := credentials.New(filepath.Join(dir, "credentials.json"), nil, nil)
		if c, err := store.Load(t.Context(), "work"); err != nil || c.Token != "fixture" {
			t.Error("credential lost")
		}
	}
}

func TestRecoveryOptionShapedRemoval(t *testing.T) {
	for _, name := range []string{"--help", "-h", "--json", "--"} {
		for _, mode := range []output.Mode{output.ModeJSON, output.ModeHuman} {
			ctx := newAuthTestContext(t)
			ctx.Mode = mode
			writeError(ctx, &profileStorageError{Profile: name, Err: &credentials.Error{Kind: credentials.Cleanup}})
			if got := ctx.Stderr.(*bytes.Buffer).String(); !strings.Contains(got, "profile remove -- "+name) {
				t.Errorf("lost literal profile %s: %s", name, got)
			}
		}
	}
}

func TestRecoveryUnknownRemovalOwner(t *testing.T) {
	for _, mode := range []output.Mode{output.ModeHuman, output.ModeJSON} {
		ctx := newAuthTestContext(t)
		ctx.Mode = mode
		ctx.CredentialInfo.Recovery = "rollback"
		writeError(ctx, &profileStorageError{Profile: "work", Err: &credentials.Error{Kind: credentials.Recovery}})
		got := ctx.Stderr.(*bytes.Buffer).String()
		if strings.Contains(got, "auth repair") || strings.Contains(got, "profile remove") || !strings.Contains(got, "preserve") {
			t.Errorf("unverified repair target: %s", got)
		}
	}
}

func TestRecoveryRepairBeforeRemoval(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "credentials.json")
	store := credentials.New(path, nil, interruptedLoginDisk{path: path})
	if err := store.Save(t.Context(), "work", config.Credential{Token: "fixture"}, "file"); err == nil {
		t.Fatal("expected interrupted login")
	}
	env := profileStoreEnvironment(store)
	for _, mode := range []string{"--json", "--no-input"} {
		code, _, stderr := executeAuthorizationWithEnvironment(t, filepath.Join(dir, "config.json"), env, "profile", "remove", "work", mode)
		if code != 3 || !strings.Contains(stderr, "--profile work auth repair") || strings.Contains(stderr, "profile remove") || strings.Contains(stderr, "retry_command") {
			t.Errorf("misdirected retry: %s", stderr)
		}
	}
}

func TestRecoveryMigrationWithOverride(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "credentials.json")
	store := credentials.New(path, nil, interruptedLoginDisk{path: path})
	if err := store.Save(t.Context(), "work", config.Credential{Token: "fixture"}, "file"); err == nil {
		t.Fatal("expected interrupted login")
	}
	env := profileStoreEnvironment(store)
	env.Getenv = func(k string) string {
		if k == "TODOIST_TOKEN" {
			return "fixture-env"
		}
		return ""
	}
	for _, name := range []string{"work", "other"} {
		code, _, stderr := executeAuthorizationWithEnvironment(t, filepath.Join(dir, "config.json"), env, "--profile", name, "auth", "migrate", "--credential-store=file", "--json")
		if code != 3 || !strings.Contains(stderr, "CREDENTIAL_RECOVERY_REQUIRED") {
			t.Errorf("%s: %d %q", name, code, stderr)
		}
	}
}

func TestRecoveryMachineStatusOmitsAdvice(t *testing.T) {
	for _, flag := range []string{"--plain", "--quiet-json"} {
		code, out, stderr := executeAuthorization(t, filepath.Join(t.TempDir(), "config.json"), "auth", "status", flag)
		if code != 0 || stderr != "" || strings.Count(out, "\n") != 1 {
			t.Errorf("%s unexpected output %d %q %q", flag, code, out, stderr)
		}
	}
}

func TestRecoveryPlainStatusKeepsState(t *testing.T) {
	for _, state := range []string{"cleanup", "rollback"} {
		for _, opts := range []GlobalOptions{{Plain: true}, {QuietJSON: true}} {
			ctx := newAuthTestContext(t)
			ctx.Global = opts
			ctx.CredentialInfo.Recovery = state
			if err := authStatus(ctx); err != nil {
				t.Fatal(err)
			}
			out := ctx.Stdout.(*bytes.Buffer).String()
			if !strings.Contains(out, "credential recovery: "+state+"\n") || strings.Contains(out, "auth repair") {
				t.Errorf("status lost %s: %q", state, out)
			}
		}
	}
}

func TestRecoveryLogicalWorkingDirectoryCannotRedirectState(t *testing.T) {
	root := t.TempDir()
	real := filepath.Join(root, "physical", "child")
	link := filepath.Join(root, "logical")
	if err := os.MkdirAll(real, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(real, link); err != nil {
		t.Fatal(err)
	}
	t.Chdir(real)
	t.Setenv("PWD", link)
	ctx := newAuthTestContext(t)
	ctx.Global.ConfigPath = "../config.json"
	ctx.Getenv = func(string) string { return "" }
	if err := loadConfig(ctx); err == nil {
		if err := validateReviewOutputPath(ctx, "../last_plan.json"); toExitCode(err) != exitUsage {
			t.Fatal("relative config and reserved review output disagree")
		}
	} else if !strings.Contains(err.Error(), "reconcile") {
		t.Fatal(err)
	}
	ctx.Global.ConfigPath = filepath.Join(filepath.Dir(real), "config.json")
	if err := loadConfig(ctx); err != nil {
		t.Fatal(err)
	}
	if err := validateReviewOutputPath(ctx, filepath.Join(filepath.Dir(real), "last_plan.json")); toExitCode(err) != exitUsage {
		t.Fatal("absolute config and reserved review output disagree")
	}
}
