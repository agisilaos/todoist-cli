$ErrorActionPreference = 'Stop'
Set-StrictMode -Version Latest

$root = Split-Path -Parent $PSScriptRoot
$work = Join-Path ([System.IO.Path]::GetTempPath()) ("todoist-powershell-completion-" + [System.Guid]::NewGuid())
$binary = Join-Path $work 'todoist'

function Get-CompletionText {
    param([Parameter(Mandatory = $true)][string]$Line)

    return @((TabExpansion2 $Line $Line.Length).CompletionMatches | ForEach-Object CompletionText)
}

function Assert-ContainsCompletion {
    param(
        [Parameter(Mandatory = $true)][string]$Line,
        [Parameter(Mandatory = $true)][string]$Expected
    )

    $matches = Get-CompletionText -Line $Line
    if ($matches -notcontains $Expected) {
        throw "Expected '$Expected' for '$Line'; got: $($matches -join ', ')"
    }
}

function Assert-OmitsCompletion {
    param(
        [Parameter(Mandatory = $true)][string]$Line,
        [Parameter(Mandatory = $true)][string]$Unexpected
    )

    $matches = Get-CompletionText -Line $Line
    if ($matches -contains $Unexpected) {
        throw "Did not expect '$Unexpected' for '$Line'; got: $($matches -join ', ')"
    }
}

