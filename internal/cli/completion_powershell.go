package cli

const powerShellCompletionMarker = "# todoist completion (powershell)"

const powerShellCompletion = powerShellCompletionMarker + `
` + powerShellInventory + `
$todoistLocalValues = '` + completionValueFlags + `'.Split(' ')
$todoistSkillTargets = ` + powerShellSkillTargets + `
$todoistGlobalFlags = @(
    '-h', '--help', '--version', '-q', '--quiet', '--quiet-json', '-v', '--verbose',
    '--accessible', '--json', '--plain', '--ndjson', '--ids-only', '--task-output-version', '--no-color',
    '--no-input', '--timeout', '--config', '--profile', '-n', '--dry-run', '-f',
    '--force', '--fuzzy', '--no-fuzzy', '--progress-jsonl', '--base-url'
)

# Command switches and value-taking flags are disjoint; suggestions combine both.
$todoistSwitchFlags = @{
    'skill update' = @('--backup')
    'skill uninstall' = @('--keep-modified')
    'completed' = @('--all', '--wide')
    'upcoming' = @('--wide')
    'add' = @('--strict')
    'auth login' = @('--token-stdin', '--print-env', '--oauth', '--oauth-device', '--read-only', '--no-browser')
    'task list' = @('--all', '--all-projects', '--completed', '--wide')
    'task add' = @('--quick', '--natural', '--reference')
    'task view' = @('--full', '--include-children')
    'task update' = @('--natural', '--reference', '--clear-due', '--clear-deadline', '--clear-labels', '--clear-assignee', '--clear-description')
    'task move' = @('--yes', '--clear-parent', '--clear-section')
    'task complete' = @('--yes', '--forever')
    'task delete' = @('--yes')
    'filter add' = @('--favorite')
    'filter update' = @('--favorite', '--unfavorite')
    'filter delete' = @('--yes')
    'project list' = @('--archived', '--all')
    'project collaborators' = @('--all')
    'project add' = @('--favorite')
    'project update' = @('--favorite')
    'project move' = @('--to-personal', '--yes')
    'section list' = @('--all')
    'label list' = @('--all')
    'label add' = @('--favorite')
    'label update' = @('--favorite', '--unfavorite')
    'comment list' = @('--all')
    'reminder delete' = @('--yes')
    'notification list' = @('--unread', '--read')
    'notification read' = @('--all', '--yes')
    'activity' = @('--all')
    'stats vacation' = @('--on', '--off')
    'agent schedule print' = @('--force', '--dry-run', '--cron')
    'agent planner' = @('--set')
    'doctor' = @('--strict')
    'planner' = @('--set')
}

$todoistValueFlags = @{
    'skill install' = @('--scope', '--path')
    'skill list' = @('--scope', '--path')
    'skill update' = @('--scope', '--path')
    'skill uninstall' = @('--scope', '--path')
    '' = @('--timeout', '--config', '--profile', '--progress-jsonl', '--base-url', '--task-output-version')
    'review' = @('--filter', '--out')
    'completed' = @('--completed-by', '--since', '--until', '--project', '--section', '--filter', '--cursor', '--limit', '--sort', '--sort-order')
    'upcoming' = @('--days', '--project', '--label', '--sort', '--truncate-width', '--sort-order')
    'inbox add' = @('--content', '--description', '--section', '--label', '--priority', '--due', '--due-date', '--due-datetime', '--due-lang', '--duration', '--duration-unit', '--deadline', '--assignee')
    'add' = @('--content', '--project', '--section', '--label', '--priority', '--due')
    'auth migrate' = @('--credential-store')
    'auth login' = @('--credential-store', '--client-id', '--oauth-authorize-url', '--oauth-token-url', '--oauth-device-url', '--oauth-listen', '--oauth-redirect-uri')
    'task reschedule' = @('--id', '--due-date', '--due-datetime', '--due-local-datetime')
    'today' = @('--sort', '--sort-order')
    'inbox' = @('--sort', '--sort-order')
    'filter show' = @('--sort', '--sort-order')
    'task list' = @('--filter', '--project', '--section', '--parent', '--label', '--id', '--cursor', '--limit', '--completed-by', '--since', '--until', '--preset', '--sort', '--truncate-width', '--sort-order')
    'task add' = @('--content', '--description', '--project', '--section', '--parent', '--label', '--priority', '--due', '--due-date', '--due-datetime', '--due-lang', '--duration', '--duration-unit', '--deadline', '--assignee', '--order')
    'task view' = @('--id', '--sort', '--sort-order')
    'task update' = @('--id', '--content', '--description', '--label', '--priority', '--due', '--due-date', '--due-datetime', '--due-lang', '--duration', '--duration-unit', '--deadline', '--assignee', '--project', '--order')
    'task move' = @('--id', '--project', '--section', '--parent', '--filter')
    'task complete' = @('--id', '--filter')
    'task reopen' = @('--id')
    'task delete' = @('--id')
    'filter add' = @('--name', '--query', '--color')
    'filter update' = @('--id', '--name', '--query', '--color')
    'filter delete' = @('--id')
    'project list' = @('--cursor', '--limit')
    'project view' = @('--id')
    'project browse' = @('--id')
    'project collaborators' = @('--id', '--cursor', '--limit')
    'project add' = @('--name', '--description', '--parent', '--color', '--view', '--workspace')
    'project update' = @('--id', '--name', '--description', '--color', '--view')
    'project move' = @('--id', '--to-workspace', '--visibility')
    'project archive' = @('--id')
    'project unarchive' = @('--id')
    'project delete' = @('--id')
    'section list' = @('--project', '--cursor', '--limit')
    'section add' = @('--name', '--project')
    'section update' = @('--id', '--name')
    'section delete' = @('--id')
    'label list' = @('--cursor', '--limit')
    'label add' = @('--name', '--color', '--order')
    'label update' = @('--id', '--name', '--color', '--order')
    'label delete' = @('--id')
    'comment list' = @('--task', '--project', '--cursor', '--limit')
    'comment add' = @('--content', '--task', '--project')
    'comment update' = @('--id', '--content')
    'comment delete' = @('--id')
    'reminder list' = @('--task')
    'reminder add' = @('--task', '--before', '--at')
    'reminder update' = @('--id', '--before', '--at')
    'reminder delete' = @('--id')
    'notification list' = @('--type', '--limit', '--offset')
    'notification view' = @('--id')
    'notification accept' = @('--id')
    'notification reject' = @('--id')
    'notification read' = @('--id')
    'notification unread' = @('--id')
    'activity' = @('--since', '--until', '--type', '--event', '--project', '--by', '--limit', '--cursor')
    'stats goals' = @('--daily', '--weekly')
    'settings update' = @('--timezone', '--time-format', '--date-format', '--start-day', '--theme', '--auto-reminder', '--next-week', '--start-page', '--reminder-push', '--reminder-desktop', '--reminder-email', '--completed-sound-desktop', '--completed-sound-mobile')
    'agent plan' = @('--out', '--planner', '--plan-version', '--context-project', '--context-label', '--context-completed')
    'agent apply' = @('--plan', '--confirm', '--planner', '--policy', '--on-error', '--plan-version', '--context-project', '--context-label', '--context-completed')
    'agent run' = @('--plan', '--confirm', '--planner', '--policy', '--instruction', '--out', '--on-error', '--plan-version', '--context-project', '--context-label', '--context-completed')
    'agent schedule print' = @('--weekly', '--policy', '--planner', '--instruction', '--plan', '--confirm', '--on-error', '--plan-version', '--context-project', '--context-label', '--context-completed', '--bin')
    'agent planner' = @('--cmd')
    'completion install' = @('--path')
    'completion uninstall' = @('--path')
    'schema' = @('--name')
    'planner' = @('--cmd')
}

$todoistValues = @{
    'skill install|--scope' = @('local', 'global')
    'skill list|--scope' = @('local', 'global')
    'skill update|--scope' = @('local', 'global')
    'skill uninstall|--scope' = @('local', 'global')
    'task add|--reference' = @('true', 'false')
    'task update|--reference' = @('true', 'false')
    'completed|--sort' = @('due', 'deadline', 'priority', 'added', 'updated', 'completed', 'content', 'order', 'none')
    'completed|--sort-order' = @('asc', 'desc')
    'completed|--completed-by' = @('completion', 'due')
    'upcoming|--sort' = @('due', 'deadline', 'priority', 'added', 'updated', 'completed', 'content', 'order', 'none')
    'add|--priority' = @('1', '2', '3', '4', 'p1', 'p2', 'p3', 'p4')
    'inbox add|--priority' = @('1', '2', '3', '4', 'p1', 'p2', 'p3', 'p4')
    'inbox add|--duration-unit' = @('minute', 'day')
    'task list|--completed-by' = @('completion', 'due')
    'task list|--preset' = @('today', 'overdue', 'next7')
    'task list|--sort' = @('due', 'deadline', 'priority', 'added', 'updated', 'completed', 'content', 'order', 'none')
    'today|--sort' = @('due', 'deadline', 'priority', 'added', 'updated', 'completed', 'content', 'order', 'none')
    'inbox|--sort' = @('due', 'deadline', 'priority', 'added', 'updated', 'completed', 'content', 'order', 'none')
    'filter show|--sort' = @('due', 'deadline', 'priority', 'added', 'updated', 'completed', 'content', 'order', 'none')
    'task view|--sort' = @('due', 'deadline', 'priority', 'added', 'updated', 'completed', 'content', 'order', 'none')
    'task list|--sort-order' = @('asc', 'desc')
    'task view|--sort-order' = @('asc', 'desc')
    'today|--sort-order' = @('asc', 'desc')
    'upcoming|--sort-order' = @('asc', 'desc')
    'inbox|--sort-order' = @('asc', 'desc')
    'filter show|--sort-order' = @('asc', 'desc')
    'task add|--priority' = @('1', '2', '3', '4', 'p1', 'p2', 'p3', 'p4')
    'task add|--duration-unit' = @('minute', 'day')
    'task update|--priority' = @('1', '2', '3', '4', 'p1', 'p2', 'p3', 'p4')
    'task update|--duration-unit' = @('minute', 'day')
    'project move|--visibility' = @('restricted', 'team', 'public')
    'activity|--type' = @('task', 'comment', 'project')
    'settings update|--time-format' = @('12', '12h', '24', '24h')
    'settings update|--date-format' = @('us', 'mm-dd-yyyy', 'mdy', 'intl', 'dd-mm-yyyy', 'dmy')
    'settings update|--start-day' = @('monday', 'tuesday', 'wednesday', 'thursday', 'friday', 'saturday', 'sunday', 'mon', 'tue', 'wed', 'thu', 'fri', 'sat', 'sun')
    'settings update|--theme' = @('todoist', 'dark', 'moonstone', 'tangerine', 'kale', 'blueberry', 'lavender', 'raspberry')
	'settings update|--next-week' = @('monday', 'tuesday', 'wednesday', 'thursday', 'friday', 'saturday', 'sunday', 'mon', 'tue', 'wed', 'thu', 'fri', 'sat', 'sun')
    'settings update|--reminder-push' = @('true', 'on', 'yes', '1', 'false', 'off', 'no', '0')
    'settings update|--reminder-desktop' = @('true', 'on', 'yes', '1', 'false', 'off', 'no', '0')
    'settings update|--reminder-email' = @('true', 'on', 'yes', '1', 'false', 'off', 'no', '0')
    'settings update|--completed-sound-desktop' = @('true', 'on', 'yes', '1', 'false', 'off', 'no', '0')
    'settings update|--completed-sound-mobile' = @('true', 'on', 'yes', '1', 'false', 'off', 'no', '0')
    'agent apply|--on-error' = @('fail', 'continue')
    'agent run|--on-error' = @('fail', 'continue')
    'agent schedule print|--on-error' = @('fail', 'continue')
    '|--task-output-version' = @('1', '2')
    'schema|--name' = @('task_write_ack', 'task_unchanged', 'task_partial_edit', 'task_batch', 'task_expanded_view', 'task_expanded_view_v2', 'task_write_result', 'task_write_result_v2', 'task_write_record', 'task_write_record_v2', 'skill_result', 'skill_list', 'review_report', 'authorization', 'auth_status', 'profile_list', 'profile_current', 'profile_use', 'profile_remove', 'doctor', 'ids_only', 'task_item', 'task_list', 'task_item_ndjson', 'task_item_v2', 'task_list_v2', 'error', 'plan', 'plan_preview', 'planner_request')
}

$todoistCompleter = {
    param($wordToComplete, $commandAst, $cursorPosition)

    $tokens = @()
    $elements = @($commandAst.CommandElements)
    for ($index = 1; $index -lt $elements.Count; $index++) {
        $element = $elements[$index]
        if ($element.Extent.StartOffset -ge $cursorPosition) {
            continue
        }
        if ($element.Extent.EndOffset -ge $cursorPosition) {
            continue
        }
		if ($element -is [System.Management.Automation.Language.StringConstantExpressionAst]) {
			$tokens += [string]$element.Value
		} else {
			$tokens += [string]$element.Extent.Text
        }
    }

    # Match the global parser before selecting a command. Required values
    # consume even flag-shaped words. Only progress has an optional value.
    $path = ''
    $routeDone = $false
    $pending = $null
    $helpFlag = $false
    $helpPath = $null
    $seen = [System.Collections.Generic.HashSet[string]]::new([StringComparer]::Ordinal)
    foreach ($token in $tokens) {
        if ($null -ne $pending) {
            $consume = $pending -ne '--progress-jsonl' -or !$token.StartsWith('-')
            $pending = $null
            if ($consume) { continue }
        }
        if ($token -eq '--') { return }
        if ($token.StartsWith('-')) {
            $parts = $token.Split('=', 2)
            $flag = $parts[0]
            if ($todoistValueFlags[''] -ccontains $flag) {
                if ($parts.Count -eq 1) { $pending = $flag }
            } elseif ($flag -cin @('--help', '-h')) {
                $helpFlag = $parts.Count -eq 1 -or $parts[1] -cin @('1','t','T','true','True','TRUE')
            } elseif ($todoistGlobalFlags -cnotcontains $token) {
                # A shell can follow --path as well as precede it.
                if ($path -notin @('completion install', 'completion uninstall')) { $routeDone = $true }
                $name = $flag -creplace '^--?', ''
                if ($todoistLocalValues -cnotcontains $name) { continue }
                $flag = "--$name"
                if ($parts.Count -eq 1) { $pending = $flag }
            }
            [void]$seen.Add($flag)
            continue
        }

        if ($routeDone) { continue }
        # IDs eligibility uses the original positional help path, while
        # topic suggestions continue through the remaining command words.
        if ($token -ceq 'help' -and $null -eq $helpPath -and !$path.Contains(' ')) {
            $helpPath = "$path help".Trim()
            continue
        }
        if ($path -eq 'completion' -and $token.Trim() -in @('bash', 'zsh', 'fish', 'powershell', 'pwsh')) {
            $token = $token.Trim().ToLowerInvariant()
        }
        # A shell after install/uninstall is an operand, not another subcommand.
        if ($path -in @('completion install', 'completion uninstall') -or
            $todoistCommands[$path] -notcontains $token) {
            $routeDone = $true
            continue
        }
        $path = if ($path) { "$path $token" } else { $token }
        if ($todoistAliases.ContainsKey($path)) { $path = $todoistAliases[$path] }
    }

    $valueFlag = $pending
    $valuePrefix = $wordToComplete
    $completionPrefix = ''
    if ($pending -eq '--progress-jsonl' -and $wordToComplete.StartsWith('-')) {
        $valueFlag = $null
    }
    if ($null -eq $valueFlag -and $wordToComplete.Contains('=')) {
        $equals = $wordToComplete.IndexOf('=')
        $valueFlag = $wordToComplete.Substring(0, $equals)
        $valuePrefix = $wordToComplete.Substring($equals + 1)
        $completionPrefix = "$valueFlag="
        if ($valueFlag -cmatch '^-[^-]' -and $todoistLocalValues -ccontains $valueFlag.Substring(1)) {
            $valueFlag = "-$valueFlag"
        }
    }

    if ($null -ne $valueFlag) {
        if ($todoistValues.ContainsKey("$path|$valueFlag")) {
            $values = @($todoistValues["$path|$valueFlag"])
        } elseif ($todoistValues.ContainsKey("|$valueFlag")) {
            $values = @($todoistValues["|$valueFlag"])
        } else {
            return
        }
        foreach ($value in $values) {
            if ($value.StartsWith($valuePrefix, [System.StringComparison]::OrdinalIgnoreCase)) {
                $completion = "$completionPrefix$value"
                New-Object System.Management.Automation.CompletionResult -ArgumentList @($completion, $completion, 'ParameterValue', $completion)
            }
        }
        return
    }

    $blocked = @()
    foreach ($flag in @('--config', '--base-url', '--profile', '--progress-jsonl')) {
        if ($seen.Contains($flag)) { $blocked += $flag }
    }
    if ($seen.Contains('--quiet') -or $seen.Contains('-q')) { $blocked += @('--verbose', '-v') }
    if ($seen.Contains('--verbose') -or $seen.Contains('-v')) { $blocked += @('--quiet', '-q') }

    # Version exits before mode validation. Help still checks mode conflicts.
    if (!$seen.Contains('--version')) {
        $modes = @('--json', '--plain', '--ndjson', '--ids-only')
        foreach ($mode in $modes) {
            if ($seen.Contains($mode)) { $blocked += $modes -ne $mode }
        }
        if (!$helpFlag -and $null -ne $helpPath) {
            $blocked += @($todoistUnsupported[$helpPath])
        } elseif (!$helpFlag) {
            $blocked += @($todoistUnsupported[$path])
            if ($seen.Contains('--task-output-version')) {
                $blocked += @('--plain', '--ids-only', '--dry-run', '-n')
            }
            if ($seen.Contains('--plain') -or $seen.Contains('--ids-only') -or
                $seen.Contains('--dry-run') -or $seen.Contains('-n')) {
                $blocked += '--task-output-version'
            }
        }
    }

    $repeatable = @('--context-label', '--context-project')
    if ($path -in @('add', 'inbox add', 'task add', 'task update')) { $repeatable += '--label' }
    if ($path) {
        foreach ($flag in $todoistValueFlags[$path]) {
            if ($seen.Contains($flag) -and $flag -notin $repeatable) { $blocked += $flag }
        }
    }
    $candidates = @($todoistGlobalFlags) + @($todoistSwitchFlags[$path]) + @($todoistValueFlags[$path])
    if (!$wordToComplete.StartsWith('-')) {
        if (!$routeDone) { $candidates += @($todoistCommands[$path]) }
        if ($path -in @('skill install', 'skill list', 'skill update', 'skill uninstall')) {
            $candidates += $todoistSkillTargets
        }
    }

    foreach ($candidate in ($candidates | Sort-Object -Unique)) {
        if ($blocked -contains $candidate) { continue }
        if ($candidate.StartsWith($wordToComplete, [System.StringComparison]::OrdinalIgnoreCase)) {
            New-Object System.Management.Automation.CompletionResult -ArgumentList @($candidate, $candidate, 'ParameterValue', $candidate)
        }
    }
}.GetNewClosure()

Register-ArgumentCompleter -Native -CommandName todoist -ScriptBlock $todoistCompleter

Remove-Variable todoistLocalValues, todoistUnsupported, todoistCommands, todoistAliases, todoistGlobalFlags, todoistSwitchFlags, todoistValueFlags, todoistValues, todoistSkillTargets, todoistCompleter
`
