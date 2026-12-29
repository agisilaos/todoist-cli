package cli

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/agisilaos/todoist-cli/internal/config"
	"github.com/agisilaos/todoist-cli/internal/credentials"
)

func TestAuthSetupHelp(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	for _, page := range []struct {
		args []string
		want []string
	}{
		{[]string{"auth", "--help"}, []string{"Keychain", "plaintext", "--credential-store=file", "todoist today"}},
		{[]string{"auth", "login", "--help"}, []string{"Integrations", "Developer", "plaintext", "--credential-store=native", "--no-input --token-stdin --credential-store=file", "on stdin", "AUTH_TOKEN_REJECTED", "replaced", "write_capable", "attempt", "Todoist still decides"}},
		{[]string{"auth", "status", "--help"}, []string{"backend", "none", "offline", "login_storage appears only when configured is false and no recovery is pending", "native_supported", "write_capable", "attempt", "Todoist still decides"}},
	} {
		code, out, stderr := executeAuthorization(t, path, page.args...)
		if code != 0 || stderr != "" {
			t.Fatalf("%v: exit %d, %s", page.args, code, stderr)
		}
		for _, want := range page.want {
			if !strings.Contains(out, want) {
				t.Errorf("%v missing %q", page.args, want)
			}
		}
	}
}

func TestLoginHelpKeepsNamedProfileThroughVerification(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	const example = `todoist --profile work auth status --no-input --json
  todoist --profile work auth login --no-input --token-stdin --credential-store=file --json < "$TOKEN_FILE"
  todoist --profile work today --no-input --json`
	for _, args := range [][]string{{"auth", "login", "--help"}, {"auth", "help", "login"}} {
		code, out, stderr := executeAuthorization(t, path, args...)
		if code != 0 || stderr != "" || !strings.Contains(out, example) {
			t.Errorf("%v: expected a named-profile login and matching Today example", args)
		}
	}
}

func TestAuthInspectionAndInvalidArgumentsPreserveCredentials(t *testing.T) {
	for _, command := range []string{"logout", "status"} {
		for _, suffix := range [][]string{{"--help"}, {"-h"}, {"--unknown-option"}, {"unexpected-profile"}} {
			t.Run(command+"/"+strings.Join(suffix, "_"), func(t *testing.T) {
				dir := t.TempDir()
				path := filepath.Join(dir, "config.json")
				credentialPath := config.CredentialsPathFromConfig(path)
				store := credentials.New(credentialPath, nil, nil)
				if err := store.Save(context.Background(), "default", config.Credential{Token: "synthetic-help-token"}, "file"); err != nil {
					t.Fatal(err)
				}
				before, err := os.ReadFile(credentialPath)
				if err != nil {
					t.Fatal(err)
				}
				args := append([]string{"auth", command}, suffix...)
				code, out, errOut := executeAuthorization(t, path, args...)
				want := 2
				if suffix[0] == "--help" || suffix[0] == "-h" {
					want = 0
					if !strings.Contains(out, "Usage:") {
						t.Fatal("help did not show usage")
					}
				}
				if code != want {
					t.Fatalf("exit %d, want %d: %s", code, want, errOut)
				}
				after, err := os.ReadFile(credentialPath)
				if err != nil {
					t.Fatal(err)
				}
				if string(before) != string(after) {
					t.Fatal("informational or invalid invocation changed credentials")
				}
			})
		}
	}
}
