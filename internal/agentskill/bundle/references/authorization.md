# Credentials and authorization

## Select and inspect the credential

Use `--profile` or `TODOIST_PROFILE` to select a stored credential profile.
Selection precedence is flag, environment, project default, user default, then
literal `default`. Profiles identify credentials/grants, not verified Todoist
accounts; multiple profiles can belong to the same account.
`TODOIST_TOKEN` overrides stored credentials, including the selected profile's
authorization metadata. Check the active source and authorization on the actual
invocation before relying on a stored read-only profile.

```sh
todoist profile list --no-input --json
todoist profile current --no-input --json
todoist --profile reader auth status --no-input --json
todoist --profile reader doctor --no-input --json
todoist schema --name authorization --json
todoist schema --name auth_status --json
```

Profile list/current inspect local metadata without retrieving native secrets;
account identity and native accessibility remain unchecked. `profile current`
separates selected profile from effective credential source. Deliberate
`profile use NAME` saves only the user default; inspect its acknowledgement for
flag, environment, or project overrides instead of assuming the saved default
became effective.

Status reads local metadata without retrieving native secrets or testing remote
acceptance. `configured` means a credential is recorded, not that it is accessible
or authenticated. Doctor checks backend health and performs an API probe; a
successful probe establishes acceptance at that time, not scopes or future access.

Authentication, effective scopes, scope evidence, and write capability differ:

- OAuth records scopes from an explicit successful token response or, when
  omitted, the successful exchange's requested scopes. Requested scopes alone
  before an exchange do not establish a grant.
- Manual, environment and legacy tokens have unknown scopes. In this mode,
  `write_capable: true` means the CLI permits write attempts for compatibility.
  Todoist decides whether those requests succeed.
- A read-only credential blocks every Todoist mutation, including notification
  read state, settings, goals, and invitation responses. Reads, local operations,
  planning, and previews remain available. `--force` cannot bypass authorization.
- Present invalid or unsupported authorization metadata blocks authenticated
  operations. Inspect status and use documented login/logout repair paths rather
  than deleting evidence or treating corruption as unknown authorization.

Plans do not confer write permission. Application resolves the current credential
and authorization again; a read-only preview can succeed while application fails.

## Acquire and protect credentials

For an authorized manual login, the user can copy an API token in Todoist on
the web under Settings → Integrations → Developer. Never ask for it in chat.
Use a private stdin channel. For every login, including OAuth, first inspect
the exact profile you intend to save. Keep the same trusted configuration,
working directory and verified API endpoint throughout. Use a dedicated shell
with `TODOIST_TOKEN` unset. Substitute the intended name for `work` everywhere
(or `reader` in the OAuth example). For a source build use `./todoist`.

```sh
unset TODOIST_TOKEN
todoist profile list --no-input --json
todoist --profile work profile current --no-input --json
todoist --profile work auth status --no-input --json
```

Check each result before proceeding. Stop on any unexpected selection, error
or pending recovery anywhere in this configuration directory. Stop if
`other_profile_pending` is true or `recovery` is nonempty, even for replacement. Coordinate
changes through save. Inspection does not reserve a profile name.

- **New profile** requires absence from the complete list, `PROFILE_NOT_FOUND`
  (exit 4) from profile current, and status with `configured: false`, backend
  `none` and `login_storage` present. Check its `default`, `native_supported`
  and `hint`. A native default requires a supported build.
- **Existing profile** requires explicit user authorization to replace that
  specific credential. Otherwise stop. Keep the existing backend.

To require Keychain on a supported Mac, pass `--credential-store=native`
even if user configuration selects file storage. The following example assumes
a new portable profile, explicit permission to save plaintext, and a protected
token file outside the project. `TOKEN_FILE` holds the file path.

```sh
todoist --profile work auth login --no-input --token-stdin --credential-store=file --json < "$TOKEN_FILE"
```

**Stop unless login exited 0 and the receipt shows the intended `profile`,
`stored: true` and `environment_token_active: false`.** A failed login can
leave an earlier credential active. A first save returns `replaced: false`.
An overwrite returns `replaced: true` even for the same token. Stop if the
replacement was unexpected. Never infer login success from a later read.

Only after checking that receipt, read Today with the same profile, configuration
and API endpoint.

```sh
todoist --profile work today --no-input --json
```

JSON token errors include `code`. On `AUTH_TOKEN_MISSING`, check `details.profile`
and inspect `details.status_command` for the offline `auth status --json` command.
Verify the executable, profile and config before running it. Avoid `eval`.
On `AUTH_TOKEN_REJECTED`, the saved login is unchanged. Repeat
the same command with a fresh token on stdin, keeping the executable and flags.
For `AUTH_TOKEN_INVALID`, correct the token format. For `AUTH_TOKEN_UNVERIFIED`,
check the connection and endpoint. Never switch to file storage automatically.

Credential acquisition changes local credential state and may involve browser or
human authorization. Choose the flow and profile deliberately. No public-client
configuration or accepted live redirect is bundled. OAuth requires a verified
public PKCE client and accepted redirect; consult `auth login --help` for callback
configuration. First repeat the inspection above with `--profile reader` and check replacement
permission. A read-only example is:

```sh
todoist --profile reader auth login --oauth --read-only --client-id "$TODOIST_OAUTH_CLIENT_ID" --json
```

Require exit 0 and verify `profile: "reader"`, `stored: true`,
`environment_token_active: false` and the expected `replaced` value before
continuing. Confirm read-only authorization with
`todoist --profile reader auth status --no-input --json` before using this profile.

Existing profiles retain their backend; migration and interrupted storage
transactions use documented `auth migrate` and `auth repair` commands. Refresh
support is not implemented: refresh-bearing grants and finite expiry other than
legacy `315360000` are rejected before save/export with
`OAUTH_LIFECYCLE_UNSUPPORTED`, exit 3, preserving the previous credential. Omitted
expiry remains legacy-compatible. A live OAuth exchange for this project's
public-client setup is unverified. Device flow requires an explicit provider
endpoint; Todoist discovery does not advertise one.

For an already provided manual token, use the documented stdin route in a private
environment. Manual verification proves authentication only and leaves scopes
unknown. Keep tokens out of command arguments, transcripts, planner commands,
public artifacts, and diagnostics. `auth login --print-env` is an explicitly
secret-bearing export; capture it privately only when that export is requested.
Reusing an exported token as `TODOIST_TOKEN` loses the CLI's local scope evidence.

Logout affects the stored profile. It neither revokes Todoist's token nor removes
an overriding environment token. `profile remove NAME` requires an explicit name
and is idempotent when absent; it retains defaults/selections and never activates
a fallback credential. Native cleanup failure leaves the profile disabled and
returns `CREDENTIAL_CLEANUP_PENDING` with `committed=true`. Repeat
`profile remove NAME` or run `todoist --profile NAME auth repair`, preserving the
same `--config` when supplied; the error's `repair_command` names that profile
and configuration. Removal can target a profile different from the current
selection, so plain `auth repair` may repair the wrong profile.
Removal does not revoke the remote grant.

Keep credential files, plan files, progress logs,
replay records, and external backups private; they can contain sensitive account
data even when they contain no token.
