# Changelog

All notable changes to this project will be documented in this file.

The format is based on *Keep a Changelog*, and this project adheres to *Semantic Versioning*.

## [v0.11.0] - 2026-12-29

### Breaking changes

- `agent schedule print` now requires either `--confirm <token>` or `--force`. Supply exactly one instruction or plan file. Scheduled runs cannot read a plan from stdin (`--plan -`). [`0693364`](https://github.com/agisilaos/todoist-cli/commit/0693364ac569dd9b4cbdbacfefd330f7115eb430), [`d8b70a0`](https://github.com/agisilaos/todoist-cli/commit/d8b70a0297709bcf857998326f2f302f84244437), [`9ef256d`](https://github.com/agisilaos/todoist-cli/commit/9ef256d9e9be9fb5bc2af581a0d48d32786b92d4)
- Ambiguous targets, stray arguments and repeated single-value options now exit with code 2. Pass each profile and target once. For multiple tasks, use `task list --id a,b`. You can repeat `--label` with `task add`. With `task list`, supply it only once. [`18177dd`](https://github.com/agisilaos/todoist-cli/commit/18177dd27f2ac3cbf3b0dc051872ddb45372ecaa), [`b0551c8`](https://github.com/agisilaos/todoist-cli/commit/b0551c851b27f23a3a9385cb413ad970fdc2376d), [`553d099`](https://github.com/agisilaos/todoist-cli/commit/553d0996791e9af9f39ca78c2ad07793db80f655)
- `inbox add` rejects blank content or labels, conflicting due fields and invalid priorities. Supply duration and unit together. Completion installation and removal reject `--dry-run` before changing files. [`eca5bcc`](https://github.com/agisilaos/todoist-cli/commit/eca5bcc8a93139f6e9429429ec69c1aa3b3de485)
- If an otherwise successful command cannot write its output, it now exits with code 1. A change may already have reached Todoist. Check the result before retrying. [`bc590f7`](https://github.com/agisilaos/todoist-cli/commit/bc590f73e3c12375197d6a2574645c7d0fb74942), [`b19ba65`](https://github.com/agisilaos/todoist-cli/commit/b19ba655c838c70470d9835e592cf60ee7457399)

### Added

- Follow the new sign-in walkthrough to verify your profile and read your Inbox. The cookbook includes 100 tested examples for finding tasks, checking history and previewing changes. [`7e2d2c5`](https://github.com/agisilaos/todoist-cli/commit/7e2d2c566021a02cf66c864918b7ef9b4e2a3b26), [`89f6ade`](https://github.com/agisilaos/todoist-cli/commit/89f6ade8c1689d8b8d5728231d915f8441a92fcf), [`bac460e`](https://github.com/agisilaos/todoist-cli/commit/bac460e839faadd795013233d922958793a26b1b)

### Changed

- Bash completion suggests options and values for the current command, filters conflicting choices and handles quoted paths and pasted Todoist links. [`738c4f4`](https://github.com/agisilaos/todoist-cli/commit/738c4f4775e15cc1178c2bbdd5148750e6acdddc), [`c0cf4e4`](https://github.com/agisilaos/todoist-cli/commit/c0cf4e4328ff9fa5d8f0e787ede7542ca672174a), [`3d9971b`](https://github.com/agisilaos/todoist-cli/commit/3d9971bc591442df2af3983d038e29c548b6ff07), [`da0d000`](https://github.com/agisilaos/todoist-cli/commit/da0d00006fdc55fa9f6febae071ab96a0a8e408a)
- Task lists, tables, agent plans and reviews use less memory. List commands skip lookups they do not need. [`059aac6`](https://github.com/agisilaos/todoist-cli/commit/059aac632c79e2720c196174e474f169e9b0299d), [`a21c07f`](https://github.com/agisilaos/todoist-cli/commit/a21c07fea44eac811ee98f7b0eed2e64ecbaff3a), [`8b06f41`](https://github.com/agisilaos/todoist-cli/commit/8b06f4173d7d2c27881c39d67219c9e28ff130c5), [`011db32`](https://github.com/agisilaos/todoist-cli/commit/011db3236d2d0b326d6fa87e736c26456ac5e392)

### Fixed

- Commands stop if they cannot display a confirmation prompt. Cancelling a review now shows where to find the saved plan. [`5fca632`](https://github.com/agisilaos/todoist-cli/commit/5fca632d1c744651ef1c534565acf7f092adf93b), [`2f4985b`](https://github.com/agisilaos/todoist-cli/commit/2f4985bfb3a071f78c14a970cb7438307493aa76)
- `stats` returns empty strings for missing text fields such as `karma_trend` instead of the literal text `<nil>`. [`b19ba65`](https://github.com/agisilaos/todoist-cli/commit/b19ba655c838c70470d9835e592cf60ee7457399), [`accfe94`](https://github.com/agisilaos/todoist-cli/commit/accfe944c23441a18d73cc9ffcc7577735dbd20a)

## [v0.10.2] - 2026-12-26

### Changed

- The CLI finds tasks faster when you include a due hint such as `"call mom today"`. When many tasks match, it uses less memory to prepare the same eight choices. [`af565e6`](https://github.com/agisilaos/todoist-cli/commit/af565e6f2eb9befd2c8ef67363e985a3a5e30561), [`030b4e9`](https://github.com/agisilaos/todoist-cli/commit/030b4e94d20b7324dae0f9f2047426bc4e2786e8)
- Task tables use less memory when shortening long titles, project names, section names, and labels. The CLI also reuses decoded text from task titles and descriptions. [`013bede`](https://github.com/agisilaos/todoist-cli/commit/013beded8d3dadc735493945796b3d411a8aea46), [`e07bdb1`](https://github.com/agisilaos/todoist-cli/commit/e07bdb1cdd5b073ce4c6af97c2fa00479399226c)
- Commands that refer to the same project, section, assignee, or filter more than once can reuse earlier matches within a single run. [`4d14aed`](https://github.com/agisilaos/todoist-cli/commit/4d14aed1a24c9a2bb1e70bde2e522cc5e3c28d71), [`7910383`](https://github.com/agisilaos/todoist-cli/commit/7910383fb3f8e48ee9e632836793fb43bdd9979a), [`2e5b3ff`](https://github.com/agisilaos/todoist-cli/commit/2e5b3ff7f73f22fd269a9e3db1cc1fa4c42249a5), [`3d63d21`](https://github.com/agisilaos/todoist-cli/commit/3d63d21ccb7e52dd304ab8799a12980907319380)
- Task creation receipts look up project and section names with less memory. `view` also resolves older project URLs more efficiently. [`8cd8910`](https://github.com/agisilaos/todoist-cli/commit/8cd8910776109f13677ea09648b8e492cc206bad), [`f070dda`](https://github.com/agisilaos/todoist-cli/commit/f070ddaa0ee7ec8aaee13ea5c0a143a97f85f090)
- `activity` uses less memory when reading text from activity logs. [`eea1eb1`](https://github.com/agisilaos/todoist-cli/commit/eea1eb1777c4fe1dd1555cd2d9b6f8ad0a4b5115)
- `agent plan` prepares large task lists faster by stopping after the first 50 active tasks that match your filters. Completed tasks remain uncapped. [`95eb121`](https://github.com/agisilaos/todoist-cli/commit/95eb1218141f5bffc2d9cea20fc0cd9dd8675e40)

## [v0.10.1] - 2026-12-25

### Changed

- `upcoming` sorts tasks with due times faster and keeps tasks due at the same instant in their original order. [`2e7eed3`](https://github.com/agisilaos/todoist-cli/commit/2e7eed3eabc6f5e7dea027e8ff6dd729780ff355)
- `--sort due` reuses time zone rules across tasks. Rescheduling also checks daylight saving transitions more efficiently. [`49bc08d`](https://github.com/agisilaos/todoist-cli/commit/49bc08daa32627287cd24cbb312c0539edd0a4cd), [`69dd9ac`](https://github.com/agisilaos/todoist-cli/commit/69dd9ac23e5ff11e4dfaa9115105f3313615073c)
- `review` sorts large task lists faster and spends less time checking unchanged tasks for conflicts before applying a saved plan. [`2e8ad94`](https://github.com/agisilaos/todoist-cli/commit/2e8ad9485c71560d155a3d31225308ea9c5ec694), [`7a79bbd`](https://github.com/agisilaos/todoist-cli/commit/7a79bbd0d6abd10672087a0517fca6099766d547)
- Task lists and `task view` use less memory when wrapping long titles and descriptions. [`a048561`](https://github.com/agisilaos/todoist-cli/commit/a048561663e22aaa655bffc2d89b2d9813444336), [`bd95e2d`](https://github.com/agisilaos/todoist-cli/commit/bd95e2df0b87b4bd7b1c6b98059be36107ccdd8e)
- Fuzzy name matching and suggestions for mistyped commands return faster. [`14d2cfe`](https://github.com/agisilaos/todoist-cli/commit/14d2cfe91199ed0d2127c90f685cf4dec44b083a), [`30af222`](https://github.com/agisilaos/todoist-cli/commit/30af22205034bd284d75663b6f2cd491265e20b2)
- The CLI does less work at startup and when printing help or `schema` JSON. Shell completions now come prebuilt. [`c069387`](https://github.com/agisilaos/todoist-cli/commit/c069387efbf24e44fa8586d18c780ef7be44eab0), [`b187b83`](https://github.com/agisilaos/todoist-cli/commit/b187b837aeaf64d58684f19622cd08078fd330f4), [`d5135e4`](https://github.com/agisilaos/todoist-cli/commit/d5135e473bf491cd00f78b951e87b9fac0b23f02), [`12ac23b`](https://github.com/agisilaos/todoist-cli/commit/12ac23be7a83e66b4d5ec7bb54d3a1301de86b6c)

## [v0.10.0] - 2026-10-11

### Upgrade notes

- **Breaking configuration change:** automatically discovered `.todoist.json` files no longer select `base_url` or `planner_cmd`. Move these settings to user configuration, explicitly select the configuration with `--config`, or use explicit command/environment overrides. Ordinary project defaults remain supported. [#35](https://github.com/agisilaos/todoist-cli/pull/35)
- **Script compatibility:** filter lists under `--plain` now emit headerless TSV. Conflicting task selectors, ambiguous references, malformed reminder durations, and unacknowledged Sync mutations now fail instead of silently selecting a target or reporting success. [#39](https://github.com/agisilaos/todoist-cli/pull/39)
- Regenerate existing cron and launchd schedules to receive corrected weekdays, absolute saved-plan paths, and explicit planner preview examples. Refresh installed shell completions and use `todoist skill update` explicitly for installed agent guidance; upgrading the binary does not update those files. [#39](https://github.com/agisilaos/todoist-cli/pull/39), [#23](https://github.com/agisilaos/todoist-cli/pull/23)
- Task writes are dispatched once; uncertain outcomes stop application and require read-only inspection before further action. Keep saved recovery plans and replay journals intact, and run only one applying process at a time. Task editing and agent application now retain pending evidence to block blind replay of uncertain writes. [#27](https://github.com/agisilaos/todoist-cli/pull/27), [#28](https://github.com/agisilaos/todoist-cli/pull/28)

### Added

- Added offline credential-profile inspection, selection, and removal through `profile list`, `current`, `use`, and `remove`. Removing a selected profile leaves its selection visible for explicit recovery rather than activating another credential. OAuth onboarding validates explicit public-client configuration and rejects unsupported refresh or finite-lifetime grants; live provider setup remains unverified. [#22](https://github.com/agisilaos/todoist-cli/pull/22)
- Added bundled Todoist guidance for Codex and Claude Code with `skill list`, `install`, `update`, and `uninstall`, explicit local/global placement, protection for edited files, and optional backups. Skill maintenance works without Todoist credentials. [#23](https://github.com/agisilaos/todoist-cli/pull/23)
- Added opt-in `--task-output-version 2` JSON/NDJSON with matching schemas, preserving returned task facts and the difference between absent, null, false, zero, and empty values. Human task detail now includes deadline, duration, assignment, recurrence, and distinct due timestamps; legacy v1 remains the default. [#24](https://github.com/agisilaos/todoist-cli/pull/24)
- Expanded task editing with field clearing, description input from stdin, reference-item controls, hierarchy detachment, recurring rescheduling, permanent completion, child expansion, and explicit collection sorting. Combined and filtered edits preflight their targets and report partial or uncertain outcomes with recovery guidance. [#27](https://github.com/agisilaos/todoist-cli/pull/27)

### Changed

- Active task lists now use a readable overview with fuller titles, IDs, project context, priorities, due labels, and visible selection/page coverage. Ambiguous choices and single-task detail show more context, and completion/move feedback identifies the affected task. [#16](https://github.com/agisilaos/todoist-cli/pull/16), [#17](https://github.com/agisilaos/todoist-cli/pull/17), [#18](https://github.com/agisilaos/todoist-cli/pull/18), [#19](https://github.com/agisilaos/todoist-cli/pull/19)
- Today fetches matching tasks with larger pages, and task detail reuses already-fetched section metadata to avoid redundant reads. [#21](https://github.com/agisilaos/todoist-cli/pull/21)

### Fixed

- Single-task `--ndjson` views now emit a JSON record, and completed-task collections decode the returned `items` records, including planner context. [#20](https://github.com/agisilaos/todoist-cli/pull/20), [#24](https://github.com/agisilaos/todoist-cli/pull/24)
- Caller cancellation now reaches command operations and planners; Unix planner cancellation stops its owned process group and bounds waits for inherited pipes. Agent continue mode reports preparation failures and continues eligible work while still stopping on uncertain task writes. [#28](https://github.com/agisilaos/todoist-cli/pull/28), [#39](https://github.com/agisilaos/todoist-cli/pull/39)
- Sync mutations require confirmed command outcomes, including reminder server-ID mapping and settings, notifications, and productivity updates. Eligible non-task retries preserve request identities; missing acknowledgements produce inspection guidance. [#28](https://github.com/agisilaos/todoist-cli/pull/28), [#39](https://github.com/agisilaos/todoist-cli/pull/39)
- Pagination cursor cycles now fail for every resource, task deletion validates targets before credential loading, and failed configuration staging preserves existing user settings. [#36](https://github.com/agisilaos/todoist-cli/pull/36), [#37](https://github.com/agisilaos/todoist-cli/pull/37), [#38](https://github.com/agisilaos/todoist-cli/pull/38)
- Corrected literal operands after `--`, exact filter/assignee resolution and fuzzy controls, Upcoming timestamp ordering, reminder-duration parsing, planner configuration persistence and effective-command display, scoped planner context, and Bash/fish completion activation paths. [#39](https://github.com/agisilaos/todoist-cli/pull/39)

## [v0.9.1] - 2026-09-29

### Fixed

- Credential and usage errors now give actionable human guidance, including noninteractive token entry and environment-token overrides. Interrupted reviews explain how to inspect the affected task before deciding what to do next; uncertain writes still block blind retry, and machine output contracts remain unchanged. [#15](https://github.com/agisilaos/todoist-cli/pull/15)
- Shell completion now includes command names and aliases previously missing from its separate inventories, with command discovery shared across help and completions. Refresh installed completion scripts to pick up the updated suggestions. [#13](https://github.com/agisilaos/todoist-cli/pull/13)

### Changed

- Review and agent-plan application share simpler replay persistence, preserving existing recovery guarantees and valid journal formats without a migration. [#14](https://github.com/agisilaos/todoist-cli/pull/14)
- Contributors can use `make check` for ordinary validation locally or in CI; release-specific checks remain in the release process. [#12](https://github.com/agisilaos/todoist-cli/pull/12)

## [v0.9.0] - 2026-09-28

### Upgrade notes

- **Manual login now requires connectivity:** `auth login`, including `--print-env`, verifies the supplied token with Todoist before saving or exporting it. Rejected tokens and connection failures leave existing credentials unchanged. [#6](https://github.com/agisilaos/todoist-cli/pull/6)
- Apply saved review plans only with this version or newer, using the same configuration, account, and API endpoint. Do not edit recovery plans or apply them with older binaries; uncertain writes require inspection and a fresh review. Run only one applying process at a time. [#11](https://github.com/agisilaos/todoist-cli/pull/11)
- Unknown help targets now return usage exit 2 instead of successfully falling back to broader help. Valid help remains available without credentials and with broken configuration. [#8](https://github.com/agisilaos/todoist-cli/pull/8)

### Added

- Added `todoist review` to work through overdue and today's tasks, choose what to keep, change, complete, or skip, and inspect a plan before confirming changes. Read-only credentials and dry runs stop at preview; interactive review requires terminal input. [#11](https://github.com/agisilaos/todoist-cli/pull/11)
- Daily review saves recovery plans before applying changes, checks for stale tasks, and reports applied, failed, partial, and unattempted work. Retrying a definite failure skips recorded successes; application is not transactional and does not guarantee exactly-once writes. [#11](https://github.com/agisilaos/todoist-cli/pull/11)

### Changed

- Task capture now prints a human-readable receipt with returned content, destination, due date, recurrence, priority, labels, and correction guidance. Dry-run feedback distinguishes submitted values from Todoist's interpretation; JSON, NDJSON, plain, and quiet capture output retain their existing contracts. [#9](https://github.com/agisilaos/todoist-cli/pull/9)
- Subcommand help now focuses on the selected operation, and human command errors suggest nearby names without executing them. Root help and the quickstart lead with everyday workflows and explain Inbox scope versus pagination. [#8](https://github.com/agisilaos/todoist-cli/pull/8), [#10](https://github.com/agisilaos/todoist-cli/pull/10)
- Implicit Inbox lists now show an `Inbox` label in human output, including empty results; quiet and machine output remain unchanged. [#10](https://github.com/agisilaos/todoist-cli/pull/10)

### Fixed

- Bare `inbox` now reports an authentication error instead of panicking when credentials are missing. Inbox lookup failures stop before fetching tasks rather than silently returning tasks from other projects. [#10](https://github.com/agisilaos/todoist-cli/pull/10)

## [v0.8.0] - 2026-09-26

### Upgrade notes

- **Breaking for new saved logins:** macOS builds now use Keychain by default. On Linux, Windows, or macOS builds without native storage, use `auth login --credential-store=file`. Existing profiles keep their current storage; native failures never silently fall back to plaintext. [#5](https://github.com/agisilaos/todoist-cli/pull/5)
- Move an existing profile to Keychain with `auth migrate --credential-store=native`; use `auth repair` after an interrupted migration. Before downgrading, migrate back with `auth migrate --credential-store=file` because older binaries cannot read native profiles. Migration cannot erase backups or snapshots. [#5](https://github.com/agisilaos/todoist-cli/pull/5)

### Added

- Added `auth login --oauth --read-only` for read-only profiles whose mutations the CLI blocks, including agent actions. Manual and environment tokens retain their existing permission to attempt writes. Token refresh remains unsupported; live device authorization support is unverified. [#4](https://github.com/agisilaos/todoist-cli/pull/4)
- Added `--ids-only` to supported lists and shortcuts, emitting one ID per line for scripts. Empty results produce no stdout, and pagination hints go to stderr. [#2](https://github.com/agisilaos/todoist-cli/pull/2)
- Added PowerShell 7 completion on macOS and Linux, including installation and removal through `completion powershell` and its `pwsh` alias. [#3](https://github.com/agisilaos/todoist-cli/pull/3)
- Added agent progress events and apply summaries showing successful, failed, replay-skipped, and destructive actions. [593d415](https://github.com/agisilaos/todoist-cli/commit/593d415d03ec44279d9b7de9eb113cb77df9760a), [56e97e7](https://github.com/agisilaos/todoist-cli/commit/56e97e7730a8c67c780e73783fbf84b280b271d6)

### Changed

- JSON/NDJSON lists now report remaining pages on stderr, and empty JSON resource lists return `[]`. Commands that previously emitted prose under `--ndjson` now return structured records. [#5](https://github.com/agisilaos/todoist-cli/pull/5)

### Security

- Token entry no longer echoes secrets in the terminal, and cancellation restores terminal settings. [#5](https://github.com/agisilaos/todoist-cli/pull/5)
- Fixed migration and logout leaving stale credential copies in files containing alternate spellings of credential fields. [#5](https://github.com/agisilaos/todoist-cli/pull/5)

### Fixed

- Agent actions now record replay protection before reporting success and stop if recording fails. Interrupted remote writes can still be repeated on retry; use one applying process at a time. [#1](https://github.com/agisilaos/todoist-cli/pull/1)
- Generated schedules now preserve literal arguments, selected profiles, configuration, and dry-run settings. [#4](https://github.com/agisilaos/todoist-cli/pull/4)
- Agent commands now stop before dispatching actions if the requested progress log cannot be opened. [#5](https://github.com/agisilaos/todoist-cli/pull/5)
- OAuth approval no longer expires at the individual HTTP request timeout. [#5](https://github.com/agisilaos/todoist-cli/pull/5)
- Fixed `today` with stored credentials; unsupported options and positional arguments now return usage exit 2. [#5](https://github.com/agisilaos/todoist-cli/pull/5)
- Restored filter operations through Todoist's supported Sync API. [#5](https://github.com/agisilaos/todoist-cli/pull/5)
- Help remains available with broken configuration or missing mutation arguments, and diagnostics report configuration failures. [#5](https://github.com/agisilaos/todoist-cli/pull/5)
- Preserved option values such as `--content '--json'` literally instead of interpreting them as global flags. [#5](https://github.com/agisilaos/todoist-cli/pull/5)
- Fixed zsh activation instructions, including installations with custom filenames, spaces, or quotes. [e981b30](https://github.com/agisilaos/todoist-cli/commit/e981b300bd98c2fc2893dfedde4020099dbc1b92)
- Fixed invalid Homebrew formula generation and added the MIT license to both macOS archives. [4f45a2a](https://github.com/agisilaos/todoist-cli/commit/4f45a2aecdc54731f8699a97c14941265113ffd7)

## [v0.7.0] - 2026-02-23

### Added

- Added project command expansion with `project create`, `project move`, and `project browse`.
- Added settings command family for viewing/updating settings and managing themes.
- Added stats command expansion, including productivity summary, goals, and vacation subcommands.
- Added activity, reminders, and notifications command families with list/action coverage.
- Added `upcoming` and top-level `completed` shortcuts for planning/review workflows.
- Added Todoist URL-to-command routing and URL reference support for task/project/label/filter references.
- Added natural task-reference improvements, including due-aware lookup and shorthand add/update input mode.
- Added accessible output mode for human task views.

### Changed

- Improved project URL handling and invitation/notification UX parity.
- Improved top-level help guidance for AI/LLM-agent usage and completion install/uninstall ergonomics.
- Continued CLI/app-layer refactor to centralize validation, resolution, planning, and command wiring.
- Expanded test/CI coverage for retry policies, resolver edge cases, formatter output, and release checks.
- Standardized release-check/help-snapshot/docs workflow contracts and repository docs structure.

### Fixed

- Hardened settings/activity decoding against live API payload variations.
- Improved dry-run inbox behavior to work without requiring inbox lookup.
- Smoothed human task filtering, completed-date UX, and task text/ID completion resolution.
- Removed non-portable `rg` dependency from release checks.

## [v0.6.0] - 2026-02-14

- feat(cli): add doctor command and cached, ranked reference resolution (da4663c)
- refactor(cli): unify paginated fetch loops with shared helper (d5d5f51)
- test(cli): harden filter help and assignee/filter contract coverage (5a77f33)

## [v0.5.0] - 2026-02-13

- feat(cli): add filter commands and assignee reference resolution (b773e9a)
- feat(cli): add device auth, workspace/collab, agent policy+replay, progress, and bulk task ops (0da2b9f)
- feat(auth): add detailed auth login help and nested help routing (1fc4f2f)
- feat(auth): make --print-env honor json and ndjson modes (9ab4e67)
- fix(cli): harden oauth UX and align completion/help docs (6175ebd)
- fix(cli): route global --help to subcommand context (6dfc95f)
- feat(auth): add OAuth PKCE login flow with unit tests (71d13fd)
- feat: add json-first errors and resilient api retries (d972435)
- feat: add quiet-json mode and command aliases with contracts (508bdce)
- docs: refresh roadmap/spec and add cli behavior contracts (bf57574)
- refactor: unify subcommand flag parsing and ndjson writers (8f81765)

## [v0.4.0] - 2026-02-12

- fix: improve legacy task id errors and schema output noise (1e4ebfa)
- feat: harden cli parsing and expand ndjson support (0c5f2a9)

## [v0.3.0] - 2026-02-12

- feat: tighten quick-add validation and formalize output schemas (f88009a)

## [v0.2.0] - 2026-02-12

- feat: switch add to sync quick add and simplify json output (436389b)
- feat: allow task refs and update docs (5da29aa)
- docs: add spec and roadmap (17d7328)
- feat: add task view and ndjson output (bd3390d)
- feat: add quick-add parsing (863dccb)
- feat: add today/inbox shortcuts and id refs (80d8af0)
- docs: expand agent workflows (ccf8667)
- feat: scoped planner context and schema updates (28f59b9)
- feat: add agent run, schedule, examples (2bc19b0)
- chore: gofmt schema (40d5789)
- feat: quick add alias and docs (8e3cd93)
- docs: expand schema definitions (292792f)
- feat: harden agent workflows (f6808e6)
- feat: add schemas, agent dry-run, output snapshots (e5aa6fa)
- feat: inbox add, presets, fuzzy resolution (b6d1927)
- feat: improve completions and error output (9e426f1)
- chore(release): v0.1.1 (2344ff0)
- feat: add shell completions (31bc73c)

## [v0.1.1] - 2026-01-11

- feat: add shell completions (31bc73c)

## [v0.1.0] - 2026-01-11

### Added

- Initial public release of todoist-cli with task/project/section/label/comment management, auth, agent plan/apply workflow, JSON/plain output modes, and Homebrew tap support.