try {
    New-Item -ItemType Directory -Path $work | Out-Null
    Push-Location $root
    try {
        go build -o $binary ./cmd/todoist
        & $binary completion powershell | Out-String | Invoke-Expression

        Assert-ContainsCompletion 'todoist pro' 'project'
        Assert-ContainsCompletion 'todoist sk' 'skill'
        Assert-ContainsCompletion 'todoist skill up' 'update'
        Assert-ContainsCompletion 'todoist skill install co' 'codex'
        Assert-ContainsCompletion 'todoist skill update codex --ba' '--backup'
        Assert-ContainsCompletion 'todoist skill uninstall claude-code --ke' '--keep-modified'
        Assert-ContainsCompletion 'todoist skill install --scope ' 'local'
        Assert-ContainsCompletion 'todoist skill update --scope=gl' '--scope=global'
        Assert-ContainsCompletion 'todoist rev' 'review'
        Assert-ContainsCompletion 'todoist help rev' 'review'
        foreach ($topic in @('task help', 'help task')) {
            Assert-ContainsCompletion "todoist $topic comp" 'complete'
            Assert-ContainsCompletion "todoist $topic rm --ids" '--ids-only'
        }
        Assert-ContainsCompletion 'todoist agent help schedule pr' 'print'
        Assert-ContainsCompletion 'todoist help agent schedule pr' 'print'
        Assert-ContainsCompletion 'todoist task --profile work help comp' 'complete'
        Assert-ContainsCompletion 'todoist help auth login --ids' '--ids-only'
        Assert-ContainsCompletion 'todoist notification l' 'ls'
        Assert-ContainsCompletion 'todoist notification ls --t' '--type'
        Assert-ContainsCompletion 'todoist completion p' 'pwsh'
        Assert-ContainsCompletion 'todoist agent schedule ' 'print'
        foreach ($alias in @('ls', 'show', 'rm', 'del')) {
            Assert-ContainsCompletion 'todoist task ' $alias
        }
        Assert-ContainsCompletion 'todoist task ' '--json'
        Assert-ContainsCompletion 'todoist task list --j' '--json'
        Assert-ContainsCompletion 'todoist task add --pr' '--priority'
        Assert-OmitsCompletion 'todoist filter list --n' '--name'
        Assert-ContainsCompletion 'todoist task add --priority p' 'p1'
        Assert-ContainsCompletion 'todoist task add --priority=p' '--priority=p1'
        # Both partitions contribute suggestions; only value-taking flags skip
        # the next token while resolving command paths.
        Assert-ContainsCompletion 'todoist task add --qu' '--quick'
        Assert-ContainsCompletion 'todoist task add --quick --pr' '--priority'
        Assert-ContainsCompletion 'todoist review --f' '--filter'
        Assert-ContainsCompletion 'todoist stats vacation --o' '--on'
        Assert-ContainsCompletion 'todoist --profile task task add --pr' '--priority'
        Assert-ContainsCompletion "todoist task add --content 'two words' --pr" '--priority'
        Assert-ContainsCompletion 'todoist task show --i' '--id'
        Assert-ContainsCompletion 'todoist task view --task-output-version ' '1'
        Assert-ContainsCompletion 'todoist task view --task-output-version ' '2'
        Assert-ContainsCompletion 'todoist task view --task-output-version=2' '--task-output-version=2'
        Assert-ContainsCompletion 'todoist --task-output-version 2 task list --s' '--sort'
        Assert-ContainsCompletion 'todoist schema --name task_item_v' 'task_item_v2'
        Assert-OmitsCompletion 'todoist task add -- --pr' '--priority'

        Assert-ContainsCompletion 'todoist task list --sort ' 'priority'
        Assert-ContainsCompletion 'todoist task list --preset ' 'next7'
        Assert-ContainsCompletion 'todoist completed --completed-by ' 'due'
        Assert-ContainsCompletion 'todoist project move --visibility ' 'restricted'
        Assert-ContainsCompletion 'todoist agent apply --on-error ' 'continue'
        Assert-ContainsCompletion 'todoist settings update --next-week ' 'monday'
        Assert-OmitsCompletion 'todoist settings update --auto-reminder ' 'true'

        # Command operands can look like flags. Only completed options count.
        Assert-OmitsCompletion 'todoist task ls -limit 5 --lim' '--limit'
        Assert-OmitsCompletion 'todoist task update --content=title --co' '--content'
        Assert-ContainsCompletion 'todoist task update --content --priority --pr' '--priority'
        Assert-OmitsCompletion 'todoist task update --content --priority --co' '--content'
        Assert-ContainsCompletion 'todoist task list --filter --json --pl' '--plain'
        Assert-ContainsCompletion 'todoist task add --content -- --pr' '--priority'
        Assert-ContainsCompletion 'todoist task add --label home --lab' '--label'
        Assert-ContainsCompletion 'todoist agent run --context-project=home --context-p' '--context-project'
        Assert-OmitsCompletion 'todoist task list --label home --lab' '--label'
        Assert-ContainsCompletion 'todoist task list --sort due --sort ' 'priority'
        Assert-ContainsCompletion 'todoist task list --sort due --sort=pr' '--sort=priority'
        Assert-ContainsCompletion 'todoist completion install --path file f' 'fish'
        Assert-ContainsCompletion 'todoist completion uninstall --path=file p' 'pwsh'
        Assert-OmitsCompletion "todoist completion ' Fish ' --ids" '--ids-only'
        Assert-OmitsCompletion 'todoist auth help login --ids' '--ids-only'
        Assert-ContainsCompletion 'todoist auth help login -h --ids' '--ids-only'
        Assert-ContainsCompletion 'todoist auth help login --task-o' '--task-output-version'
        Assert-ContainsCompletion 'todoist task list -sort=p' '-sort=priority'
        Assert-ContainsCompletion 'todoist task list -sort p' 'priority'
        Assert-ContainsCompletion 'todoist completion install fish --pa' '--path'
        Assert-OmitsCompletion 'todoist completion install fish --path file --pa' '--path'
        Assert-ContainsCompletion 'todoist --progress-jsonl --profile work task ls --li' '--limit'
        Assert-ContainsCompletion 'todoist task list --progress-jsonl --li' '--limit'
        Assert-OmitsCompletion 'todoist task list --progress-jsonl --pr' '--progress-jsonl'
        Assert-OmitsCompletion 'todoist --profile=work task list --pr' '--profile'
        Assert-ContainsCompletion 'todoist --profile --config task list --co' '--config'
        Assert-ContainsCompletion 'todoist task list --timeout 2 --ti' '--timeout'
        Assert-ContainsCompletion 'todoist task list --task-output-version 1 --ta' '--task-output-version'
        Assert-OmitsCompletion 'todoist task list -q --ve' '--verbose'
        Assert-OmitsCompletion 'todoist task list --verbose -q' '-q'
        Assert-ContainsCompletion 'todoist task list --quiet-json --ve' '--verbose'
        Assert-OmitsCompletion 'todoist task list --json --pl' '--plain'
        Assert-OmitsCompletion 'todoist task list --ids-only --nd' '--ndjson'
        Assert-ContainsCompletion 'todoist task list --version --json --pl' '--plain'
        Assert-OmitsCompletion 'todoist task list --version -v --qu' '--quiet'
        Assert-OmitsCompletion 'todoist task rm --ids' '--ids-only'
        Assert-OmitsCompletion 'todoist task rm --task-o' '--task-output-version'
        Assert-ContainsCompletion 'todoist task rm --task-output-version=' '--task-output-version=2'
        Assert-ContainsCompletion 'todoist task rm --help --ids' '--ids-only'
        Assert-OmitsCompletion 'todoist task rm --help -h=false --ids' '--ids-only'
        Assert-ContainsCompletion 'todoist task help rm --task-o' '--task-output-version'
        Assert-ContainsCompletion 'todoist task show --task-o' '--task-output-version'
        Assert-ContainsCompletion 'todoist view --task-o' '--task-output-version'
        Assert-OmitsCompletion 'todoist task list -n --task-o' '--task-output-version'
        Assert-OmitsCompletion 'todoist task list --plain --task-o' '--task-output-version'
        Assert-ContainsCompletion 'todoist task list --filter --dry-run --task-o' '--task-output-version'
        foreach ($conflict in @('--plain', '--ids-only', '--dry-run', '-n')) {
            Assert-OmitsCompletion "todoist task list $conflict --task-o" '--task-output-version'
            Assert-OmitsCompletion 'todoist task list --task-output-version=2 -' $conflict
            Assert-OmitsCompletion 'todoist task list --task-output-version 1 -' $conflict
            Assert-ContainsCompletion 'todoist task list --task-output-version 1 --help -' $conflict
            Assert-ContainsCompletion 'todoist task list --version --task-output-version=2 -' $conflict
            Assert-ContainsCompletion 'todoist task list --filter --task-output-version -' $conflict
        }
        Assert-ContainsCompletion 'todoist task help list --task-output-version=2 --pl' '--plain'
    } finally {
        Pop-Location
    }
} finally {
    if (Test-Path -LiteralPath $work) {
        Remove-Item -LiteralPath $work -Recurse -Force
    }
}
