# Todoist CLI cookbook

Start with a read or a preview. Replace the sample IDs with your own.
Use `todoist project list --all` and `todoist task list --all-projects --all --ids-only`
to find IDs. Each example stands alone.
Keep the `id:` prefix wherever shown so a matching name cannot redirect
a lookup. Replace only the value after the prefix. For example, use `project update --id id:p200`
but pass the raw value to `section update --id s300`.

Keep `--dry-run` while checking a change. It can read account data.
Each preview shows the expected CLI `payload` for the sample data.
The API can use different field names.
Check the target as well, since some previews omit its ID. Removing
`--dry-run` applies the change. Todoist still validates permissions,
dates, filters and account-specific values when you submit them.

- [Find active work](#find-active-work)
- [History and activity](#history-and-activity)
- [Capture](#capture)
- [Edit and move tasks](#edit-and-move-tasks)
- [Projects and sections](#projects-and-sections)
- [Labels and saved filters](#labels-and-saved-filters)
- [Comments and reminders](#comments-and-reminders)
- [Preferences and goals](#preferences-and-goals)

## Find active work

Bare `task list` shows one Inbox page. Use the Inbox project ID (here `p100`) for an explicit export. An explicit label or filter replaces the default Inbox scope. `--all-projects` changes the scope and `--all` follows cursors. Sorting applies to the fetched rows. Upcoming uses UTC and excludes overdue tasks.

### 1. Export every active Inbox task as JSON lines

```sh
todoist task list --project id:p100 --all --ndjson
```

### 2. Get one page of IDs across projects

```sh
todoist task list --all-projects --limit 25 --ids-only
```

### 3. Inspect a project in the detailed table

```sh
todoist task list --project id:p200 --wide
```

### 4. List one section in sibling order

```sh
todoist task list --section id:s300 --all --sort order
```

### 5. Inspect direct subtasks

```sh
todoist task list --parent t101
```

### 6. Select one task for tab-separated output

```sh
todoist task list --id t101 --plain
```

### 7. Collect every active task with a label

```sh
todoist task list --label focus --all
```

### 8. Find urgent tasks due today or overdue across projects

```sh
todoist task list --filter "p1 & (today | overdue)" --all
```

### 9. Review overdue tasks by priority

```sh
todoist task list --preset overdue --all --sort priority
```

### 10. See one page of the next seven days in API order

```sh
todoist task list --preset next7 --sort none
```

### 11. Put the latest deadlines first

```sh
todoist task list --all-projects --all --sort deadline --sort-order desc
```

### 12. Find recently edited tasks in a project

```sh
todoist task list --project id:p200 --all --sort updated --sort-order desc
```

### 13. Sort overdue tasks and tasks due today alphabetically

```sh
todoist today --sort content
```

### 14. Plan two weeks in one project

```sh
todoist upcoming 14 --project id:p200
```

### 15. Check upcoming errands by priority

```sh
todoist upcoming --label errands --sort priority
```

### 16. Inspect reference status in version 2 JSON

```sh
todoist task view id:t101 --json --task-output-version 2
```

## History and activity

Use completion dates to see what you finished in a window, or due dates to see which finished tasks were scheduled for it. The history commands below fetch every page. Activity examples show one page.

### 17. Export a completion window

```sh
todoist completed --all --since 2026-03-01 --until 2026-03-07 --json
```

### 18. Select history by due window

```sh
todoist completed --all --completed-by due --since 2026-03-01 --until 2026-03-07
```

### 19. Review completed work in one project

```sh
todoist completed --all --project id:p200 --since yesterday
```

### 20. Sort a week of completed tasks oldest first

```sh
todoist task list --completed --all --since 2026-03-01 --until 2026-03-07 --sort completed --sort-order asc
```

### 21. Trace task completions

```sh
todoist activity --type task --event completed
```

### 22. Find comment events in a project

```sh
todoist activity --type comment --project id:p200
```

### 23. Audit project events by date

```sh
todoist activity --type project --since 2026-03-01 --until 2026-03-07
```

### 24. Limit activity to one collaborator

```sh
todoist activity --by u401 --limit 10
```

## Capture

Quick add sends the whole string to Todoist. Strict mode keeps the title literal. Numeric priority 4 means P1, while P4 maps to 1. A deadline can be later than the planned work date.

### 25. Preview the shorthand sent to Quick Add

```sh
todoist add "Buy stamps @errands p1" --dry-run --json
```

Payload `{"sync_quick_add":true,"text":"Buy stamps @errands p1"}`

### 26. Set a due expression in strict mode

```sh
todoist add "Send report" --strict --due tomorrow --dry-run --json
```

Payload `{"content":"Send report","due_string":"tomorrow"}`

### 27. Keep a literal hashtag in a title

```sh
todoist task add --content "Investigate #42" --dry-run --json
```

Payload `{"content":"Investigate #42"}`

### 28. Attach detailed instructions

```sh
todoist task add --content Deploy --description "Check staging first" --dry-run --json
```

Payload `{"content":"Deploy","description":"Check staging first"}`

### 29. Route work to a project

```sh
todoist task add --content Budget --project id:p200 --dry-run --json
```

Payload `{"content":"Budget","project_id":"p200"}`

### 30. File a task in a section

```sh
todoist task add --content Research --project id:p200 --section id:s300 --dry-run --json
```

Payload `{"content":"Research","project_id":"p200","section_id":"s300"}`

### 31. Create a subtask

```sh
todoist task add --content Proofread --parent t101 --dry-run --json
```

Payload `{"content":"Proofread","parent_id":"t101"}`

### 32. Apply two labels together

```sh
todoist task add --content Draft --label focus --label writing --dry-run --json
```

Payload `{"content":"Draft","labels":["focus","writing"]}`

### 33. Set top priority numerically

```sh
todoist task add --content Restore --priority 4 --dry-run --json
```

Payload `{"content":"Restore","priority":4}`

### 34. Use a date without a time

```sh
todoist task add --content Renew --due-date 2030-05-01 --dry-run --json
```

Payload `{"content":"Renew","due_date":"2030-05-01"}`

### 35. Schedule an exact instant

```sh
todoist task add --content Call --due-datetime 2030-05-01T10:00:00Z --dry-run --json
```

Payload `{"content":"Call","due_datetime":"2030-05-01T10:00:00Z"}`

### 36. Pass a recurring expression with language

```sh
todoist task add --content Reconcile --due "every Friday" --due-lang en --dry-run --json
```

Payload `{"content":"Reconcile","due_lang":"en","due_string":"every Friday"}`

### 37. Reserve a timed work block

```sh
todoist task add --content Write --due-datetime 2030-05-01T10:00:00Z --duration 45 --duration-unit minute --dry-run --json
```

Payload `{"content":"Write","due_datetime":"2030-05-01T10:00:00Z","duration":45,"duration_unit":"minute"}`

### 38. Separate the work date from the deadline

```sh
todoist task add --content Submit --due-date 2030-05-01 --deadline 2030-05-03 --dry-run --json
```

Payload `{"content":"Submit","deadline_date":"2030-05-03","due_date":"2030-05-01"}`

### 39. Make a reference heading

```sh
todoist task add --content Resources --reference --dry-run --json
```

Payload `{"content":"* Resources"}`

### 40. Specify sibling position zero

```sh
todoist task add --content Intro --order 0 --dry-run --json
```

Payload `{"content":"Intro","order":0}`

## Edit and move tasks

Here task t101 is a subtask titled `* Note` in section s300 of project p200. Task t102 is a top-level task in that section. Detaching preserves the section. Clearing the section keeps the project. Clearing a due date alongside another edit takes two writes when applied. Inspect the task if the second fails.

### 41. Rename a reference without making it completable

```sh
todoist task update id:t101 --content "Review proposal" --reference --dry-run --json
```

Payload `{"content":"* Review proposal"}`

### 42. Replace its description

```sh
todoist task update id:t101 --description "Include costs" --dry-run --json
```

Payload `{"description":"Include costs"}`

### 43. Clear just the description

```sh
todoist task update id:t101 --clear-description --dry-run --json
```

Payload `{"description":""}`

### 44. Replace the label set

```sh
todoist task update id:t101 --label reviewed --dry-run --json
```

Payload `{"labels":["reviewed"]}`

### 45. Remove every label

```sh
todoist task update id:t101 --clear-labels --dry-run --json
```

Payload `{"labels":[]}`

### 46. Reset to lowest priority

```sh
todoist task update id:t101 --priority p4 --dry-run --json
```

Payload `{"priority":1}`

### 47. Remove scheduling and recurrence

```sh
todoist task update id:t101 --clear-due --dry-run --json
```

Payload `{"clear_due":true,"id":"t101","payload":{}}`

### 48. Remove only the deadline

```sh
todoist task update id:t101 --clear-deadline --dry-run --json
```

Payload `{"deadline_date":null}`

### 49. Return work to the unassigned pool

```sh
todoist task update id:t101 --clear-assignee --dry-run --json
```

Payload `{"assignee_id":null}`

### 50. Clear scheduling and change priority together

```sh
todoist task update id:t101 --clear-due --priority p2 --dry-run --json
```

Payload `{"clear_due":true,"id":"t101","payload":{"priority":3}}`

### 51. Convert a heading back to a task

```sh
todoist task update id:t101 --reference=false --dry-run --json
```

Payload `{"content":"Note"}`

### 52. Move a task between projects

```sh
todoist task move id:t101 --project id:p201 --dry-run --json
```

Payload `{"project_id":"p201"}`

### 53. Move into a different section

```sh
todoist task move id:t101 --section id:s301 --dry-run --json
```

Payload `{"section_id":"s301"}`

### 54. Nest under a different parent

```sh
todoist task move id:t101 --parent t102 --dry-run --json
```

Payload `{"parent_id":"t102"}`

### 55. Detach from a parent

```sh
todoist task move id:t101 --clear-parent --dry-run --json
```

Payload `{"section_id":"s300"}`

### 56. Move a top-level task out of a section

```sh
todoist task move id:t102 --clear-section --dry-run --json
```

Payload `{"project_id":"p200"}`

## Projects and sections

Use a workspace you can create projects in. Look up section IDs within the destination project before moving tasks.

### 57. Find archived projects

```sh
todoist project list --archived
```

### 58. Look up collaborators

```sh
todoist project collaborators id:p200
```

### 59. Enumerate section IDs

```sh
todoist section list --project id:p200 --all --ids-only
```

### 60. Create a board

```sh
todoist project add --name Launch --view board --dry-run --json
```

Payload `{"name":"Launch","view_style":"board"}`

### 61. Create a child project

```sh
todoist project add --name Design --parent id:p200 --dry-run --json
```

Payload `{"name":"Design","parent_id":"p200"}`

### 62. Create a workspace project

```sh
todoist project add --name Sprint --workspace w501 --dry-run --json
```

Payload `{"name":"Sprint","workspace_id":"w501"}`

### 63. Pin a color-coded project

```sh
todoist project add --name Urgent --color red --favorite --dry-run --json
```

Payload `{"color":"red","is_favorite":true,"name":"Urgent"}`

### 64. Update the project brief

```sh
todoist project update --id id:p200 --description "Ship in May" --dry-run --json
```

Payload `{"description":"Ship in May"}`

### 65. Switch to list layout

```sh
todoist project update --id id:p200 --view list --dry-run --json
```

Payload `{"view_style":"list"}`

### 66. Add a workflow stage

```sh
todoist section add --project id:p200 --name "In review" --dry-run --json
```

Payload `{"name":"In review","project_id":"p200"}`

### 67. Rename a stage

```sh
todoist section update --id s300 --name Approved --dry-run --json
```

Payload `{"name":"Approved"}`

## Labels and saved filters

Quote queries so the shell passes operators through. Filter edits can read saved filters even during a preview.

### 68. Export label IDs

```sh
todoist label list --all --ids-only
```

### 69. Create a pinned label

```sh
todoist label add --name focus --favorite --dry-run --json
```

Payload `{"is_favorite":true,"name":"focus"}`

### 70. Change label order

```sh
todoist label update --id id:l601 --order 3 --dry-run --json
```

Payload `{"order":3}`

### 71. Unpin a label

```sh
todoist label update --id id:l601 --unfavorite --dry-run --json
```

Payload `{"is_favorite":false}`

### 72. Recolor a label

```sh
todoist label update --id id:l601 --color blue --dry-run --json
```

Payload `{"color":"blue"}`

### 73. Save a combined query

```sh
todoist filter add --name "Due soon" --query "today | overdue" --dry-run --json
```

Payload `{"name":"Due soon","query":"today | overdue"}`

### 74. Pin an urgent filter

```sh
todoist filter add --name Urgent --query p1 --favorite --dry-run --json
```

Payload `{"is_favorite":true,"name":"Urgent","query":"p1"}`

### 75. Change a saved query

```sh
todoist filter update id:f701 --query "@focus & today" --dry-run --json
```

Payload `{"id":"f701","payload":{"query":"@focus & today"}}`

### 76. Rename a filter

```sh
todoist filter update id:f701 --name "Focus today" --dry-run --json
```

Payload `{"id":"f701","payload":{"name":"Focus today"}}`

## Comments and reminders

Task comments follow the task. Project comments belong to the project. For a relative reminder choose a task with a due time. Offsets are in minutes.

### 77. Read a task discussion

```sh
todoist comment list --task t101
```

### 78. Read project notes

```sh
todoist comment list --project id:p200
```

### 79. Leave a task handoff

```sh
todoist comment add --task t101 --content "Waiting for review" --dry-run --json
```

Payload `{"content":"Waiting for review","task_id":"t101"}`

### 80. Post a project milestone

```sh
todoist comment add --project id:p200 --content "Beta shipped" --dry-run --json
```

Payload `{"content":"Beta shipped","project_id":"p200"}`

### 81. Correct a comment

```sh
todoist comment update --id c801 --content "Beta postponed" --dry-run --json
```

Payload `{"content":"Beta postponed"}`

### 82. Set a relative reminder

```sh
todoist reminder add id:t101 --before 1h30m --dry-run --json
```

Payload `{"TempID":"","ItemID":"t101","MinuteOffset":90,"Due":null}`

### 83. Set an absolute reminder

```sh
todoist reminder add id:t101 --at 2030-05-01T09:00:00Z --dry-run --json
```

Payload `{"TempID":"","ItemID":"t101","MinuteOffset":0,"Due":{"date":"2030-05-01T09:00:00Z"}}`

### 84. Adjust an existing offset

```sh
todoist reminder update r901 --before 15m --dry-run --json
```

Payload `{"ID":"r901","MinuteOffset":15,"Due":null}`

## Preferences and goals

Inspect current values with `todoist settings view` and available themes with `todoist settings themes`. Some choices appear as numeric codes in the preview.

### 85. Change the account timezone

```sh
todoist settings update --timezone Europe/Athens --dry-run --json
```

Payload `{"timezone":"Europe/Athens"}`

### 86. Use a 24-hour clock

```sh
todoist settings update --time-format 24 --dry-run --json
```

Payload `{"time_format":0}`

### 87. Use international dates

```sh
todoist settings update --date-format intl --dry-run --json
```

Payload `{"date_format":0}`

### 88. Start weeks on Monday

```sh
todoist settings update --start-day monday --dry-run --json
```

Payload `{"start_day":1}`

### 89. Define next week’s target day

```sh
todoist settings update --next-week friday --dry-run --json
```

Payload `{"next_week":5}`

### 90. Set a default reminder lead time

```sh
todoist settings update --auto-reminder 30 --dry-run --json
```

Payload `{"auto_reminder":30}`

### 91. Enable push reminders

```sh
todoist settings update --reminder-push on --dry-run --json
```

Payload `{"reminder_push":true}`

### 92. Disable desktop reminders

```sh
todoist settings update --reminder-desktop off --dry-run --json
```

Payload `{"reminder_desktop":false}`

### 93. Enable email reminders

```sh
todoist settings update --reminder-email on --dry-run --json
```

Payload `{"reminder_email":true}`

### 94. Silence desktop completions

```sh
todoist settings update --completed-sound-desktop off --dry-run --json
```

Payload `{"completed_sound_desktop":false}`

### 95. Enable mobile completion sounds

```sh
todoist settings update --completed-sound-mobile on --dry-run --json
```

Payload `{"completed_sound_mobile":true}`

### 96. Set daily and weekly goals

```sh
todoist stats goals --daily 4 --weekly 20 --dry-run --json
```

Payload `{"daily":4,"weekly":20}`

### 97. Enable vacation mode

```sh
todoist stats vacation --on --dry-run --json
```

Payload `{"vacation_mode":true}`

### 98. Disable vacation mode

```sh
todoist stats vacation --off --dry-run --json
```

Payload `{"vacation_mode":false}`

### 99. Set the initial page

```sh
todoist settings update --start-page today --dry-run --json
```

Payload `{"start_page":"today"}`

### 100. Change theme

```sh
todoist settings update --theme dark --dry-run --json
```

Payload `{"theme":11}`
