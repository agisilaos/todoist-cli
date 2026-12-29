package credentials_test

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/agisilaos/todoist-cli/internal/config"
	"github.com/agisilaos/todoist-cli/internal/credentials"
)

func TestInterruptedLoginRequiresOriginalProfile(t *testing.T) {
	const original, other = "team west", "personal"
	for _, tc := range []struct {
		name, state string
		replacement bool
		wantToken   string
	}{
		{"first login", "rollback", false, ""},
		{"first login", "cleanup", false, "candidate"},
		{"replacement", "rollback", true, "previous"},
		{"replacement", "cleanup", true, "candidate"},
	} {
		t.Run(tc.name+"/"+tc.state, func(t *testing.T) {
			ctx := t.Context()
			path := filepath.Join(t.TempDir(), "credentials.json")
			disk := &failingDisk{path: path, after: tc.state == "cleanup"}
			store := credentials.New(path, nil, disk)
			save := func(profile, token string) error {
				return store.Save(ctx, profile, config.Credential{Token: token}, "file")
			}
			requireRecovery := func(err error) {
				t.Helper()
				var failure *credentials.Error
				if !errors.As(err, &failure) || failure.Kind != credentials.Recovery {
					t.Fatalf("want recovery required, got %v", err)
				}
			}
			if err := save(other, "healthy"); err != nil {
				t.Fatal(err)
			}
			if tc.replacement {
				if err := save(original, "previous"); err != nil {
					t.Fatal(err)
				}
			}

			// Simulate an error before or just after publishing credentials.json.
			disk.fail = true
			requireRecovery(save(original, "candidate"))
			store = credentials.New(path, nil, nil)
			requireRecovery(save(other, "blocked"))
			requireRecovery(store.Repair(ctx, other))
			healthy, err := store.Load(ctx, other)
			if err != nil || healthy.Token != "healthy" {
				t.Fatalf("unrelated credential changed or unavailable: %v", err)
			}
			before, err := store.Inspect(ctx, original)
			if err != nil || before.Recovery != tc.state || before.Configured != (tc.wantToken != "") {
				t.Fatalf("unexpected state before repair: %+v, %v", before, err)
			}
			if err := store.Repair(ctx, original); err != nil {
				t.Fatal(err)
			}
			after, err := store.Inspect(ctx, original)
			if err != nil || after.Recovery != "" {
				t.Fatalf("repair did not clear recovery: %+v, %v", after, err)
			}
			got, err := store.Load(ctx, original)
			if err != nil || got.Token != tc.wantToken {
				t.Fatalf("repair lost the login outcome: %v", err)
			}
			if err := save(other, "allowed"); err != nil {
				t.Fatalf("repair did not unblock other profiles: %v", err)
			}
		})
	}
}
