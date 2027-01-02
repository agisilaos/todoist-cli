# Documentation

## Core

These are maintained contracts and reference documentation. Design documents may
also retain historical acceptance dates, base revisions, and delivery notes;
those record provenance, not a current review base or standing authorization.
Use the [contributor handoff gate](../CONTRIBUTING.md#ready-for-handoff) for current validation.

- [CLI cookbook](recipes.md) — tested searches and change previews with sample JSON
- [CLI specification](SPEC.md): supported behavior and machine output contracts
- [Architecture overview](ARCHITECTURE.md): package responsibilities and boundaries
- [Complete task editing](task-editing-design.md): presence, hierarchy, recurrence/time, collections, and recovery
- [Task data fidelity](task-data-fidelity.md): frozen task resource projections and returned evidence
- [Domain vocabulary](../CONTEXT.md): shared terminology
- [Architecture decisions](adr/): accepted tradeoffs
- [Product roadmap](ROADMAP.md): implemented capabilities and future-work tracker
- [CLI help snapshots](help/): generated from the current binary
- [Agent skill lifecycle](agent-skill.md): supported targets, ownership, updates, machine output, and recovery
- [Errors and recovery](error-recovery.md): failure classifications, safe next steps, and compatibility boundaries
- [Task-data fidelity](task-data-fidelity.md): versioned task-resource output, field presence, and compatibility
- [Authorization contract](authorization-design.md): scope evidence, credential lifecycle, and mutation enforcement
- [Authorization command inventory](authorization-command-inventory.md): remote, local, planning, and dry-run effects
- [Authorization verification](authorization-implementation.md): regression boundaries and verification limits
- [Credential storage](credential-store-design.md): backend selection, token/metadata pairing, migration, and recovery
- [Security policy](../SECURITY.md): vulnerability reporting, secret handling, and isolated native tests
- [Daily review](review-design.md): interaction, review-plan compatibility, and recovery
- [Credential profiles and OAuth onboarding](profile-oauth-design.md): selection, removal recovery, and external OAuth prerequisites
- [Contributor guidance](../CONTRIBUTING.md): development workflow, validation, and handoff requirements
- [Maintainer sessions](agents/sessions.md): chat kickoff, concurrent worktrees, and direct landing

## Historical review evidence

These records describe particular revisions and review environments. They are
supporting evidence, not maintained behavior contracts or validation of later changes.

- [Profile consumer review](profile-consumer-review.md): recorded public-path execution, repairs, and verification limits
- [Review evidence](evidence/): retained task, recovery, and agent-skill execution records

## Release

- [Release runbook](../RELEASING.md)
- [Release workflow commands](../README.md#release)
- [Release history](../CHANGELOG.md)

## Keeping docs in sync

Run `make docs-check` for focused documentation work on macOS or Linux with Go
and Python 3 installed. It is included in `make check`, the shared local and CI
[handoff gate](../CONTRIBUTING.md#ready-for-handoff), and in release validation.

When changing a command or flag:

1. Update the implementation and its help text together.
2. Update the affected examples and behavior descriptions in [README.md](../README.md)
   and [SPEC.md](SPEC.md). Update architecture/domain docs when responsibilities or
   terminology change.
3. Run `scripts/update-help.sh` and review the generated diff in `docs/help/`.
   Run `python3 scripts/agent-skill-reference.py --write` to update bundled command
   references from live help; review curated workflows separately when behavior changes.
4. Run `make docs-check` while iterating, then follow the
   [handoff workflow](../CONTRIBUTING.md#ready-for-handoff) for the finished revision.

The gate checks:

- Required README headings and release references, changelog presence, and the
  no-`Unreleased` policy across root Markdown files and `docs/`.
- Existing targets for inline relative Markdown links (external URLs and anchors
  are not validated).
- Exact help snapshots, including every dispatched top-level command and child leaf. Add a new
  command to `scripts/help-snapshots.txt`; snapshots are never refreshed by CI.
- Exact bundled agent command references generated from live help, plus strict
  command/long-flag checks for skill examples. Unknown commands fail this check;
  examples are inspected without executing their mutations. CI checks never rewrite the bundle.
- Confirmation in runnable agent application examples: `agent apply`, `agent run`
  and `agent schedule print` examples need a nonempty `--confirm` or `--force`,
  including previews. This checks shell-tagged README/spec examples, help
  `Examples` sections, bundled guidance and the output of `agent examples`.
  Formal usage declarations are excluded. The checker only invokes help and the
  local `agent examples` command; it never executes extracted shell text.
- Global flag inventory in README and root help against the global parser.
- Shell quoting in README command lines.
- Long flag names in command snippets in README, SPEC, and help snapshots against
  Go flag registrations and global parsing. The test reads Go syntax; it never
  executes examples, authenticates, or changes Todoist data.

Flag checking covers recognized command prefixes, including common aliases. Beyond
the explicit agent confirmation check, it does not validate positional arguments
or flag value semantics. It is not a shell interpreter: arbitrary shell syntax
and command groups without a flag parser remain outside its coverage.
Behavior descriptions and API compatibility still require review and behavioral
tests; a passing docs check does not prove every prose claim.

## Command discovery metadata

`internal/cli/command_metadata.go` owns command paths, parent/child relationships,
help aliases, and the short descriptions and sections used by root help. Catalog
order controls completion inventories; `rootHelpOrder` preserves the separate
editorial ordering of root help. Execution switches and their alias maps remain
authoritative in the existing command handlers.

When adding or changing a command:

1. Implement its execution and parsing in the existing handler. When adding or
   changing command groups, update `delimiterPrecedesSubcommand` in `dispatch.go`
   and cover delimiters before child commands and after leaf commands in
   `delimiter_regression_test.go`. This routing boundary is maintained separately
   from discovery metadata.
2. Add its canonical path and aliases to `commandCatalog`. A group has `group: true`;
   a root command also needs its summary, section, and help order. Root listings,
   help lookup, typo suggestions, and existing shell inventory slots derive
   from this entry. The lookup generator groups names and aliases by parent
   and indexes their lengths and first and last characters for suggestions.
3. Maintain detailed usage, flags, examples, and notes in `leaf_help_test.go` or the
   command's existing help function. Group usage prose remains hand-written.
   After editing detailed pages or aliases, run `go generate ./internal/cli`
   before refreshing snapshots. Include the updated `leaf_help_generated.go`
   with the source change.
   Add the focused page to `scripts/help-snapshots.txt`, update affected README/spec
   examples, and regenerate snapshots with `scripts/update-help.sh`.
4. Keep shell-specific flags, value/file completion, and traversal in
   `completion_scripts.go` and `completion_powershell.go`. A new group may need a
   shell context. Run `go generate ./internal/cli` after changing the command
   catalog, aliases, skill targets, or which command flags take a value.
   Commit changes to `command_lookup_generated.go`,
   `root_help_generated.go` and `completion_inventory_generated.go` with the
   corresponding source change. For a new group, generate its
   constant before referencing it in a shell template (for example,
   `completionWordsTask`). Go combines the generated listings with the root
   help and shell templates at compile time. Tests check freshness. The
   PowerShell tables include groups and aliases. Shells can still have
   different completion depths and flag support.
5. For a new routing function, extend the explicit router inventory in
   `dispatchedCommandInventory` in `command_metadata_test.go`. This independent
   source check compares executable canonical commands and aliases against discovery,
   in both directions. It checks known Go source shapes, not arbitrary control flow;
   adjust it deliberately if routing structure changes. Do not generate its expected
   commands from the discovery catalog. The shared-omission regression proves that
   dropping `review` from discovery still fails the execution contract.
6. Run targeted metadata/help/completion checks during development, then use the
   [ordinary handoff gate](../CONTRIBUTING.md#ready-for-handoff). Preserve the
   separate PowerShell smoke test in CI.

Flags are intentionally outside this catalog. Detailed help and shell completion
use them differently; the existing parser-registration checks still validate
leaf-help flag names. Help-only `examples`, shell normalization (`pwsh`, case,
whitespace), and completion-install shell arguments keep their existing owners.

Fish uses the generated command lists for both direct commands and help
topics. Keep `__todoist_needs_command` in sync with the global option parser.
It stops suggesting commands after `--`, a local flag or a complete command,
and while a global option needs a value.

Fish filters `--ids-only` and `--task-output-version` by command. The generated
exclusions use `idsOnlyEligible` and `taskResourceCommand`. Keep both options
available while a group is incomplete. The `view` command can take a task URL,
so Fish keeps the version option available there.

Fish hides repeated `--profile`, `--config`, `--base-url` and `--progress-jsonl`
options. It also hides conflicting verbosity and output modes. Keep
`__todoist_global_allowed` in sync with `parseGlobalFlags` and `DetectMode`.
A real `--version` skips output mode validation only. A flag used as another
option’s value must leave its own suggestions available.

For Fish, keep switches separate from options that take values. Use `-x`
for required non-file arguments and `-r` for required arguments that allow
filenames. Fish applies the mode to every option on the same line. Run
`go test ./internal/cli -run Fish` with Fish on `PATH` to exercise both
space-separated and equals forms in the shell. Use `__todoist_at` for local
flags so a command name inside an option value cannot activate another group.
List each applicable subcommand and alias for task, project, filter, section,
label, comment, reminder and notification flags. The Fish test compares their
suggestions with the Go parser registrations. Register each single-use local
value option separately with `__todoist_unused`, including file paths and
options with a fixed set of choices. Leave repeatable labels on task add,
task update, add and inbox add available, along with agent context labels
and projects.

For PowerShell command-flag completion, add a flag once: switches belong in
`$todoistSwitchFlags`, and flags that consume a value belong in
`$todoistValueFlags`. Suggestions combine both tables. Keep the lists disjoint;
value candidates still belong in `$todoistValues`. These are PowerShell completion
hints, not parser registrations or a shared cross-shell flag schema. Global flags
retain their existing separate inventory. Changes must preserve value skipping,
space-separated and `=` values, aliases, and the `--` boundary; exercise them with
the PowerShell smoke test. Public help and other shells retain their own flag
presentation and behavior.

PowerShell tracks completed options separately from pending values. Keep
repeatable labels and agent context selectors available. The generated
`$todoistUnsupported` table uses the CLI’s output eligibility checks after
alias resolution. Keep `view` open for a task URL and incomplete groups open
for subcommands. Test changes with `pwsh -NoProfile -File scripts/test-powershell-completion.ps1`.

## Schema JSON generation

After changing a schema definition or its registration in `internal/cli/schema.go`,
run `go generate ./internal/cli` and commit `schema_json_generated.go` with the
change. The compiler assembles the complete catalog and named responses from
the same entries. Tests check freshness and compare every response byte for
byte with the JSON encoder. Help lists names in registration order.
