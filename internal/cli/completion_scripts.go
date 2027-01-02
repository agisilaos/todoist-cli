package cli

//go:generate go test -count=1 -run=^TestCompletionInventoryGenerated -args -update-completion-inventory

const bashCompletion = `# todoist completion
_todoist() {
  # Readline splits assignments and URLs. Only join adjacent fragments:
  # --description= followed by a space is already a complete argument.
  local -a tokens
  local line="${COMP_LINE-}" part prev="" i end=-1
  for ((i=0; i<=COMP_CWORD; i++)); do
    part="${COMP_WORDS[i]}"
    if (( end >= 0 )) && [[ "$part" == "=" || "$part" == ":" || "$part" == "@" || "$prev" == "@" || "$prev" == "=" || "$prev" == ":" ]] &&
       [[ -z "${COMP_LINE-}" || ( -n "$part" && "$line" == "$part"* ) ]]; then
      tokens[end]+="$part"
    else
      end=$((end+1))
      tokens[end]="$part"
    fi
    line="${line#*"$part"}"
    prev="$part"
  done

  # Strip matching literal quotes from whole words and assignment values.
  # Never evaluate command substitutions, expansions or escapes.
  local value
  for ((i=1; i<end; i++)); do
    value="${tokens[i]}"
    case "$value" in
      \"*\"|\'*\') tokens[i]="${value:1:${#value}-2}" ;;
      -*=*)
        value="${value#*=}"
        case "$value" in
          \"*\"|\'*\') tokens[i]="${tokens[i]%%=*}=${value:1:${#value}-2}" ;;
        esac ;;
    esac
  done

  local cur="${tokens[end]}" route="" pending="" word
  local children options switches operands=0 inbox_list=0 literal=0 flags_only=0
  local unsorted=0 direction=0 view_url="" blocked="" option selected=" "
  local ids_only=0 versioned=0 dry_run=0 force=0 no_input=0 help_flag=0 help_topic=0 ids_help=0
  local globals="--help -h --version --quiet -q --quiet-json --verbose -v --accessible --json --plain --ndjson --no-color --timeout --config --profile --fuzzy --no-fuzzy --progress-jsonl --base-url"
  local global_values="--timeout --config --profile --progress-jsonl --base-url --task-output-version"
  COMPREPLY=()

  # Walk only words before the cursor. A flag value can itself look like
  # a command, another flag or the end of options.
  for ((i=1; i<=end; i++)); do
    children="" options="" switches=""
    case "$route" in
      "inbox")
        if (( ! inbox_list )); then children="` + completionWordsInbox + `"; fi
        options="--sort --sort-order" ;;
      "auth") children="` + completionWordsAuth + `" ;;
      "profile") children="` + completionWordsProfile + `" ;;
      "task") children="` + completionWordsTask + `" ;;
      "filter") children="` + completionWordsFilter + `" ;;
      "project") children="` + completionWordsProject + `" ;;
      "workspace") children="` + completionWordsWorkspace + `" ;;
      "section") children="` + completionWordsSection + `" ;;
      "label") children="` + completionWordsLabel + `" ;;
      "comment") children="` + completionWordsComment + `" ;;
      "reminder") children="` + completionWordsReminder + `" ;;
      "notification") children="` + completionWordsNotification + `" ;;
      "stats") children="` + completionWordsStats + `" ;;
      "settings") children="` + completionWordsSettings + `" ;;
      "agent") children="` + completionWordsAgent + `" ;;
      "agent schedule") children="` + completionWordsAgentSchedule + `" ;;
      "skill") children="` + completionWordsSkill + `" ;;
      "completion") children="` + completionWordsCompletion + `" ;;
      "") children="` + completionWordsRoot + `" ;;
      "activity") switches="--all"; options="--since --until --type --event --project --by --limit --cursor" ;;
      "add") switches="--strict"; options="--content --project --section --label --priority --due" ;;
      "agent apply") options="--plan --confirm --planner --policy --on-error --plan-version --context-project --context-label --context-completed" ;;
      "agent plan") options="--out --planner --plan-version --context-project --context-label --context-completed" ;;
      "agent planner") switches="--set"; options="--cmd" ;;
      "agent run") options="--plan --confirm --planner --policy --instruction --out --on-error --plan-version --context-project --context-label --context-completed" ;;
      "agent schedule print") switches="--cron"; options="--weekly --policy --planner --instruction --plan --confirm --on-error --plan-version --context-project --context-label --context-completed --bin" ;;
      "auth login") switches="--token-stdin --print-env --oauth --oauth-device --read-only --no-browser"; options="--credential-store --client-id --oauth-authorize-url --oauth-token-url --oauth-device-url --oauth-listen --oauth-redirect-uri" ;;
      "auth migrate") options="--credential-store" ;;
      "comment add") options="--content --task --project" ;;
      "comment delete") options="--id" ;;
      "comment list") switches="--all"; options="--task --project --cursor --limit" ;;
      "comment update") options="--id --content" ;;
      "completed") switches="--all --wide"; options="--completed-by --since --until --project --section --filter --cursor --limit --sort --sort-order --parent --truncate-width" ;;
      "completion install") options="--path" ;;
      "completion uninstall") options="--path" ;;
      "doctor") switches="--strict" ;;
      "filter add") switches="--favorite"; options="--name --query --color" ;;
      "filter delete") switches="--yes"; options="--id" ;;
      "filter show") options="--sort --sort-order" ;;
      "filter update") switches="--favorite --unfavorite"; options="--id --name --query --color" ;;
      "inbox add") options="--content --description --section --label --priority --due --due-date --due-datetime --due-lang --duration --duration-unit --deadline --assignee" ;;
      "label add") switches="--favorite"; options="--name --color --order" ;;
      "label delete") options="--id" ;;
      "label list") switches="--all"; options="--cursor --limit" ;;
      "label update") switches="--favorite --unfavorite"; options="--id --name --color --order" ;;
      "notification accept") options="--id" ;;
      "notification list") switches="--unread --read"; options="--type --limit --offset" ;;
      "notification read") switches="--all --yes"; options="--id" ;;
      "notification reject") options="--id" ;;
      "notification unread") options="--id" ;;
      "notification view") options="--id" ;;
      "planner") switches="--set"; options="--cmd" ;;
      "project add") switches="--favorite"; options="--name --description --parent --color --view --workspace" ;;
      "project archive") options="--id" ;;
      "project browse") options="--id" ;;
      "project collaborators") switches="--all"; options="--id --cursor --limit" ;;
      "project delete") options="--id" ;;
      "project list") switches="--archived --all"; options="--cursor --limit" ;;
      "project move") switches="--to-personal --yes"; options="--id --to-workspace --visibility" ;;
      "project unarchive") options="--id" ;;
      "project update") switches="--favorite"; options="--id --name --description --color --view" ;;
      "project view") options="--id" ;;
      "reminder add") options="--task --before --at" ;;
      "reminder delete") switches="--yes"; options="--id" ;;
      "reminder list") options="--task" ;;
      "reminder update") options="--id --before --at" ;;
      "review") options="--filter --out" ;;
      "schema") options="--name" ;;
      "section add") options="--name --project" ;;
      "section delete") options="--id" ;;
      "section list") switches="--all"; options="--project --cursor --limit" ;;
      "section update") options="--id --name" ;;
      "settings update") options="--timezone --time-format --date-format --start-day --theme --auto-reminder --next-week --start-page --reminder-push --reminder-desktop --reminder-email --completed-sound-desktop --completed-sound-mobile" ;;
      "skill install") options="--scope --path" ;;
      "skill list") options="--scope --path" ;;
      "skill uninstall") switches="--keep-modified"; options="--scope --path" ;;
      "skill update") switches="--backup"; options="--scope --path" ;;
      "stats goals") options="--daily --weekly" ;;
      "stats vacation") switches="--on --off" ;;
      "task add") switches="--quick --natural --reference"; options="--content --description --project --section --parent --label --priority --due --due-date --due-datetime --due-lang --duration --duration-unit --deadline --assignee --order" ;;
      "task complete") switches="--yes --forever"; options="--id --filter" ;;
      "task delete") switches="--yes"; options="--id" ;;
      "task list") switches="--all --all-projects --completed --wide"; options="--filter --project --section --parent --label --id --cursor --limit --completed-by --since --until --preset --sort --truncate-width --sort-order" ;;
      "task move") switches="--yes --clear-parent --clear-section"; options="--id --project --section --parent --filter" ;;
      "task reopen") options="--id" ;;
      "task reschedule") options="--id --due-date --due-datetime --due-local-datetime" ;;
      "task update") switches="--natural --reference --clear-due --clear-deadline --clear-labels --clear-assignee --clear-description"; options="--id --content --description --label --priority --due --due-date --due-datetime --due-lang --duration --duration-unit --deadline --assignee --project --order" ;;
      "task view") switches="--full --include-children"; options="--id --sort --sort-order" ;;
      "today") options="--sort --sort-order" ;;
      "upcoming") switches="--wide"; options="--days --project --label --sort --truncate-width --sort-order" ;;
    esac
    if (( i == end )); then break; fi
    word="${tokens[i]}"
    if [[ -n "$pending" ]]; then
      if [[ "$pending" == --sort && "$word" == none ]]; then unsorted=1; fi
      pending=""
      continue
    fi
    # Go accepts single-dash spellings of local flags.
    if [[ "$word" == -[!-]* && " $options $switches " == *" -${word%%=*} "* ]]; then
      word="-$word"
    fi
    # A local sort selects the listing form of inbox, which has no children.
    if [[ "$route" == inbox ]]; then
      case "${word%%=*}" in --sort|--sort-order) inbox_list=1 ;; esac
    fi
    # Suppress incompatible modes and non-repeatable option names.
    # A pending option can still receive value suggestions.
    option="${word%%=*}"
    # Do not mark the option whose separate value is under the cursor.
    if (( i+1 == end )) && [[ "$word" != *=* && " $options " == *" $option "* ]]; then
      pending="$word"
      continue
    fi
    if [[ " $options $switches " == *" $option "* && "$option" == --* ]]; then
      if [[ " $switches " == *" $option "* ]]; then
        selected="${selected// $option / }"
        case "$word" in *=false|*=False|*=FALSE|*=f|*=F|*=0) continue ;; esac
      fi
      # A supplied empty option still blocks duplicate flags. Some
      # selectors, however, only conflict when their value is nonempty.
      value="${tokens[i+1]}"
      if [[ "$word" == *=* ]]; then value="${word#*=}"; fi
      case "$route:$option" in
        "task list:--filter"|"task list:--preset"|"project move:--to-workspace"|"project move:--visibility"|\
        "reminder add:--before"|"reminder add:--at"|"reminder update:--before"|"reminder update:--at")
          if [[ "$value" == *[![:space:]]* ]]; then selected+="$option "; fi ;;
        "task list:--project"|"task list:--section"|"task list:--parent"|"task list:--label"|"task list:--id")
          if [[ -n "$value" ]]; then selected+="$option "; fi ;;
        *) selected+="$option " ;;
      esac
    fi
    if [[ -n "$globals" ]]; then
      case "$word" in
        -h|--help|-h=1|--help=1|-h=t|--help=t|-h=T|--help=T|-h=true|--help=true|-h=True|--help=True|-h=TRUE|--help=TRUE) help_flag=1 ;;
        -h=*|--help=*) help_flag=0 ;;
      esac
    fi
    case "$word" in
      --ids-only) ids_only=1 ;;
      --task-output-version|--task-output-version=*) versioned=1 ;;
      --dry-run|-n) dry_run=1 ;;
      --force|-f) force=1 ;;
      --no-input) no_input=1 ;;
    esac
    case "$word" in
      --sort=none) unsorted=1 ;;
      --sort-order|--sort-order=*) direction=1 ;;
      --dry-run|-n) blocked+=" --task-output-version" ;;
      --plain|--ids-only) blocked+=" --task-output-version --json --ndjson --plain --ids-only" ;;
      --json|--ndjson) blocked+=" --json --ndjson --plain --ids-only" ;;
      --task-output-version|--task-output-version=*) blocked+=" --plain --ids-only --dry-run -n" ;;
      --verbose|-v) blocked+=" --quiet -q" ;;
      --quiet|-q) blocked+=" --verbose -v" ;;
    esac
    case "$option" in
      --profile|--config|--base-url|--progress-jsonl) blocked+=" $option" ;;
      --context-project|--context-label) ;;
      --label)
        case "$route" in "task list"|upcoming) blocked+=" --label" ;; esac ;;
      *) if [[ " $options " == *" $option "* ]]; then blocked+=" $option"; fi ;;
    esac
    case "$word" in
      --*=*) continue ;;
      --)
        # Before a subcommand only global parsing ends. At a leaf the
        # remaining words are literal operands.
        if [[ -z "$children" ]]; then
          # Only the first positional operand has static suggestions.
          if (( i+1 < end )); then return 0; fi
          literal=1
          break
        elif [[ -z "$globals" ]]; then
          return 0
        fi
        globals="" global_values=""
        continue
        ;;
      -?*)
        # Progress output defaults to stderr if the next token is an option.
        if [[ "$word" == --progress-jsonl ]]; then
          if (( i+1 == end )) && [[ -z "$cur" ]]; then flags_only=1; continue; fi
          if [[ "${tokens[i+1]}" == -* ]]; then continue; fi
        fi
        if [[ " $options $global_values " == *" $word "* ]]; then pending="$word"; fi
        continue
        ;;
    esac
    if [[ -n "$children" ]]; then
      if [[ "$word" == help && "$route" != "agent schedule" ]]; then
        help_topic=1
        # ID eligibility is checked before group-local help dispatch.
        case "$route" in
          ""|inbox|task|project|section|label|comment|filter|workspace|reminder|notification) ids_help=1 ;;
        esac
        continue
      fi
      case "$route $word" in
        "task show"|"project show") word=view ;;
        "project create") word=add ;;
        *" ls") word=list ;;
        *" rm"|*" del") word=delete ;;
      esac
      route="${route:+$route }$word"
    else
      operands=1
      if [[ "$route" == view ]]; then view_url="$word"; fi
    fi
  done

  # Local selectors that exclude each other. A positional argument can
  # occupy the same slot as an explicit selector.
  local -a exclusive=("")
  local conflict="" group
  case "$route" in
    "agent run"|"agent schedule print") exclusive=("--instruction --plan") ;;
    "notification read") exclusive=("--id --all") ;;
    "notification list") exclusive=("--read --unread") ;;
    "project move") exclusive=("--to-personal --to-workspace" "--to-personal --visibility") ;;
    "reminder add"|"reminder update") exclusive=("--at --before") ;;
    "stats vacation") exclusive=("--on --off") ;;
    "label update"|"filter update") exclusive=("--favorite --unfavorite") ;;
    "auth login") exclusive=("--oauth --oauth-device --token-stdin" "--token-stdin --read-only") ;;
    "task complete") exclusive=("--id --filter") ;;
    "task move")
      exclusive=("--id --filter" "--parent --project" "--parent --section"
                 "--clear-parent --project --parent" "--clear-parent --section --parent"
                 "--clear-section --project --parent" "--clear-section --section --parent") ;;
    "task reschedule") exclusive=("--due-date --due-datetime --due-local-datetime") ;;
    "task add"|"inbox add") exclusive=("--due --due-date --due-datetime") ;;
    "task update")
      exclusive=("--due --due-date --due-datetime --clear-due" "--clear-due --due-lang"
                 "--clear-description --description" "--clear-labels --label"
                 "--clear-deadline --deadline" "--clear-assignee --assignee") ;;
    "task list")
      # PlanList selects completed history first, then an explicit
      # filter, then a preset. Hide selectors that would be ignored.
      if [[ "$selected" == *" --completed "* ]]; then
        conflict+=" --preset --label --id --all-projects"
      else
        exclusive=("--filter --preset" "--filter --all-projects" "--preset --all-projects")
        # History options only take effect with --completed.
        case "$selected" in
          *" --preset "*|*" --label "*|*" --id "*|*" --all-projects "*)
            conflict+=" --completed --completed-by --since --until" ;;
          *" --completed-by "*|*" --since "*|*" --until "*)
            conflict+=" --preset --label --id --all-projects" ;;
        esac
        for option in --project --section --parent --label --id; do
          exclusive+=("--filter $option" "--preset $option" "--all-projects $option")
        done
      fi ;;
  esac
  local IFS=' '
  for group in "${exclusive[@]}"; do
    for option in $group; do
      if [[ "$selected" == *" $option "* ]]; then
        for word in $group; do
          if [[ "$word" != "$option" ]]; then conflict+=" $word"; fi
        done
      fi
    done
  done
  if (( operands )); then
    case "$route" in
      "agent apply") conflict+=" --plan" ;;
      "agent run") conflict+=" --plan --instruction" ;;
      add|"task add"|"inbox add") conflict+=" --content" ;;
      "reminder list"|"reminder add") conflict+=" --task" ;;
      "task complete"|"task move") conflict+=" --id --filter" ;;
      "notification read") conflict+=" --id --all" ;;
      "task view"|"task update"|"task reschedule"|"task reopen"|"task delete"|"filter update"|"filter delete"|\
      "project move"|"project view"|"project browse"|"project collaborators"|"reminder update"|"reminder delete"|\
      "notification view"|"notification accept"|"notification reject"|"notification unread") conflict+=" --id" ;;
    esac
  fi
  blocked+="$conflict"

  # Apply task output eligibility to both the flag and its values.
  if [[ -n "$globals" && "$blocked " != *" --task-output-version "* ]]; then
    case "$route" in
      view)
        # Match task-producing Todoist links without fetching the URL.
        local base="${view_url#"${view_url%%[![:space:]]*}"}"
        base="${base%"${base##*[![:space:]]}"}"
        base="${base%%[?#]*}"
        base="${base%\\}"
        # Keep nocasematch and BASH_REMATCH private to this URL check.
        if (( ! operands )) || (
          # Decode each percent-encoded byte once, as net/url does for Path.
          local rest="${base#*://}" host path decoded="" hex byte
          host="${base%%://*}://${rest%%/*}"
          path="${base#"$host"}"
          while [[ "$path" == *%* ]]; do
            decoded+="${path%%[%]*}"
            path="${path#*%}"
            hex="${path:0:2}"
            [[ "$hex" == [[:xdigit:]][[:xdigit:]] && "$hex" != 00 ]] || exit 1
            printf -v byte '%b' "\\x$hex"
            decoded+="$byte"
            path="${path:2}"
          done
          path="$decoded$path"
          while [[ "$path" == /* ]]; do path="${path#/}"; done
          [[ "$path" == app/* ]] || exit 1
          local resource="${path#app/}"
          local todoist_host='^https?://(www[.])?app[.]todoist[.]com(:[0-9]+)?$'
          while [[ "$resource" == */ ]]; do resource="${resource%/}"; done
          case "$resource" in
            inbox|today|upcoming|completed) ;;
            *)
              shopt -s nocasematch
              [[ "$resource" =~ ^[[:space:]]*(task|filter|label)[[:space:]]*/[[:space:]]*[^/[:space:]] ]] || exit 1 ;;
          esac
          shopt -s nocasematch
          [[ "$host" =~ $todoist_host ]]
        ); then globals+=" --task-output-version"; fi ;;
      ""|help|today|upcoming|completed|add|inbox|"inbox add"|task|filter|"filter show"|"task list"|"task view"|"task add"|"task update"|"task reschedule")
        globals+=" --task-output-version" ;;
    esac
  fi

  # Preserve the flag prefix only if Readline replaces the entire word.
  local prefix=""
  if (( ! literal )) && [[ -z "$pending" && "$cur" == -*=* ]]; then
    pending="${cur%%=*}"
    cur="${cur#*=}"
    if [[ "$COMP_WORDBREAKS" != *"="* ]]; then prefix="$pending="; fi
    if [[ "$pending" == -[!-]* && " $options $switches " == *" -$pending "* ]]; then
      pending="-$pending"
    fi
  fi

  local candidates=""
  if [[ -n "$pending" ]]; then
    if [[ "$blocked " == *" $pending "* ]]; then return 0; fi
    [[ " $options $switches $global_values " == *" $pending "* ]] || return 0
    case "$pending" in
      --task-output-version) if [[ " $globals " == *" --task-output-version "* ]]; then candidates="1 2"; fi ;;
      --scope) candidates="local global" ;;
      --credential-store) candidates="native file" ;;
      --path)
        if [[ "$route" == "skill "* ]]; then
          # Search using the full directory, but Readline replaces only
          # the fragment after the last word break.
          local tail="$cur" kept="" quote="${cur:0:1}" tick=$'\x60'
          if [[ "$quote" == "'" || "$quote" == '"' ]]; then
            # Readline supplies the enclosing quotes and replaces their contents.
            cur="${cur:1}"
            prefix=""
          else
            if [[ "$COMP_WORDBREAKS" == *":"* ]]; then tail="${tail##*:}"; fi
            if [[ "$COMP_WORDBREAKS" == *"="* ]]; then tail="${tail##*=}"; fi
            # Readline replaces the @ itself, unlike : and =.
            if [[ "$COMP_WORDBREAKS" == *"@"* && "$tail" == *@* ]]; then tail="@${tail##*@}"; fi
            kept="${cur%"$tail"}"
            if [[ -n "$kept" ]]; then prefix=""; fi
          fi
          # Bash leaves a tilde literal after --path= or inside quotes.
          if [[ "$cur" == \~/* && -n "$HOME" && -z "$kept" ]]; then
            cur="${HOME%/}/${cur:2}"
          elif [[ "$cur" == \~[!/]*/* ]]; then
            # Bash resolves ~user only at the start of an unquoted word.
            if [[ "$quote" != "~" || "${tokens[end]}" == -*=* ]]; then return 0; fi
          elif [[ "$cur" != /* ]]; then
            # Readline cannot replace a relative prefix before a word break.
            if [[ -n "$kept" ]]; then return 0; fi
            cur="${PWD%/}/${cur#./}"
          fi
          if [[ "/$cur/" == */../* ]]; then return 0; fi
          while IFS= read -r word; do
            if [[ "$quote" == "'" || "$quote" == '"' ]]; then
              local escaped="" char j slash="\\"
              for ((j=0; j<${#word}; j++)); do
                char="${word:j:1}"
                if [[ "$quote" == "'" && "$char" == "'" ]]; then
                  escaped+="'\\''"
                else
                  if [[ "$quote" == '"' ]]; then
                    case "$char" in '"'|'$'|"$slash"|"$tick") escaped+="$slash" ;; esac
                  fi
                  escaped+="$char"
                fi
              done
              word="$escaped"
            else
              word="${word#"$kept"}"
              if [[ -n "$word" ]]; then printf -v word '%q' "$word"; fi
              # Bash 5.2 escapes the leading ~ with %q, disabling ~user expansion.
              if [[ "$cur" == \~[!/]*/* && -z "$kept" && "$word" == '\~'* ]]; then
                word="${word:1}"
              fi
            fi
            COMPREPLY+=("$prefix$word")
          done < <(compgen -d -- "$cur")
        fi
        return 0 ;;
      --reference) candidates="true false" ;;
      --sort)
        candidates="due deadline priority added updated completed content order"
        if (( ! direction )); then candidates+=" none"; fi ;;
      --sort-order) if (( ! unsorted )); then candidates="asc desc"; fi ;;
      --completed-by) candidates="completion due" ;;
      --priority)
        candidates="1 2 3 4"
        if [[ "$route" != "inbox add" ]]; then candidates+=" p1 p2 p3 p4"; fi ;;
      --duration-unit) candidates="minute day" ;;
      --preset) candidates="today overdue next7" ;;
      --visibility) candidates="restricted team public" ;;
      --type) if [[ "$route" == activity ]]; then candidates="task comment project"; fi ;;
      --time-format) candidates="12 12h 24 24h" ;;
      --date-format) candidates="us mm-dd-yyyy mdy intl dd-mm-yyyy dmy" ;;
      --start-day|--next-week) candidates="monday tuesday wednesday thursday friday saturday sunday mon tue wed thu fri sat sun" ;;
      --theme) candidates="todoist dark moonstone tangerine kale blueberry lavender raspberry" ;;
      --reminder-push|--reminder-desktop|--reminder-email|--completed-sound-desktop|--completed-sound-mobile)
        candidates="true on yes 1 false off no 0" ;;
      --on-error) candidates="fail continue" ;;
      --name)
        if [[ "$route" == schema ]]; then
          candidates="task_write_ack task_unchanged task_partial_edit task_batch task_expanded_view task_expanded_view_v2 task_write_result task_write_result_v2 task_write_record task_write_record_v2 skill_result skill_list review_report authorization auth_status profile_list profile_current profile_use profile_remove doctor ids_only task_item task_list task_item_ndjson task_item_v2 task_list_v2 error plan plan_preview planner_request"
        fi ;;
    esac
  else
    if (( ! operands )); then
      case "$route" in
        "skill "*) children="` + completionSkillTargets + `" ;;
        "completion install"|"completion uninstall") children="bash zsh fish powershell pwsh" ;;
      esac
    fi
    if (( literal )); then
      switches="" options="" globals=""
    elif [[ -z "$globals" ]]; then
      # After a routing delimiter only locally handled flags remain.
      case "$route" in
        "agent schedule print") switches+=" --help -h --force --dry-run" ;;
        "skill"|"skill "*|"task reopen"|"project archive"|"project unarchive"|"project delete"|"comment delete"|"section delete"|"label delete") ;;
        "auth status"|"auth logout"|"auth repair"|"profile "*|"settings view"|"settings themes"|"filter list"|"workspace list"|"view")
          switches+=" --help -h" ;;
        *) if [[ -n "$route" && -n "$children$options$switches" ]]; then switches+=" --help -h"; fi ;;
      esac
    else
      # Keep restricted global switches aligned with command eligibility.
      if [[ "$route" != review ]]; then globals+=" --no-input"; fi
      case "$route" in
        review) globals+=" --dry-run -n" ;;
        skill|"skill "*) ;;
        completion|"completion install"|"completion uninstall") globals+=" --force -f" ;;
        *) globals+=" --dry-run -n --force -f" ;;
      esac
      case "$route" in
        ""|help|today|upcoming|completed|activity|inbox|task|project|section|label|comment|filter|workspace|reminder|notification|\
        "task list"|"project list"|"section list"|"label list"|"comment list"|"filter list"|"workspace list"|"reminder list"|"notification list"|"project collaborators"|"filter show")
          globals+=" --ids-only" ;;
        *) if (( ids_help || help_flag )); then globals+=" --ids-only"; fi ;;
      esac
    fi
    if [[ -z "$route" ]] && (( help_topic || help_flag )); then children+=" examples"; fi
    if (( flags_only )); then children=""; fi
    candidates="$children $switches $options $globals"
  fi
  # Readline supplies the surrounding quotes for static candidates.
  case "${cur:0:1}" in "'"|'"') cur="${cur:1}"; prefix="" ;; esac
  # Only static, space-separated words are candidates. Never evaluate input.
  for word in $candidates; do
    if (( ! help_flag )) && [[ -z "$pending" && "$word" != -* ]]; then
      # Leading globals constrain the commands that can follow them.
      local next="${route:+$route }$word"
      if (( ids_only && ! ids_help )); then
        case "$next" in
          help|today|upcoming|completed|activity|inbox|task|project|section|label|comment|filter|workspace|reminder|notification|\
          "task list"|"task ls"|"project list"|"project ls"|"project collaborators"|"section list"|"section ls"|\
          "label list"|"label ls"|"comment list"|"comment ls"|"filter list"|"filter ls"|"filter show"|\
          "workspace list"|"workspace ls"|"reminder list"|"reminder ls"|"notification list"|"notification ls") ;;
          *) continue ;;
        esac
      fi
    fi
    if (( ! help_flag && ! help_topic )) && [[ -z "$pending" && "$word" != -* ]]; then
      if (( versioned )); then
        case "$next" in
          help|today|upcoming|completed|add|inbox|"inbox add"|view|task|filter|"filter show"|"task list"|"task ls"|"task view"|"task show"|"task add"|"task update"|"task reschedule") ;;
          *) continue ;;
        esac
      fi
      case "$next" in
        skill|"skill "*) if (( dry_run || force )); then continue; fi ;;
        review) if (( force || no_input )); then continue; fi ;;
        "completion install"|"completion uninstall") if (( dry_run )); then continue; fi ;;
      esac
    fi
    if [[ "$blocked " == *" $word "* ]]; then continue; fi
    if (( unsorted )) && [[ "$word" == --sort-order ]]; then continue; fi
    if [[ "$word" == "$cur"* ]]; then COMPREPLY+=("$prefix$word"); fi
  done
  return 0
}
complete -F _todoist todoist
`

const zshDecodeResource = `  local rest=${url%%[?#]*} host='' scheme='' resource='' hex='' byte=''
  if [[ $rest == *://* ]]; then
    scheme=${rest%%://*}
    rest=${rest#*:}
  fi
  host=${rest#//}
  host=${host%%/*}
  rest=${rest#"//$host"}
  host=${host##*@}
  while [[ $rest == *%* ]]; do
    resource+=${rest%%[%]*}
    rest=${rest#*%}
    hex=${rest[1,2]}
    if [[ $hex != [[:xdigit:]][[:xdigit:]] || $hex == 00 ]]; then rest=''; resource=''; break; fi
    printf -v byte '%b' "\\x$hex"
    resource+=$byte
    rest=${rest[3,-1]}
  done
  resource+=$rest
`

const zshCheckReferences = `  invalid_reference=0
  # Names may span several words. Only explicit editing IDs disallow spaces.
  for flag selection in "${todoist_references[@]}"; do
    local expected_entity=${leaf%% *}
    if [[ $expected_entity == reminder ]]; then expected_entity=task; fi
    normalized=${selection#"${selection%%[![:space:]]*}"}
    normalized=${normalized#[iI][dD]:}
    normalized=${normalized#"${normalized%%[![:space:]]*}"}
    normalized=${normalized%"${normalized##*[![:space:]]}"}
    if [[ $normalized == *://* ]]; then
      local url=$normalized
` + zshDecodeResource + `          local entity_url_host=${host#www.}
      local entity_url_domain='^app[.]todoist[.]com(:[0-9]*)?$'
      local entity_url_path='^/+app/([^/]+)/([^/]+)'
      if [[ ( ${scheme:l} == http || ${scheme:l} == https ) && ${entity_url_host:l} =~ $entity_url_domain && $resource =~ $entity_url_path ]]; then
        local entity_kind=${match[1]:l} segment=$match[2]
        entity_kind=${entity_kind#"${entity_kind%%[![:space:]]*}"}
        entity_kind=${entity_kind%"${entity_kind##*[![:space:]]}"}
        segment=${segment#"${segment%%[![:space:]]*}"}
        segment=${segment%"${segment##*[![:space:]]}"}
        if [[ -n $segment ]]; then
          case $entity_kind in
            project|label|filter|task)
              if [[ $entity_kind != "$expected_entity" ]]; then invalid_reference=1; break; fi
              normalized=$segment
              if [[ $segment != *- ]]; then normalized=${segment##*-}; fi ;;
          esac
        fi
      fi
    fi
    if [[ -z $normalized || ( $flag != positional && $normalized == *[[:space:][:cntrl:]]* &&
          ( $flag == --parent || $leaf == 'task view' || $leaf == 'task update' ||
            $leaf == 'task complete' || $leaf == 'task move' || $leaf == 'task reschedule' ) ) ]]; then
      invalid_reference=1
      break
    fi
  done
`

const zshValidateOption = `      invalid_source=0
      if [[ $flag == --auto-reminder || $flag == --context-completed || ( $leaf == 'stats goals' && ( $flag == --daily || $flag == --weekly ) ) ]]; then
        normalized=${selection#"${selection%%[![:space:]]*}"}
        normalized=${normalized%"${normalized##*[![:space:]]}"}
        if [[ $flag == --context-completed && -n $selection ]]; then
          normalized=${normalized%[dD]}
          if [[ -z $normalized ]]; then invalid_source=1; fi
        fi
        if [[ -n $normalized ]]; then
          magnitude=${normalized#[+-]}
          magnitude=${magnitude#"${magnitude%%[!0]*}"}
          bound=$int64_bounds[dec]
          if ! [[ $normalized =~ $decimal_integer ]] || [[ $normalized == -* && -n $magnitude ]] ||
             (( $#magnitude > $#bound )) || { (( $#magnitude == $#bound )) && [[ ! $magnitude < $bound ]]; }; then
            invalid_source=1
          fi
        fi
      fi
      case $flag in
        --limit|--offset|--order|--duration|--days|--truncate-width|--plan-version)
          if ! [[ $selection =~ $flag_integer ]]; then invalid_source=1; else
            # Compare magnitudes as strings to avoid shell arithmetic on
            # editor input. Task order uses int32, other flags use int.
            magnitude=${selection#[+-]}
            magnitude=${magnitude//_/}
            magnitude=${magnitude:l}
            case $magnitude in
              0x*) radix=hex; magnitude=${magnitude#0x} ;;
              0b*) radix=bin; magnitude=${magnitude#0b} ;;
              0*) radix=oct; magnitude=${magnitude#0o} ;;
              *) radix=dec ;;
            esac
            bound=$int64_bounds[$radix]
            if [[ $flag == --order && $leaf == 'task '* ]]; then bound=$int32_bounds[$radix]; fi
            magnitude=${magnitude#"${magnitude%%[!0]*}"}
            if (( $#magnitude > $#bound )) ||
               { (( $#magnitude == $#bound )) && [[ $magnitude > $bound || ( $magnitude == $bound && $selection != -* ) ]]; } ||
               [[ $flag == --duration && ( -z $magnitude || $selection == -* ) ]] ||
               [[ $flag == --days && -n $magnitude && $selection == -* ]]; then
              invalid_source=1
            fi
          fi ;;
      esac
      if [[ $flag == --on-error ]]; then
        allowed=(${=domains[$flag]})
        if (( ! ${allowed[(Ie)$selection]} )); then invalid_source=1; fi
      fi
      if [[ $leaf == 'agent schedule print' && $flag == --plan && $selection == - ]]; then invalid_source=1; fi
      if [[ ( $flag == --plan || $flag == --instruction || $flag == --confirm ) && $selection != *[^[:space:]]* ]]; then invalid_source=1; fi
      if [[ $leaf == 'agent schedule print' && $flag == --weekly ]]; then
        weekly_parts=(${=selection:l})
        case $weekly_parts[1] in
          sun|sunday|mon|monday|tue|tues|tuesday|wed|weds|wednesday|thu|thur|thurs|thursday|fri|friday|sat|saturday) ;;
          *) invalid_source=1 ;;
        esac
        if (( $#weekly_parts != 2 )) || ! [[ $weekly_parts[2] =~ $weekly_time ]]; then invalid_source=1; fi
      fi
`

const zshQuickAddInputs = `normalized=${selection#"${selection%%[![:space:]]*}"}
normalized=${normalized%"${normalized##*[![:space:]]}"}
if [[ -n $selection && -z $normalized ]]; then
  case $flag in
    --project|--section|--label|--due) block_strict=1 ;;
  esac
fi
case $flag in
  --project)
    if [[ $normalized == '#'* ]]; then block_strict=1; fi
    if [[ ${normalized:l} == id:* || ( -n $normalized && $normalized != *[^0-9]* ) ]]; then need_strict=1; fi ;;
  --label) if [[ $normalized == '@'* ]]; then block_strict=1; fi ;;
  --due) if [[ ${normalized:l} == due:* ]]; then block_strict=1; fi ;;
esac
`

const zshSelectorExclusions = `case $leaf in
  'task add'|'task update')
    # Match quickAddTokenKind without evaluating task text.
    natural_title=''
    natural_kinds=()
    title_words=0
    for token in ${=task_text}; do
      case $token in
        '#'?*) kind=project ;;
        '@'?*) kind=label ;;
        [pP][1-4]) kind=priority ;;
        [dD][uU][eE]:?*) kind=due ;;
        *) natural_title+="${natural_title:+ }$token"; (( ++title_words )); continue ;;
      esac
      if [[ $kind != label ]] && (( ${natural_kinds[(Ie)$kind]} )); then block_natural=1; fi
      natural_kinds+=("$kind")
      groups+=("--natural --$kind")
      case $kind in
        due) groups+=('--natural --due-date' '--natural --due-datetime' '--natural --clear-due') ;;
        label) groups+=('--natural --clear-labels') ;;
      esac
    done
    effective_title=$task_text
    if (( use_natural )); then effective_title=$natural_title; fi
    if [[ $natural_title == '* * '* ]] && (( has_reference )); then block_natural=1; fi
    if [[ $effective_title == '* * '* || ( $effective_title == '* '* && ${effective_title#'* '} != *[^[:space:]]* ) ]]; then
      block_reference=1
    fi
    if (( $#natural_kinds && ! title_words )); then block_natural=1; fi ;;
  'comment add'|'comment list') groups+=('--task --project') ;;
  'reminder add'|'reminder update') if (( ! $#blank_selectors )); then groups+=('--before --at'); fi ;;
  'project move')
    for flag in --to-workspace --visibility; do
      if (( ! ${blank_selectors[(Ie)$flag]} )); then groups+=("--to-personal $flag"); fi
    done ;;
  'task list')
    for flag in --project --section --parent --label --id; do
      if (( ${blank_selectors[(Ie)$flag]} )); then continue; fi
      if (( ! ${blank_selectors[(I)--preset]} )); then groups+=("--preset $flag"); fi
      if (( ! completed_mode && ! ${blank_selectors[(I)--filter]} )); then groups+=("--filter $flag"); fi
    done
    groups+=('--completed --preset' '--completed --label' '--completed --id') ;;
esac
`

const zshFlagOnlyRoutes = `      today|completed|activity|review|schema|doctor|planner|'auth '*|'profile list'|'profile current'|'agent planner'|'agent examples'|'agent status'|'agent schedule print'|\
      'task list'|'workspace list'|'notification list'|'filter list'|'filter add'|'settings '*|'stats '*|'section '*|'comment '*|'label '*|\
      'project list'|'project add'|'project update'|'project archive'|'project unarchive'|'project delete'`

const zshCompletion = `#compdef todoist
# Resolve the command path before asking _arguments for matches. Each
# command word occupies one positional slot even with interspersed globals.
local -a specs switches valued later_switches child_names
local route='' children='' word flag action repeatable
local -i i slot=1 globals=1 topic=0 versioned=0 supports_version=0
local -a leading
local -i help_flag=0 ids_help=0
# For mid-line option edits, present the rest of the invocation to the
# parser first. Keep a value with its flag and never move past a delimiter.
# Only the completion context changes, not the editor buffer.
local -a value_names=(` + completionValueFlags + `)
local option_name
local -i separate_value=0 original_slot=$CURRENT before_command=0 has_export=0 plan_writes=0
# A plan export can overwrite a file even in preview mode. Check both
# sides of the cursor, including options beyond a routing delimiter.
local -i has_instruction=0 plan_count=0 has_confirm=0 has_force=0 no_input=0 progress_file=0
local -i editing_directory=0 editing_script_dir=0 blocked_write=0 command_words=0 editing_preview=0 preview=0 scanning_globals=1 editing_root=0
local scanned_route='' selected_shell=''
local -i editing_shell=0 editing_agent_group=0
local skill_destination='' raw_destination=''
local destination output_mode='' verbosity=''
local -a global_targets
local MATCH MBEGIN MEND
local -a match mbegin mend
local decimal_integer='^[+-]?[0-9]+$'
local option_number magnitude bound radix
local -A int32_bounds=(bin 10000000000000000000000000000000 oct 20000000000 dec 2147483648 hex 80000000)
local -A int64_bounds=(bin 1000000000000000000000000000000000000000000000000000000000000000
                       oct 1000000000000000000000 dec 9223372036854775808 hex 8000000000000000)
# Only a plain final -- requests the option menu. Protect a lone dash,
# quoted delimiters and delimiters with literal arguments to their right.
word=${(Q)words[CURRENT]}
if [[ $word == - || ( $word == -- && ( $words[CURRENT] != -- || $CURRENT -lt $#words ) ) ]]; then return 1; fi
local -A subcommands=(
  'auth' '` + completionWordsAuth + `'
  'profile' '` + completionWordsProfile + `'
  'task' '` + completionWordsTask + `'
  'filter' '` + completionWordsFilter + `'
  'project' '` + completionWordsProject + `'
  'workspace' '` + completionWordsWorkspace + `'
  'section' '` + completionWordsSection + `'
  'label' '` + completionWordsLabel + `'
  'comment' '` + completionWordsComment + `'
  'reminder' '` + completionWordsReminder + `'
  'notification' '` + completionWordsNotification + `'
  'stats' '` + completionWordsStats + `'
  'settings' '` + completionWordsSettings + `'
  'agent' '` + completionWordsAgent + `'
  'agent schedule' '` + completionWordsAgentSchedule + `'
  'skill' '` + completionWordsSkill + `'
  'completion' '` + completionWordsCompletion + `'
  'inbox' '` + completionWordsInbox + `'
)
local -a read_paths write_paths supplied_paths
local explicit_script='' resolved_plan=''
# Only exported variables reach the CLI. Explicit shell arguments can
# still refer to local variables, so expand those separately below.
local input_path config_file="$HOME/.config/todoist/config.json"
if [[ ${(t)XDG_CONFIG_HOME} == *export* && -n $XDG_CONFIG_HOME ]]; then config_file="$XDG_CONFIG_HOME/todoist/config.json"; fi
if [[ ${(t)TODOIST_CONFIG} == *export* && -n $TODOIST_CONFIG ]]; then config_file=$TODOIST_CONFIG; fi
# Option arity is unknown until after shell expansion. Check every
# word independently, including apparent values that can supply flags.
local scalar_word='^"([^"$]|\$([a-zA-Z_][a-zA-Z_0-9]*|\{[a-zA-Z_][a-zA-Z_0-9]*\}))*"$'
local -i quoted_scalar=0 opaque_argument=0
for (( i=2; i<=$#words; ++i )); do
  (( i != CURRENT )) || continue
  word=$words[i]
  if [[ $word == -*=* && ${word%%=*} != *[^a-zA-Z0-9-]* ]]; then word=${word#*=}; fi
  if [[ $word == "'"*"'" && ${word[2,-2]} != *"'"* ]]; then continue; fi
  if [[ $word == '"'*'"' && ${word[2,-2]} != *'"'* && $word != *'$'* && $word != *$'\x60'* ]]; then continue; fi
  # Simple path prefixes are resolved explicitly in the path scan.
  case ${(Q)word} in
    '$PWD/'*|'${PWD}/'*|'$HOME/'*|'${HOME}/'*) word=${word#*/} ;;
  esac
  # Defer quoted parameters until normal routing has consumed globals.
  if [[ $word != *$'\x60'* && $word != *'\'* && $word =~ $scalar_word ]]; then
    quoted_scalar=1
    # A standalone parameter may expand to a global path option.
    if [[ $words[i] != --filter=* && $words[i-1] != --filter ]]; then opaque_argument=1; fi
    continue
  fi
  # Outside quotes a backslash consumes exactly one character. Strip
  # pairs together so a doubled backslash leaves the next glob active.
  if [[ $word != *"'"* && $word != *'"'* ]]; then word=${word//\\?/}; fi
  case $word in
    *'$'*|*$'\x60'*|*'*'*|*'?'*|*'['*|*'{'*|*'('*|*'<'*) return 1 ;;
  esac
done
for (( i=2; i<=$#words; ++i )); do
  word=${(Q)words[i]}
  if (( i == CURRENT && scanning_globals )) && [[ ${word:l} == --dr* && --dry-run == "${word:l}"* ]]; then
    editing_preview=1
  fi
  # Record overrides before moving words across the cursor. A later
  # --help=false must never turn a suggested help request into a write.
  if (( i > CURRENT )); then
    case $word in
      -?*=true|-?*=True|-?*=TRUE|-?*=1|-?*=t|-?*=T|-?*=false|-?*=False|-?*=FALSE|-?*=0|-?*=f|-?*=F)
        flag=${word%%=*}
        if [[ $flag != --* ]]; then flag="-$flag"; fi
        case $flag in
          --help|--h) later_switches+=(--help -h) ;;
          --dry-run|--n) later_switches+=(--dry-run -n) ;;
          --force|--f) later_switches+=(--force -f) ;;
          *) later_switches+=("$flag") ;;
        esac ;;
    esac
  fi
  # Global parsing spans command words but stops at the first delimiter.
  # The loop below skips option arguments, including flag-shaped values.
  if (( scanning_globals && i != CURRENT )); then
    flag=${word%%=*}
    case $flag in
      --timeout|--task-output-version)
        if [[ $word == *=* ]]; then option_number=${word#*=}
        elif (( i+1 == CURRENT )); then option_number=''
        else option_number=${(Q)words[i+1]}; fi
        if [[ $word == *=* ]] || (( i+1 != CURRENT )); then
          if [[ $flag == --timeout ]]; then
            [[ $option_number =~ $decimal_integer ]] || return 1
            magnitude=${option_number#[+-]}
            magnitude=${magnitude#"${magnitude%%[!0]*}"}
            bound=9223372036854775807
            if [[ $option_number == -* ]]; then bound=9223372036854775808; fi
            if (( $#magnitude > 19 )) || { (( $#magnitude == 19 )) && [[ $magnitude > $bound ]]; }; then return 1; fi
          else
            [[ $option_number == 1 || $option_number == 2 ]] || return 1
            versioned=1
          fi
        fi ;;
      -h|--help)
        case $word in
          -h|--help|*=true|*=True|*=TRUE|*=1|*=t|*=T) help_flag=1 ;;
          *=false|*=False|*=FALSE|*=0|*=f|*=F) help_flag=0 ;;
          *) return 1 ;;
        esac ;;
      --profile|--config|--base-url|--progress-jsonl)
        if (( ${global_targets[(Ie)$flag]} )); then return 1; fi
        global_targets+=("$flag") ;;
      --json|--plain|--ndjson|--ids-only)
        if [[ -n $output_mode && $output_mode != "$flag" ]]; then return 1; fi
        output_mode=$flag ;;
      -q|--quiet) if [[ $verbosity == verbose ]]; then return 1; fi; verbosity=quiet ;;
      -v|--verbose) if [[ $verbosity == quiet ]]; then return 1; fi; verbosity=verbose ;;
    esac
  fi
  case $word in
    --instruction|-instruction|--instruction=*|-instruction=*) has_instruction=1 ;;
    --confirm|-confirm|--confirm=*|-confirm=*) has_confirm=1 ;;
    --no-input) if (( scanning_globals )); then no_input=1; fi ;;
    --force|-f) if (( scanning_globals )); then has_force=1; fi ;;
    --plan|-plan|--plan=*|-plan=*) (( ++plan_count )) ;;
  esac
  # Collect paths in the argument scan so values that look like flags
  # and literal operands cannot create spurious collisions.
  destination=''
  case $word in
    --progress-jsonl)
      if [[ ${(Q)words[i+1]} != -* ]]; then destination=${(Q)words[i+1]}; fi ;;
    --plan|-plan|--policy|-policy|--config|--out|-out|--path|-path) destination=${(Q)words[i+1]} ;;
    --plan=*|-plan=*|--policy=*|-policy=*|--config=*|--out=*|-out=*|--path=*|-path=*|--progress-jsonl=*) destination=${word#*=} ;;
  esac
  if [[ $destination == - ]]; then
    case ${word%%=*} in
      --plan|-plan|--out|-out|--progress-jsonl) destination='' ;;
    esac
  fi
  if [[ -n $destination ]]; then
    if [[ $word == *=* ]]; then raw_destination=${words[i]#*=}
    else raw_destination=$words[i+1]; fi
    supplied_paths+=("$destination")
    # Use original quoting and the caller's options to distinguish
    # literal paths from home-directory and variable expansions.
    case $raw_destination in
      '~/'*)
        if [[ $word != *=* || $_comp_caller_options[magicequalsubst] == on ]]; then
          destination="$HOME/${destination#*/}"
        fi ;;
      '$'*|'"$'*)
        case $destination in
          '$TODOIST_CONFIG'|'${TODOIST_CONFIG}') [[ -n $TODOIST_CONFIG ]] || return 1; destination=$TODOIST_CONFIG ;;
          '$XDG_DATA_HOME/'*|'${XDG_DATA_HOME}/'*) [[ -n $XDG_DATA_HOME ]] || return 1; destination="$XDG_DATA_HOME/${destination#*/}" ;;
          '$XDG_CONFIG_HOME/'*|'${XDG_CONFIG_HOME}/'*) [[ -n $XDG_CONFIG_HOME ]] || return 1; destination="$XDG_CONFIG_HOME/${destination#*/}" ;;
          '$PWD/'*|'${PWD}/'*) destination="$PWD/${destination#*/}" ;;
          '$HOME/'*|'${HOME}/'*) destination="$HOME/${destination#*/}" ;;
          *) blocked_write=1 ;;
        esac ;;
      *'$'*) blocked_write=1 ;;
    esac
    editing_directory=0
    if [[ -d $destination ]] && { (( i == CURRENT )) || { [[ $word != *=* ]] && (( i+1 == CURRENT )); }; }; then
      editing_directory=1
    fi
    case ${word%%=*} in
      --config) config_file=$destination ;;
      --path|-path)
        if [[ $scanned_route == 'skill list' || $scanned_route == 'skill list '* ]]; then
          read_paths+=("$destination")
        else
          editing_script_dir=$editing_directory; explicit_script=$destination; write_paths+=("$destination"); plan_writes=1
        fi ;;
      --out|-out)
        if (( ! editing_directory )) && [[ -e $destination || -L $destination ]]; then blocked_write=1; fi
        write_paths+=("$destination"); plan_writes=1 ;;
      --plan|-plan) resolved_plan=$destination; read_paths+=("$destination") ;;
      --policy|-policy) read_paths+=("$destination") ;;
      --progress-jsonl) write_paths+=("$destination"); plan_writes=1 progress_file=1 ;;
    esac
  fi
  case $word in
    --)
      # Match delimiterPrecedesSubcommand. After a leaf the remainder
      # is literal, even for one-word commands such as add.
      (( scanning_globals )) || break
      if (( editing_root )) && [[ ${(Q)words[i+1]} == -* ]]; then break; fi
      # The only nested group is agent schedule. Its name can still
      # be incomplete when the delimiter introduces the print command.
      if (( editing_agent_group )) && [[ ${(Q)words[i+1]} == print ]]; then
        scanned_route='agent schedule'
      fi
      if (( ! editing_root )) && [[ -n $scanned_route && $scanned_route != help && -z ${subcommands[${scanned_route#help }]} ]]; then break; fi
      scanning_globals=0 ;;
    --dry-run|-n) if (( scanning_globals )); then preview=1; fi ;;
    --path|-path|--path=*|-path=*)
      skill_destination=$destination
      if [[ $word != *=* ]]; then (( ++i )); fi ;;
    --out|-out|--out=*|-out=*)
      if [[ $word == *=* ]]; then destination=${word#*=}
      else (( ++i )); destination=${(Q)words[i]}; fi
      if [[ -n $destination && $destination != - ]]; then has_export=1; fi ;;
    --profile|--config|--base-url|--timeout|--task-output-version) (( ++i )) ;;
    --progress-jsonl)
      # Preserve the implicit destination before another option moves or
      # disappears from the parser's copy of the command line.
      if (( scanning_globals && i != CURRENT )); then
        if [[ ${(Q)words[i+1]} == -* ]]; then words[i]='--progress-jsonl=-'
        else (( ++i )); fi
      fi ;;
    -?*)
      option_name=${word#-}
      option_name=${option_name#-}
      if (( ${value_names[(Ie)$option_name]} )); then (( ++i )); fi ;;
    *) if (( i == CURRENT && ! command_words )); then editing_root=1; fi
       if (( i == CURRENT )) && [[ $scanned_route == agent ]]; then editing_agent_group=1; fi
       if (( command_words == 2 )); then
         if (( i == CURRENT )); then editing_shell=1; else selected_shell=${word:l}; fi
       fi
       if (( command_words <= 2 )); then
         # Preserve an empty command slot when editing before a subcommand.
         if (( command_words )); then scanned_route+=' '; fi
         scanned_route+=$word
       fi
       (( ++command_words )) ;;
  esac
done
# Uninstall without a shell can touch all default completion locations.
# Check them before the command or shell has been fully typed.
local first_word=${scanned_route%% *}
local -i shell_operation=0 block_shell=0
local -a candidate_scripts unsafe_shells script_names=(zsh fish bash powershell)
if [[ $first_word == completion || ( $editing_root == 1 &&
      ( $first_word == install || $first_word == uninstall || $scanned_route == *' install' ||
        $scanned_route == *' uninstall' || $scanned_route == *' install '* || $scanned_route == *' uninstall '* ) ) ]]; then
  shell_operation=1
fi
case $scanned_route in
  'completion '[zfbp]*) shell_operation=0 ;;
esac
if (( shell_operation && ! editing_script_dir )) && [[ -n $explicit_script && ( -e $explicit_script || -L $explicit_script ) ]]; then
  # The editor cannot establish ownership of an arbitrary existing path.
  if (( editing_root )); then block_shell=1; else blocked_write=1; fi
fi
if (( shell_operation )) && [[ -z $skill_destination ]]; then
  local data_home="$HOME/.local/share"
  if [[ ${(t)XDG_DATA_HOME} == *export* && -n $XDG_DATA_HOME ]]; then data_home=$XDG_DATA_HOME; fi
  local -a default_scripts=("$HOME/.zfunc/_todoist" "$HOME/.config/fish/completions/todoist.fish"
                "$data_home/bash-completion/completions/todoist" "$data_home/todoist/completions/todoist.ps1")
  case $selected_shell in
    zsh) default_scripts=("$default_scripts[1]") ;;
    fish) default_scripts=("$default_scripts[2]") ;;
    bash) default_scripts=("$default_scripts[3]") ;;
    powershell|pwsh) default_scripts=("$default_scripts[4]") ;;
  esac
  if (( editing_shell )) && [[ $first_word == completion ]]; then
    candidate_scripts=("${default_scripts[@]}")
  else
    for destination in "${default_scripts[@]}"; do
      if [[ -e $destination && ! -f $destination ]]; then blocked_write=1; fi
    done
    write_paths+=("${default_scripts[@]}")
  fi
  plan_writes=1
fi
# Include implicit CLI state next to the resolved configuration. No
# configuration or credentials need to be loaded during completion.
local -i agent_state=0 explicit_count=$#write_paths
local operation=${scanned_route#* }
operation=${operation%% *}
if [[ $first_word == agent || $editing_root == 1 ]]; then
  case $operation in
    plan) agent_state=1 ;;
    run|apply) if (( ! preview && (!editing_preview || has_export) )); then agent_state=2; fi ;;
    status|examples|schedule|planner) ;;
    *) if [[ $first_word == agent && $preview == 0 ]]; then agent_state=2; fi ;;
  esac
fi
# A substitution is one outer token. Its internal redirects cannot
# be checked against the active command by the top-level scan.
local -a prefix_tokens=("${(@z)LBUFFER}")
case $prefix_tokens[-1] in
  *'$('*|*'<'\(*|*'>'\(*|*'='\(*|*$'\x60'*) return 1 ;;
esac
# Redirects are absent from words. Tokenize the editor buffer without
# expanding paths. Logging starts before stdin is read, even in preview.
local -i redirected_output=0 redirected_stdin=0 unknown_input=0 cli_writes=$explicit_count
# Review reads interactively even in preview mode.
local prefix_token script_shell
local -i token_index=0 command_start=1
for prefix_token in "${prefix_tokens[@]}"; do
  (( ++token_index ))
  case $prefix_token in
    '|'|'|&') redirected_stdin=1 command_start=$(( token_index+1 )) ;;
    '||'|'&&'|';'|'&') redirected_stdin=0 command_start=$(( token_index+1 )) ;;
  esac
done
local -a buffer_tokens=("${(@z)BUFFER}")
local redirect_token redirect_target
for (( i=command_start; i<=$#buffer_tokens; ++i )); do
  redirect_token=$buffer_tokens[i]
  redirect_target=$buffer_tokens[i+1]
  case $redirect_token in
    '|'|'|&'|'||'|'&&'|';'|'&') break ;;
    '<'*|[0-9]'<'*)
      if [[ $redirect_token == '<'* || $redirect_token == '0<'* ]] && [[ $redirect_target != /dev/tty ]]; then
        redirected_stdin=1
      fi
      case $redirect_target in
        ''|*'$'*|*'~'*|*'*'*|*'?'*|*'['*|*'{'*|*'('*|*$'\x60'*) unknown_input=1 ;;
        *) read_paths+=("${(Q)redirect_target}") ;;
      esac
      (( progress_file )) || continue ;;
    '>'*|'&>'*|[0-9]'>'*)
      # Duplicating a descriptor alone does not open a file.
      if [[ $redirect_token == '>&' || $redirect_token == [0-9]'>&' ]] &&
         [[ $redirect_target == [0-9] || $redirect_target == - ]]; then continue; fi
      [[ $redirect_target != /dev/null ]] || continue
      redirected_output=1
      # Shell truncation precedes even help and dry-run dispatch. Treat
      # the destination as an explicit write alongside CLI outputs.
      case $redirect_target in
        '"${fpath[1]}/_todoist"')
          [[ -n $fpath[1] ]] || return 1
          destination="$fpath[1]/_todoist" ;;
        '~/'*)
          destination="$HOME/${(Q)redirect_target#*/}"
          case $destination in
            *'$'*|*$'\x60'*|*'*'*|*'?'*|*'['*|*'{'*|*'('*) return 1 ;;
          esac ;;
        ''|*'$'*|*$'\x60'*|*'*'*|*'?'*|*'['*|*'{'*|*'('*|'~'*|'='*) return 1 ;;
        *) destination=${(Q)redirect_target} ;;
      esac
      # The shell opens truncating targets before dispatch. Only
      # recognize existing scripts at documented generation paths.
      if [[ -f $destination && $redirect_token != *'>>'* ]]; then
        # Only the plain generation form emits a script on stdout.
        [[ $words[2] == completion && $CURRENT == 3 && $#words == 3 && -z $script_shell ]] || return 1
        case $redirect_token in
          '>'|'1>'|'>|'|'1>|'|'>!'|'1>!') ;;
          *) return 1 ;;
        esac
        case $destination in
          "$fpath[1]/_todoist"|"$HOME/.zfunc/_todoist") script_shell=zsh ;;
          "$HOME/.config/fish/completions/todoist.fish") script_shell=fish ;;
          "$HOME/.local/share/todoist/completions/todoist.ps1") script_shell=powershell ;;
          /usr/local/etc/bash_completion.d/todoist) script_shell=bash ;;
          *) return 1 ;;
        esac
      fi
      write_paths+=("$destination")
      (( ++explicit_count ))
      plan_writes=1
      (( progress_file || ${global_targets[(Ie)--progress-jsonl]} )) || continue ;;
    *) continue ;;
  esac
  progress_file=1 blocked_write=1
done
if (( (unknown_input || opaque_argument) && redirected_output )); then return 1; fi
# Confirmed reviews persist both the applied plan and replay journal.
# When the root is still being completed, keep unrelated commands usable.
local -i review_candidate=0 block_review=$redirected_stdin
if (( ! preview && ! editing_preview && ! agent_state )); then
  if [[ $first_word == review ]]; then
    agent_state=2
  elif (( editing_root && ! shell_operation )); then
    agent_state=2 review_candidate=1
  fi
fi
if (( plan_writes || agent_state )); then
  # The completion environment does not inherit command-scoped assignments.
  # Decline ambiguous writes instead of evaluating expressions in the buffer.
  local invocation_prefix=${LBUFFER%todoist *}
  # A previous command may have changed directories or the environment.
  case $invocation_prefix in
    *'&'*|*';'*|*'|'*|*$'\n'*) blocked_write=1 ;;
  esac
  if [[ $invocation_prefix == *TODOIST_CONFIG=* || $invocation_prefix == *XDG_CONFIG_HOME=* || $invocation_prefix == *HOME=* ]]; then blocked_write=1; fi
  for input_path in "${supplied_paths[@]}"; do
    case $input_path in
      '$TODOIST_CONFIG'|'${TODOIST_CONFIG}') continue ;;
      '$XDG_DATA_HOME/'*|'${XDG_DATA_HOME}/'*|'$XDG_CONFIG_HOME/'*|'${XDG_CONFIG_HOME}/'*|\
      '$PWD/'*|'${PWD}/'*|'$HOME/'*|'${HOME}/'*|'~/'*) input_path="/${input_path#*/}" ;;
    esac
    case $input_path in
      *'$'*|*$'\x60'*|*'*'*|*'?'*|*'['*|*'{'*|*'('*|*'<'*|'~'*|'='*) blocked_write=1 ;;
    esac
  done
  # If only a potential review writes state, ambiguity must not
  # suppress unrelated root commands such as today.
  if (( review_candidate && ! plan_writes && blocked_write )); then
    block_review=1 blocked_write=0
  fi
  if (( redirected_output && blocked_write )); then return 1; fi
  read_paths+=("$PWD/.todoist.json" "$config_file")
  local state_dir=${config_file:h:A}
  if (( agent_state )); then
    # Planning persists the last plan even without an export. Applying
    # actions can also write the replay journal.
    write_paths+=("$state_dir/last_plan.json")
  else
    read_paths+=("$state_dir/last_plan.json")
  fi
  if (( agent_state == 2 )); then write_paths+=("$state_dir/agent_replay.json")
  else read_paths+=("$state_dir/agent_replay.json"); fi
  for word in credentials.json .credential-transaction.json .credentials.lock .todoist-config.lock agent_policy.json; do
    read_paths+=("$state_dir/$word")
  done
fi
# Each write must be distinct from all inputs and earlier writes.
# Candidate shells are alternatives, so a collision only rules out
# the affected shell. Shell-less uninstall still checks all writes.
local -i write_index=0 script_index=0 unsafe_path=0
local -a single_link
for destination in "${write_paths[@]}" "${candidate_scripts[@]}"; do
  (( ++write_index ))
  script_index=$(( write_index - $#write_paths ))
  unsafe_path=0
  if [[ -L $destination ]]; then unsafe_path=1
  elif [[ -f $destination || ( $script_index -gt 0 && -e $destination ) ]]; then
    single_link=("$destination"(N.l1))
    if (( ! $#single_link )); then unsafe_path=1; fi
  fi
  if (( script_index > 0 || ( write_index <= explicit_count && (plan_writes || agent_state) ) )); then
    if [[ ${destination:t:l} == .todoist.json && ${destination:h} -ef $PWD ]]; then unsafe_path=1; fi
    if [[ ${destination:h:A} == "$state_dir" || ${destination:h} -ef $state_dir ]]; then
      case ${destination:t:l} in
        "${config_file:t:l}"|credentials.json|.credential-transaction.json|.credentials.lock|.todoist-config.lock|agent_policy.json|last_plan.json|agent_replay.json) unsafe_path=1 ;;
      esac
    fi
  fi
  for input_path in "${read_paths[@]}"; do
    if [[ ${input_path:a} == "${destination:a}" || $input_path -ef $destination ||
          ( ${input_path:t} == "${destination:t}" && ${input_path:h} -ef ${destination:h} ) ]]; then unsafe_path=1; fi
    # Two future outputs cannot be compared by inode. Decline ambiguous
    # spellings on macOS, where case-insensitive volumes are common.
    if [[ $OSTYPE == darwin* && ! -e $input_path && ! -e $destination &&
          ( ${input_path:a:l} == "${destination:a:l}" ||
            ( ${input_path:t:l} == "${destination:t:l}" && ${input_path:h} -ef ${destination:h} ) ) ]]; then unsafe_path=1; fi
  done
  if (( script_index > 0 )); then
    if (( unsafe_path )); then
      unsafe_shells+=("$script_names[script_index]")
      if (( script_index == 4 )); then unsafe_shells+=(pwsh); fi
    fi
    continue
  fi
  if (( unsafe_path )); then
    if (( redirected_output && write_index > cli_writes && write_index <= explicit_count )); then return 1; fi
    if (( review_candidate && write_index > explicit_count )); then block_review=1
    else blocked_write=1; fi
  fi
  read_paths+=("$destination")
done
if (( CURRENT > 1 )); then
  local -i start=$CURRENT stop=$CURRENT
  for (( i=2; i<CURRENT; ++i )); do
    word=${(Q)words[i]}
    option_name=${word#-}
    option_name=${option_name#-}
    if [[ $word == --profile || $word == --timeout || $word == --config ||
          $word == --base-url || $word == --task-output-version ||
          ( $word == --progress-jsonl && $words[i+1] != -* ) ]] ||
       { [[ $word == -?* ]] && (( ${value_names[(Ie)$option_name]} )); }; then
      if (( i+1 == CURRENT )); then start=$i; fi
      (( ++i ))
    fi
  done
  word=${(Q)words[CURRENT]}
  # A flag-shaped value is still a value even if another operand
  # makes its selector unavailable for further completion.
  if (( start < CURRENT )) && [[ $word == -* ]]; then return 1; fi
  # Never append '=' to a complete option with a separate value.
  if (( CURRENT < $#words && start == CURRENT )) && [[ $word == -?* && $word != *=* ]]; then
    option_name=${word#-}
    option_name=${option_name#-}
    if (( ${value_names[(Ie)$option_name]} )); then return 1; fi
    case $word in
      --profile|--config|--base-url|--timeout|--task-output-version|--progress-jsonl|--reference) return 1 ;;
    esac
    separate_value=1
  fi
  if (( CURRENT < $#words )) && { [[ $word == -* ]] || (( start < CURRENT )); }; then
    while (( stop < $#words )); do
      word=${(Q)words[stop+1]}
      [[ $word != -- ]] || break
      (( ++stop ))
      if [[ $word == -?* ]] && (( stop < $#words )); then
        option_name=${word#-}
        option_name=${option_name#-}
        case $word in
          --profile|--config|--base-url|--timeout|--task-output-version) (( ++stop )) ;;
          *) if (( ${value_names[(Ie)$option_name]} )); then (( ++stop )); fi ;;
        esac
      fi
    done
    if (( stop > CURRENT )); then
      local -a editing=("${(@)words[start,CURRENT]}")
      words[start,stop]=("${(@)words[CURRENT+1,stop]}" "${editing[@]}")
      CURRENT=$stop
    fi
  fi
fi
# Match the literal arguments seen by Go without evaluating expansions.
# Leave the cursor word intact for Zsh's own quoting and insertion logic.
for (( i=2; i<CURRENT; ++i )); do
  words[i]=${(Q)words[i]}
done
local -i routed_boundary=0
for (( i=2; ; ++i )); do
  if [[ -z $route ]]; then children='` + completionWordsRoot + `'
  else children=${subcommands[$route]}; fi
  # Before a group delimiter a global option still belongs to the leaf
  # named on the right. Pull only command words across the boundary.
  if (( i == CURRENT && globals && CURRENT+2 <= $#words )) &&
      [[ -n $children && ${(Q)words[CURRENT]} == -* && ${(Q)words[CURRENT+1]} == -- ]]; then
    word=${(Q)words[CURRENT+2]}
    child_names=(${=children})
    if (( ${child_names[(Ie)$word]} )); then
      routed_boundary=1
      words[CURRENT,CURRENT+2]=("$word" "$words[CURRENT]" --)
      (( ++CURRENT ))
    fi
  fi
  (( i < CURRENT )) && [[ -n $children ]] || break
  word=$words[i]
  if (( ! globals )) && [[ $word == -* && $word != -- && $route != inbox ]]; then continue; fi
  case $word in
    --)
      # A delimiter before a command only ends global parsing.
      (( globals )) || return 1
      globals=0
      shift i words
      words=(todoist "${words[@]}")
      (( original_slot -= i - 1, CURRENT -= i - 1 ))
      slot=1 i=1
      continue ;;
    --task-output-version=*) versioned=1; continue ;;
    --ids-only|--force|-f|--dry-run|-n|--no-input)
      case $word in
        -f) word=--force ;;
        -n) word=--dry-run ;;
      esac
      leading+=("$word")
      continue ;;
    --profile|--config|--base-url|--timeout|--task-output-version)
      if [[ $word == --task-output-version ]]; then versioned=1; fi
      (( ++i ))
      continue ;;
    --progress-jsonl)
      (( globals )) || continue
      if [[ $words[i+1] != -* ]]; then (( ++i )); fi
      continue ;;
    -sort|-sort=*|-sort-order|-sort-order=*|--sort|--sort=*|--sort-order|--sort-order=*)
      if [[ $route == inbox ]]; then children=''; break; fi
      continue ;;
    -*) continue ;;
    help)
      (( slot <= 2 )) || return 1
      case $route in
        ''|inbox|task|project|section|label|comment|filter|workspace|reminder|notification) ids_help=1 ;;
      esac
      topic=1
      (( ++slot ))
      continue ;;
  esac
  case "$route $word" in
    'task show'|'project show') word=view ;;
    'project create') word=add ;;
    *' ls') word=list ;;
    *' rm'|*' del') word=delete ;;
  esac
  if (( i >= original_slot )); then before_command=1; fi
  route="${route:+$route }$word"
  (( ++slot ))
done

local -a read_routes=(today upcoming completed activity view inbox schema help doctor stats
  'auth status' 'profile list' 'profile current' 'settings view' 'settings themes'
  'agent examples' 'agent status' 'agent schedule' 'agent schedule print' 'skill list' 'project browse'
  'completion bash' 'completion zsh' 'completion fish' 'completion powershell' 'completion pwsh'
  'task list' 'task ls' 'task view' 'task show'
  'project list' 'project ls' 'project view' 'project show' 'project collaborators'
  'section list' 'section ls' 'label list' 'label ls' 'comment list' 'comment ls'
  'filter list' 'filter ls' 'filter show' 'workspace list' 'workspace ls'
  'reminder list' 'reminder ls' 'notification list' 'notification ls' 'notification view')
# Keep groups that lead to an eligible read-only command.
if (( quoted_scalar )); then read_routes+=("${(@)read_routes%% *}"); fi
if (( quoted_scalar )) && [[ -z $children ]] && (( ! ${read_routes[(Ie)$route]} )); then return 1; fi
# The first delimiter belonged to the group. Its leaf still parses
# flags up to a second delimiter. Include them in selector validation.
if (( routed_boundary )) && [[ -z $children ]]; then
  stop=$(( CURRENT+1 ))
  while (( stop < $#words )); do
    word=${(Q)words[stop+1]}
    [[ $word != -- ]] || break
    (( ++stop ))
    option_name=${word#-}
    option_name=${option_name#-}
    if [[ $word == -?* ]] && (( stop < $#words && ${value_names[(Ie)$option_name]} )); then (( ++stop )); fi
  done
  if (( stop > CURRENT+1 )); then
    words[CURRENT,stop]=("${(@Q)words[CURRENT+2,stop]}" "$words[CURRENT]")
    CURRENT=$(( stop-1 ))
  fi
fi

# Mid-line edits must respect modes to the right of the cursor too.
# Skip values belonging to global options and local write operations.
local following=''
local -a tail_args tail_flags tail_values before_flags literal_words
local -i before_count=0 first_local=-1 second_boundary=-1 missing_value=0
local -i following_count=0
local -i trailing_boundary=0 literal_tail=0
local -i trailing_globals=$globals
for (( i=CURRENT+1; i<=$#words; ++i )); do
  word=${(Q)words[i]}
  if (( trailing_boundary )) && { (( ! globals || second_boundary >= 0 )) || [[ -z $children ]]; }; then
    tail_args+=("$word")
    (( ++following_count ))
    if (( following_count == 1 )); then following=$word; fi
    continue
  fi
  if [[ $word == -- ]]; then
    if (( trailing_boundary )); then
      second_boundary=$following_count
    elif (( i < $#words )); then
      literal_tail=i+1
      literal_words=("${(@Q)words[literal_tail,-1]}")
      before_count=$following_count
      before_flags=("${tail_flags[@]}")
    fi
    trailing_boundary=1 trailing_globals=0
    continue
  fi
  if [[ $word != -?* ]]; then
    tail_args+=("$word")
    (( ++following_count ))
    if (( following_count == 1 )); then following=$word; fi
    continue
  fi
  # Retain command-local names for validating a partially typed route.
  flag=${word%%=*}
  if (( trailing_globals )); then
    case $word in
      --profile|--config|--base-url|--timeout|--task-output-version)
        (( i < $#words )) || return 1
        flag='' ;;
      --profile=*|--config=*|--base-url=*|--timeout=*|--task-output-version=*|--progress-jsonl|--progress-jsonl=*|--help|-h|--help=*|-h=*|--version|--quiet|-q|--quiet-json|--verbose|-v|--accessible|--json|--plain|--ndjson|--no-color|--fuzzy|--no-fuzzy|--no-input|--force|-f|--dry-run|-n|--ids-only) flag='' ;;
    esac
  fi
  if [[ -n $flag ]]; then
    if [[ $flag != --* && $flag != -h ]]; then flag="-$flag"; fi
    if (( first_local < 0 )); then first_local=$following_count; fi
    tail_flags+=("$flag")
    if [[ $word == *=* ]]; then tail_values+=("${word#*=}")
    elif (( ${value_names[(Ie)${flag#--}]} )); then
      if (( i == $#words )); then missing_value=$#tail_flags; fi
      tail_values+=("${(Q)words[i+1]}")
    else tail_values+=(true); fi
  fi
  option_name=${word#-}
  option_name=${option_name#-}
  if (( ${value_names[(Ie)$option_name]} )); then
    (( ++i ))
    continue
  fi
  (( trailing_globals )) || continue
  case $word in
    --profile|--config|--base-url|--timeout) (( ++i )) ;;
    --progress-jsonl) if [[ ${(Q)words[i+1]} != -* ]]; then (( ++i )); fi ;;
    --task-output-version) versioned=1; (( ++i )) ;;
    --task-output-version=*) versioned=1 ;;
    -n|--dry-run) leading+=(--dry-run) ;;
    -f|--force) leading+=(--force) ;;
    --ids-only|--no-input) leading+=("$word") ;;
  esac
done
# The dispatcher recognizes help in the second positional slot before
# validating task output. A preceding local flag occupies that slot.
if [[ -z $route && $following == help ]] && (( slot == 1 && first_local != 0 )); then topic=1; fi
local -i dry_run=${leading[(I)--dry-run]} local_write=0
case $route in
  planner|'agent planner'|'agent plan'|'profile use'|'profile remove'|'auth login'|'auth logout'|'auth migrate'|'auth repair') local_write=1 ;;
esac
if (( has_force || no_input )); then block_review=1; fi
# A genuine help request exits before the command touches any files.
local -i editing_help=0
if (( globals )) && [[ ${PREFIX:l} == --he* && --help == "${PREFIX:l}"* ]] && (( ! ${later_switches[(I)--help]} )); then editing_help=1; fi
if (( help_flag || topic || editing_help )); then blocked_write=0 block_shell=0 block_review=0; unsafe_shells=(); fi
if (( block_review )) && [[ $route == review ]]; then return 1; fi
# Local writes and agent plan exports can happen before a preview.
# Do not complete even global options that change the target or confirm it.
if (( (preview || dry_run) && ! help_flag && ! topic && ! editing_help )); then
  if (( local_write )); then return 1; fi
  case $route in
    'agent run') if (( has_export )); then return 1; fi ;;
    'completion install'|'completion uninstall'|'skill '*) return 1 ;;
  esac
fi
local -i check_view=0
local view_target positive_days='^[[:space:]]*[+]?0*[1-9][0-9]*[[:space:]]*$'
local -a skill_targets=(` + completionSkillTargets + `)
local -A skill_directories=(` + completionSkillDirectories + `)
if [[ -n $skill_destination ]]; then
  skill_targets=()
  if [[ $skill_destination == /* && "$skill_destination/" != */../* ]]; then
    # Match the lexical suffix only. Installation validates the filesystem.
    local clean_destination=${skill_destination:a}
    for word in "${(@k)skill_directories}"; do
      if [[ $clean_destination == */"$word"/skills/todoist-cli ]]; then skill_targets+=("$skill_directories[$word]"); fi
    done
  fi
fi
local -a operands shells=(bash zsh fish powershell pwsh)
for word in "${unsafe_shells[@]}"; do shells=("${(@)shells:#$word}"); done
local operand_name=target
if (( topic || help_flag )) && [[ -z $route ]]; then children+=' examples'; fi
# Global progress logging opens its destination before dispatch, even
# for operations that only inspect state.
if (( blocked_write )) && { (( progress_file )) || [[ $route != agent && $route != completion ]]; }; then return 1; fi
if [[ -n $children ]]; then
  local -a choices eligible
  choices=(${=children})
  if [[ -n $script_shell ]]; then
    # Global options such as help would replace the installed script
    # with non-script output. Offer only the matching generator.
    [[ $route == completion ]] && (( ! blocked_write )) || return 1
    choices=("$script_shell")
    if [[ $script_shell == powershell ]]; then choices+=(pwsh); fi
    compadd -- "${choices[@]}"
    return
  fi
  if (( blocked_write )); then
    # Keep read-only siblings available even when a write is ambiguous.
    if [[ $route == completion ]]; then
      choices=("${(@)choices:#install}")
      choices=("${(@)choices:#uninstall}")
    else
      for word in plan apply run; do choices=("${(@)choices:#$word}"); done
    fi
  fi
  if (( block_review )); then choices=("${(@)choices:#review}"); fi
  if (( block_shell )); then choices=(${choices:#completion}); fi
  if (( ! help_flag )); then
    # Intersect the generated inventory with the selected output mode.
    if (( ! ids_help && ${leading[(I)--ids-only]} )); then
      case $route in
        '')
          eligible=(help today upcoming completed activity)
          case $following in
            ''|help) eligible+=(inbox task project section label comment filter workspace reminder notification) ;;
            list|ls) eligible+=(task project section label comment filter workspace reminder notification) ;;
            collaborators) eligible+=(project) ;;
            show) eligible+=(filter) ;;
          esac ;;
        project) eligible=(list ls collaborators) ;;
        filter) eligible=(list ls show) ;;
        task|section|label|comment|workspace|reminder|notification) eligible=(list ls) ;;
        *) eligible=() ;;
      esac
      choices=("${(@)choices:*eligible}")
    fi
  fi
  if (( ! topic && ! help_flag )); then
    if (( versioned )); then
      case $route in
        '')
          eligible=(help today upcoming completed add view)
          case $following in
            ''|help) eligible+=(task filter inbox) ;;
            show) eligible+=(task filter) ;;
            add) eligible+=(task inbox) ;;
            list|ls|view|update|reschedule) eligible+=(task) ;;
          esac ;;
        task) eligible=(list ls add view show update reschedule) ;;
        filter) eligible=(show) ;;
        inbox) eligible=(add) ;;
        *) eligible=() ;;
      esac
      # The user may still add JSON output, but an explicit incompatible
      # mode already rules out every versioned task result.
      if (( dry_run )) || [[ $output_mode == --plain || $output_mode == --ids-only ]]; then
        eligible=(help)
      fi
      choices=("${(@)choices:*eligible}")
    fi
    local -i force=${leading[(I)--force]}
    if (( dry_run || force )); then
      case $route in
        '') choices=(${choices:#skill}) ;;
        skill) choices=() ;;
      esac
    fi
    if (( dry_run )); then
      # Dry-run does not protect local credentials or planner settings.
      case $route in
        completion) choices=(${choices:#install}); choices=(${choices:#uninstall}) ;;
        auth) choices=(${choices:#login}); choices=(${choices:#logout}); choices=(${choices:#migrate}); choices=(${choices:#repair}) ;;
        profile) choices=(${choices:#use}); choices=(${choices:#remove}) ;;
        ''|agent)
          choices=(${choices:#planner})
          if [[ $route == agent ]]; then choices=(${choices:#plan}); fi
          if (( has_export )); then choices=(${choices:#run}); choices=(${choices:#agent}); fi
          case $following in
            login|logout|migrate|repair) choices=(${choices:#auth}) ;;
            use|remove) choices=(${choices:#profile}) ;;
            plan|planner) choices=(${choices:#agent}) ;;
            install|uninstall) choices=(${choices:#completion}) ;;
          esac ;;
      esac
    fi
    if [[ -z $route ]] && (( force || ${leading[(I)--no-input]} )); then choices=(${choices:#review}); fi
  fi
else
  case $route in
    'skill '*) operands=("${skill_targets[@]}") ;;
    'completion install'|'completion uninstall') operand_name=shell; operands=("${shells[@]}") ;;
  esac
fi

if (( globals )); then
  local config_action='_files'
  if (( plan_writes || agent_state || redirected_output )); then config_action='_path_files -/'; fi
  specs+=(--help -h --version --quiet -q --quiet-json --verbose -v --accessible
          --json --plain --ndjson --no-color --fuzzy --no-fuzzy
          '--timeout=:timeout:' "--config=:configuration:$config_action" '--profile=:profile:'
          '--base-url=:URL:' '--progress-jsonl=::progress log:_path_files -/')
  [[ $route == review ]] || specs+=(--no-input)
  case $route in
    review) specs+=(--dry-run -n) ;;
    skill|'skill '*) ;;
    completion|'completion install'|'completion uninstall') specs+=(--force -f) ;;
    *)
      specs+=(--force -f)
      # A command beyond a routing delimiter may still perform local writes.
      if (( ! local_write )) && ! [[ $trailing_boundary == 1 && -n $children ]]; then
        specs+=(--dry-run -n)
      fi ;;
  esac
  case $route in
    ''|today|upcoming|completed|activity|inbox|task|project|section|label|comment|filter|workspace|reminder|notification|\
    'task list'|'project list'|'project collaborators'|'section list'|'label list'|'comment list'|'filter list'|\
    'filter show'|'workspace list'|'reminder list'|'notification list')
      specs+=('--ids-only[One raw ID per line]') ;;
  esac
  case $route in
    ''|today|upcoming|completed|add|inbox|'inbox add'|view|task|filter|'filter show'|\
    'task list'|'task view'|'task add'|'task update'|'task reschedule')
      supports_version=1 ;;
  esac
  # Even restricted flags already present must be recognized by
  # _arguments so they do not consume positional slots on help routes.
  for flag in "${leading[@]}"; do
    if [[ $flag == --ids-only ]]; then
      (( ${specs[(I)--ids-only*]} )) || specs+=(--ids-only)
    else
      (( ${specs[(I)$flag]} )) || specs+=("$flag")
    fi
  done
  if (( supports_version || versioned )); then
    specs+=('--task-output-version=[Task resource output version]:version:(1 2)')
  fi
fi

if (( has_export )) && [[ $route == agent || $route == 'agent run' || -z $route ]]; then
  specs=(${specs:#--dry-run})
  specs=(${specs:#-n})
fi

# Use the same option definitions for the selected command and for each
# candidate when editing a command before existing arguments.
local -A domains=(
  --sort 'due deadline priority added updated completed content order none'
  --sort-order 'asc desc'
  --duration-unit 'minute day'
  --scope 'local global'
  --on-error 'fail continue'
  --visibility 'restricted team public'
  --priority '1 2 3 4 p1 p2 p3 p4'
  --preset 'today overdue next7'
  --name 'task_write_ack task_unchanged task_partial_edit task_batch task_expanded_view task_expanded_view_v2 task_write_result task_write_result_v2 task_write_record task_write_record_v2 skill_result skill_list review_report authorization auth_status profile_list profile_current profile_use profile_remove doctor ids_only task_item task_list task_item_ndjson task_item_v2 task_list_v2 error plan plan_preview planner_request'
  --type 'task comment project'
  --credential-store 'native file'
  --time-format '12 12h 24 24h'
  --date-format 'us mm-dd-yyyy mdy intl dd-mm-yyyy dmy'
  --start-day 'monday tuesday wednesday thursday friday saturday sunday mon tue wed thu fri sat sun'
  --theme 'todoist dark moonstone tangerine kale blueberry lavender raspberry'
  --reminder-push 'true on yes 1 false off no 0'
)
domains[--next-week]=$domains[--start-day]
for flag in --reminder-desktop --reminder-email --completed-sound-desktop --completed-sound-mobile; do
  domains[$flag]=$domains[--reminder-push]
done
# Go integer flags accept signed decimal and base-prefixed spellings.
local flag_integer='^[+-]?([1-9](_?[0-9])*|0(_?[0-7])*|0[oO](_?[0-7])+|0[xX](_?[[:xdigit:]])+|0[bB](_?[01])+)$'
local inbox_priority='^[+]?(0[xXoO]_?)?(0_?)*[1-4]$'
local binary_priority='^[+]?0[bB]_?(0_?)*1(_?[01]|_?0_?0)?$'
local date_part='[0-9]{4}-(0[1-9]|1[0-2])-(0[1-9]|[12][0-9]|3[01])'
local clock_part='T([01][0-9]|2[0-3]):[0-5][0-9]:[0-5][0-9]([.][0-9]{1,9})?'
# Completed queries use Go's time.Parse, which accepts longer fractions
# and a comma separator. Task mutations enforce their own wire format.
local completed_clock='T([01][0-9]|2[0-3]):[0-5][0-9]:[0-5][0-9]([.,][0-9]+)?'
local zone_part='(Z|[+-]([01][0-9]|2[0-3]):[0-5][0-9])'
local pattern
local reminder_part='^([0-9]+)[[:space:]]*(h((our|r)s?)?|m((inute|in)s?)?|s)[[:space:]]*'
local -i minutes seconds amount
local weekly_time='^([+]?0*([0-9]|1[0-9]|2[0-3])|-0+):([+]?0*[0-5]?[0-9]|-0+)$'
local -i invalid_source=0
local -a weekly_parts
local relative_date='^([0-9]+)[[:space:]]+(days?|weeks?)[[:space:]]+ago$'
local -a weekdays=(sunday monday tuesday wednesday thursday friday saturday)
local -i today_day from_day to_day range_day weekday offset
local parsed_date stamp zone
local -i year month day
local -a month_days allowed
local normalized preset
local -a candidates groups repeatable_flags candidate_flags blank_selectors
local -i completed_mode=0
local candidate leaf target group selection
local -a todoist_references
local -i invalid_reference=0
local -i stdin_fields consumed title_words block_natural=0 block_reference=0
local -a natural_kinds
local task_text='' kind token natural_title effective_title
local -i block_strict=0 need_strict=0
local -i use_natural=0 has_reference=0
local -i count
if [[ -n $children ]] && (( ! topic && ! help_flag && (quoted_scalar || following_count || $#tail_flags || literal_tail) )); then
  candidates=("${choices[@]}")
fi
for candidate in "${candidates[@]}" ''; do
  leaf=$route
  switches=()
  valued=()
  count=$following_count
  if [[ -n $candidate ]]; then
    leaf="${route:+$route }$candidate"
    while (( count )) && [[ -n ${subcommands[$leaf]} ]]; do
      word=$tail_args[following_count-count+1]
      if [[ $word == help ]]; then
        if [[ $leaf == *' '* ]]; then choices=(${choices:#$candidate}); continue 2; fi
        break
      fi
      if [[ $leaf == completion ]]; then
        target=${word#"${word%%[![:space:]]*}"}
        target=${target%"${target##*[![:space:]]}"}
        target=${target:l}
        if (( ${shells[(Ie)$target]} )); then word=$target; fi
      fi
      child_names=(${=subcommands[$leaf]})
      if (( ! ${child_names[(Ie)$word]} )); then
        choices=(${choices:#$candidate})
        continue 2
      fi
      leaf+=" $word"
      (( --count ))
    done
    if (( quoted_scalar && ! ${read_routes[(Ie)$leaf]} )); then
      choices=("${(@)choices:#$candidate}")
      continue
    fi
    (( consumed=following_count-count ))
    # Local options cannot precede a subcommand. Only the first
    # delimiter can be consumed by the global parser.
    if (( (first_local >= 0 && first_local < consumed) ||
          (second_boundary >= 0 && second_boundary < consumed) ||
          (! globals && literal_tail && before_count < consumed) )); then
      choices=(${choices:#$candidate})
      continue
    fi
    candidate_flags=("${tail_flags[@]}")
    target=$tail_args[consumed+1]
    # A delimiter before the leaf ends global parsing. After the leaf
    # every remaining word is literal, even if it looks like a flag.
    if (( literal_tail && consumed <= before_count )); then
      candidate_flags=("${before_flags[@]}")
      (( count=before_count-consumed+$#words-literal_tail+1 ))
      if (( consumed == before_count )); then target=${(Q)words[literal_tail]}; fi
    fi
    if (( missing_value && missing_value <= $#candidate_flags )); then
      choices=(${choices:#$candidate})
      continue
    fi
    case $leaf in
      'task show'|'project show') leaf="${leaf% *} view" ;;
      'project create') leaf='project add' ;;
      *' ls') leaf="${leaf% *} list" ;;
      *' rm'|*' del') leaf="${leaf% *} delete" ;;
    esac
  fi
  case $leaf in
    'activity') switches=(--all); valued=(--since --until --type --event --project --by --limit --cursor) ;;
    'add') switches=(--strict); valued=(--content --project --section --label --priority --due) ;;
    'agent apply') valued=(--plan --confirm --planner --policy --on-error --plan-version --context-project --context-label --context-completed) ;;
    'agent plan') valued=(--out --planner --plan-version --context-project --context-label --context-completed) ;;
    'agent planner') switches=(--set); valued=(--cmd) ;;
    'agent run') valued=(--plan --confirm --planner --policy --instruction --out --on-error --plan-version --context-project --context-label --context-completed) ;;
    'agent schedule print') switches=(--cron); valued=(--weekly --policy --planner --instruction --plan --confirm --on-error --plan-version --context-project --context-label --context-completed --bin) ;;
    'auth login') switches=(--token-stdin --print-env --oauth --oauth-device --read-only --no-browser); valued=(--credential-store --client-id --oauth-authorize-url --oauth-token-url --oauth-device-url --oauth-listen --oauth-redirect-uri) ;;
    'auth migrate') valued=(--credential-store) ;;
    'comment add') valued=(--content --task --project) ;;
    'comment delete') valued=(--id) ;;
    'comment list') switches=(--all); valued=(--task --project --cursor --limit) ;;
    'comment update') valued=(--id --content) ;;
    'completed') switches=(--all --all-projects --wide); valued=(--completed-by --since --until --project --section --filter --cursor --limit --sort --sort-order --parent --truncate-width) ;;
    'completion install') valued=(--path) ;;
    'completion uninstall') valued=(--path) ;;
    'doctor') switches=(--strict) ;;
    'filter add') switches=(--favorite); valued=(--name --query --color) ;;
    'filter delete') switches=(--yes); valued=(--id) ;;
    'filter show') valued=(--sort --sort-order) ;;
    'filter update') switches=(--favorite --unfavorite); valued=(--id --name --query --color) ;;
    'inbox add') valued=(--content --description --section --label --priority --due --due-date --due-datetime --due-lang --duration --duration-unit --deadline --assignee) ;;
    'label add') switches=(--favorite); valued=(--name --color --order) ;;
    'label delete') valued=(--id) ;;
    'label list') switches=(--all); valued=(--cursor --limit) ;;
    'label update') switches=(--favorite --unfavorite); valued=(--id --name --color --order) ;;
    'notification accept') valued=(--id) ;;
    'notification list') switches=(--unread --read); valued=(--type --limit --offset) ;;
    'notification read') switches=(--all --yes); valued=(--id) ;;
    'notification reject') valued=(--id) ;;
    'notification unread') valued=(--id) ;;
    'notification view') valued=(--id) ;;
    'planner') switches=(--set); valued=(--cmd) ;;
    'project add') switches=(--favorite); valued=(--name --description --parent --color --view --workspace) ;;
    'project archive') valued=(--id) ;;
    'project browse') valued=(--id) ;;
    'project collaborators') switches=(--all); valued=(--id --cursor --limit) ;;
    'project delete') valued=(--id) ;;
    'project list') switches=(--archived --all); valued=(--cursor --limit) ;;
    'project move') switches=(--to-personal --yes); valued=(--id --to-workspace --visibility) ;;
    'project unarchive') valued=(--id) ;;
    'project update') switches=(--favorite); valued=(--id --name --description --color --view) ;;
    'project view') valued=(--id) ;;
    'reminder add') valued=(--task --before --at) ;;
    'reminder delete') switches=(--yes); valued=(--id) ;;
    'reminder list') valued=(--task) ;;
    'reminder update') valued=(--id --before --at) ;;
    'review') valued=(--filter --out) ;;
    'schema') valued=(--name) ;;
    'section add') valued=(--name --project) ;;
    'section delete') valued=(--id) ;;
    'section list') switches=(--all); valued=(--project --cursor --limit) ;;
    'section update') valued=(--id --name) ;;
    'settings update') valued=(--timezone --time-format --date-format --start-day --theme --auto-reminder --next-week --start-page --reminder-push --reminder-desktop --reminder-email --completed-sound-desktop --completed-sound-mobile) ;;
    'skill install') valued=(--scope --path) ;;
    'skill list') valued=(--scope --path) ;;
    'skill uninstall') switches=('--keep-modified[Retain edited files during uninstall]'); valued=(--scope --path) ;;
    'skill update') switches=('--backup[Back up modified files before update]'); valued=(--scope --path) ;;
    'stats goals') valued=(--daily --weekly) ;;
    'stats vacation') switches=(--on --off) ;;
    'task add') switches=(--quick --natural '--reference=-::reference:(true false)'); valued=(--content --description --project --section --parent --label --priority --due --due-date --due-datetime --due-lang --duration --duration-unit --deadline --assignee --order) ;;
    'task complete') switches=(--yes --forever); valued=(--id --filter) ;;
    'task delete') switches=(--yes); valued=(--id) ;;
    'task list') switches=(--all --all-projects --completed --wide); valued=(--filter --project --section --parent --label --id --cursor --limit --completed-by --since --until --preset --sort --truncate-width --sort-order) ;;
    'task move') switches=(--yes --clear-parent --clear-section); valued=(--id --project --section --parent --filter) ;;
    'task reopen') valued=(--id) ;;
    'task reschedule') valued=(--id --due-date --due-datetime --due-local-datetime) ;;
    'task update') switches=(--natural '--reference=-::reference:(true false)' --clear-due --clear-deadline --clear-labels --clear-assignee --clear-description); valued=(--id --content --description --label --priority --due --due-date --due-datetime --due-lang --duration --duration-unit --deadline --assignee --project --order) ;;
    'task view') switches=(--full --include-children); valued=(--id --sort --sort-order) ;;
    'today') valued=(--sort --sort-order) ;;
    'upcoming') switches=(--wide); valued=(--days --project --label --sort --truncate-width --sort-order) ;;
    inbox) valued=(--sort --sort-order) ;;
  esac
  groups=()
  repeatable_flags=(--context-label --context-project)
  case $leaf in
    'task add'|'task update'|'inbox add'|add) repeatable_flags+=(--label) ;;
  esac
  case $leaf in
    'agent run'|'agent schedule print') groups+=('--instruction --plan') ;;
    'notification read') groups+=('--all --id') ;;
    'notification list') groups+=('--read --unread') ;;
    'stats vacation') groups+=('--on --off') ;;
    'filter update'|'label update') groups+=('--favorite --unfavorite') ;;
    'auth login') groups+=('--oauth --oauth-device --token-stdin' '--token-stdin --read-only') ;;
    'task complete') groups+=('--id --filter') ;;
    'task move')
      groups+=('--id --filter' '--project --parent --clear-parent' '--section --parent --clear-parent'
               '--project --parent --clear-section' '--section --parent --clear-section') ;;
    'task reschedule') groups+=('--due-date --due-datetime --due-local-datetime') ;;
    'task add'|'inbox add') groups+=('--due --due-date --due-datetime') ;;
    'task update')
      groups+=('--due --due-date --due-datetime --clear-due' '--clear-due --due-lang'
               '--clear-description --description' '--clear-labels --label'
               '--clear-deadline --deadline' '--clear-assignee --assignee') ;;
  esac

  [[ -n $candidate ]] || break
  # Validate membership and arity before testing the effective values.
  # Boolean switches use their last occurrence, including explicit false.
  local -a accepted=("${valued[@]}") conflicts=() active=()
  if (( ! globals || (literal_tail && consumed > before_count) )); then
    case $leaf in
      'agent schedule print') accepted+=(--dry-run --force --help -h) ;;
      'skill '*|'task reopen'|'project archive'|'project unarchive'|'project delete'|'comment delete'|'section delete'|'label delete'|'agent examples'|'agent status') ;;
      *) accepted+=(--help -h) ;;
    esac
  fi
  blank_selectors=()
  preset=''
  stdin_fields=0
  task_text=''
  block_natural=0 block_reference=0
  block_strict=0 need_strict=0
  todoist_references=()
  if (( count )); then
    if (( literal_tail && consumed <= before_count )); then
      if (( consumed < before_count )); then task_text="${(j: :)tail_args[consumed+1,before_count]} "; fi
      task_text+="${(j: :)literal_words}"
    else
      task_text="${(j: :)tail_args[consumed+1,-1]}"
    fi
  fi
  if (( count )); then
    case $leaf in
      'task add'|'task list') ;;
      'task '*|'reminder list'|'reminder add'|'project '*|'filter '*)
        todoist_references+=(positional "$task_text")
        task_text='' ;;
    esac
  fi
  if [[ $leaf == 'task add' && $target == - ]] && (( count == 1 )); then stdin_fields=1; fi
  for flag in "${switches[@]}"; do accepted+=("${flag%%[=\[]*}"); done
  for (( i=1; i<=$#candidate_flags; ++i )); do
    flag=$candidate_flags[i]
    selection=$tail_values[i]
    if (( ! ${accepted[(Ie)$flag]} )); then choices=(${choices:#$candidate}); continue 2; fi
    if (( ${valued[(Ie)$flag]} )); then
      if (( ! ${repeatable_flags[(Ie)$flag]} && ${active[(Ie)$flag]} )); then
        choices=(${choices:#$candidate})
        continue 2
      fi
      if [[ $leaf == add ]]; then
` + zshQuickAddInputs + `      fi
      if [[ $flag == --cmd && -z $selection ]]; then choices=("${(@)choices:#$candidate}"); continue 2; fi
      if [[ $flag == --content ]]; then task_text=$selection; fi
      if [[ $selection != *[^[:space:]]* ]]; then
        case "$leaf:$flag" in
          'review:--filter'|'comment add:--content'|'comment update:--content'|'filter add:--name'|'filter add:--query'|\
          'project add:--name'|'label add:--name'|'section add:--name'|'section add:--project'|'section update:--name'|\
          'skill install:--path'|'skill update:--path'|'skill uninstall:--path'|\
          'completion install:--path'|'completion uninstall:--path') choices=(${choices:#$candidate}); continue 2 ;;
          'task add:--label'|'task update:--label')
            if [[ -n $selection ]]; then choices=(${choices:#$candidate}); continue 2; fi ;;
          'task add:--description'|'task update:--description') ;;
          'task add:'*|'task update:'*|'task complete:'*|'task move:'*|'task reschedule:'*|\
          'add:--content'|'inbox add:--content'|'inbox add:--label'|'inbox add:--due'|'inbox add:--due-date'|'inbox add:--due-datetime')
            choices=(${choices:#$candidate})
            continue 2 ;;
        esac
      fi
      if [[ ( $leaf == 'task add' || $leaf == 'task update' ) && $selection == - &&
            ( $flag == --content || $flag == --description ) ]]; then
        if (( ++stdin_fields > 1 )); then choices=(${choices:#$candidate}); continue 2; fi
      fi
      if [[ $leaf == review && $flag == --out && $selection == - ]]; then
        choices=(${choices:#$candidate})
        continue 2
      fi
` + zshValidateOption + `      if (( invalid_source )); then choices=(${choices:#$candidate}); continue 2; fi
      if [[ $flag == --id && $leaf != 'task list' && $selection != *[^[:space:]]* ]]; then
        choices=(${choices:#$candidate})
        continue 2
      fi
      if [[ ( ( $leaf == 'task add' || $leaf == 'task move' ) && $flag == --parent ) ||
            ( $leaf == 'reminder '* && $flag == --task ) ||
            ( $flag == --id && $leaf != 'task list' &&
              ( $leaf == 'task '* || $leaf == 'project '* || $leaf == 'label '* || $leaf == 'filter '* ) ) ]]; then
        todoist_references+=("$flag" "$selection")
      fi
      if [[ ( $leaf == 'reminder '* && ( $flag == --before || $flag == --at || $flag == --id ) ) ||
            ( $leaf == 'notification '* && $flag == --id ) ]]; then
        normalized=${selection#"${selection%%[![:space:]]*}"}
        normalized=${normalized%"${normalized##*[![:space:]]}"}
        if [[ $flag == --id && ${normalized:l} == id: ]]; then choices=(${choices:#$candidate}); continue 2; fi
        if [[ $flag == --before && -n $normalized ]]; then
          normalized=${normalized:l}
          if [[ $normalized != *[^0-9]* ]]; then normalized+=m; fi
          minutes=0 seconds=0
          while [[ $normalized =~ $reminder_part ]]; do
            normalized=${normalized[${#MATCH}+1,-1]}
            magnitude=$match[1]
            magnitude=${magnitude#"${magnitude%%[!0]*}"}
            if (( $#magnitude > 19 )) || { (( $#magnitude == 19 )) && [[ $magnitude > 9223372036854775807 ]]; }; then
              choices=(${choices:#$candidate}); continue 3
            fi
            amount=10#${magnitude:-0}
            case $match[2] in
              h*) if (( amount > 9223372036854775807/60 )); then choices=(${choices:#$candidate}); continue 3; fi
                  (( amount*=60 )) ;;
              s) (( seconds+=amount%60, amount=amount/60+seconds/60, seconds%=60 )) ;;
            esac
            if (( amount > 9223372036854775807-minutes )); then choices=(${choices:#$candidate}); continue 3; fi
            (( minutes+=amount ))
          done
          if [[ -n $normalized ]] || (( (!minutes && !seconds) || (minutes == 9223372036854775807 && seconds) )); then
            choices=(${choices:#$candidate}); continue 2
          fi
        fi
      fi
      if [[ $leaf == 'task '* || ( $leaf == 'reminder '* && $flag == --at && -n $normalized ) ]]; then
        case $flag in
          --at|--due-date|--deadline|--due-datetime|--due-local-datetime)
            pattern="^${date_part}"
            if [[ $flag == *datetime ]]; then pattern+=$clock_part; fi
            if [[ $flag == --due-datetime ]]; then pattern+=$zone_part; fi
            if [[ $flag == --at ]]; then
              selection=$normalized
              if [[ $selection == ??????????T[0-9]:* ]]; then selection="${selection[1,11]}0${selection[12,-1]}"; fi
              pattern+="(${completed_clock}${zone_part}| +([01]?[0-9]|2[0-3]):[0-5][0-9])?"
            fi
            pattern+='$'
            if ! [[ $selection =~ $pattern ]]; then choices=(${choices:#$candidate}); continue 2; fi
            # Only the fixed-width digits matched above enter arithmetic.
            year=10#${selection[1,4]} month=10#${selection[6,7]} day=10#${selection[9,10]}
            month_days=(31 28 31 30 31 30 31 31 30 31 30 31)
            if (( year%4 == 0 && (year%100 != 0 || year%400 == 0) )); then month_days[2]=29; fi
            if (( day > month_days[month] )); then choices=(${choices:#$candidate}); continue 2; fi ;;
        esac
      fi
      if [[ $flag == --priority && $leaf == 'inbox add' ]]; then
        if ! [[ $selection =~ $inbox_priority || $selection =~ $binary_priority ]]; then
          choices=(${choices:#$candidate})
          continue 2
        fi
      elif [[ $flag != --on-error && -n ${domains[$flag]} && ( $flag != --type || $leaf == activity ) && ( $flag != --name || $leaf == schema ) ]]; then
        allowed=(${=domains[$flag]})
        normalized=$selection
        case $flag in
          --name) allowed+=('') ;;
          --scope) if [[ $leaf == 'skill list' ]]; then allowed+=(''); fi ;;
          --credential-store) if [[ $leaf == 'auth login' ]]; then allowed+=(''); fi ;;
          --preset|--visibility|--priority|--type|--time-format|--date-format|--start-day|--next-week|--theme|--reminder-*|--completed-sound-*)
            normalized=${selection#"${selection%%[![:space:]]*}"}
            normalized=${normalized%"${normalized##*[![:space:]]}"}
            if [[ $flag == --preset ]]; then
              preset=$normalized
              # Defer validation until we know whether a filter overrides it.
            else
              normalized=${normalized:l}
              allowed+=('')
            fi ;;
        esac
        if [[ $flag != --preset ]] && (( ! ${allowed[(Ie)$normalized]} )); then choices=(${choices:#$candidate}); continue 2; fi
      fi
      case $flag in
        --filter|--preset|--before|--at|--visibility|--to-workspace) if [[ $selection != *[^[:space:]]* ]]; then blank_selectors+=("$flag"); fi ;;
        --project|--section|--parent|--label|--id) if [[ -z $selection ]]; then blank_selectors+=("$flag"); fi ;;
        --sort) if [[ $selection == none ]]; then groups+=('--sort --sort-order'); fi ;;
      esac
    else
      active=("${(@)active:#$flag}")
      case $selection in
        false|False|FALSE|0|f|F) continue ;;
        true|True|TRUE|1|t|T) ;;
        *) choices=(${choices:#$candidate}); continue 2 ;;
      esac
    fi
    active+=("$flag")
  done
` + zshCheckReferences + `  if (( invalid_reference )); then choices=(${choices:#$candidate}); continue; fi
  if [[ $leaf == add ]] && (( (block_strict && ${active[(I)--strict]}) ||
      ((need_strict || (${active[(I)--section]} && ! ${blank_selectors[(I)--section]})) && ! ${active[(I)--strict]}) )); then
    choices=(${choices:#$candidate})
    continue
  fi
  if (( ${active[(I)--confirm]} && (has_force || ${active[(I)--force]}) )); then
    choices=(${choices:#$candidate})
    continue
  fi
  # Completed queries compare calendar days in UTC. Resolve relative
  # dates only when a completed range is actually present.
  if [[ $leaf == completed || ( $leaf == 'task list' && ${active[(I)--completed]} != 0 ) ]] &&
      (( ${active[(I)--since]} || ${active[(I)--until]} )); then
    zmodload zsh/datetime || return 1
    (( today_day=EPOCHSECONDS/86400, from_day=-1000000000, to_day=today_day ))
    for flag in --since --until; do
      i=${candidate_flags[(Ie)$flag]}
      (( i )) || continue
      selection=$tail_values[i]
      selection=${selection#"${selection%%[![:space:]]*}"}
      selection=${selection%"${selection##*[![:space:]]}"}
      normalized=${selection:l}
      case $normalized in
        '') continue ;;
        today) range_day=$today_day ;;
        yesterday) (( range_day=today_day-1 )) ;;
        tomorrow) (( range_day=today_day+1 )) ;;
        *)
          weekday=${weekdays[(Ie)$normalized]}
          if (( weekday )); then
            (( range_day=today_day-(today_day+5-weekday)%7 ))
          elif [[ $normalized =~ $relative_date ]]; then
            magnitude=$match[1]
            magnitude=${magnitude#"${magnitude%%[!0]*}"}
            (( $#magnitude <= 7 )) || continue
            (( range_day=today_day-10#${magnitude:-0} ))
            if [[ $match[2] == week* ]]; then (( range_day=today_day-10#${magnitude:-0}*7 )); fi
          else
            if [[ $selection == ??????????T[0-9]:* ]]; then selection="${selection[1,11]}0${selection[12,-1]}"; fi
            pattern="^${date_part}(${completed_clock}${zone_part})?$"
            if ! [[ $selection =~ $pattern ]] || ! TZ=UTC strftime -r -s stamp %Y-%m-%d "${selection[1,10]}" 2>/dev/null; then
              choices=(${choices:#$candidate})
              continue 2
            fi
            TZ=UTC strftime -s parsed_date %Y-%m-%d "$stamp"
            if [[ $parsed_date != "${selection[1,10]}" ]]; then choices=(${choices:#$candidate}); continue 2; fi
            (( range_day=stamp/86400 ))
            if [[ $selection == *T* && $selection != *Z ]]; then
              zone=${selection[-6,-1]}
              (( offset=10#${zone[2,3]}*60+10#${zone[5,6]} ))
              if [[ $zone == -* ]]; then (( offset=-offset )); fi
              (( offset=10#${selection[12,13]}*60+10#${selection[15,16]}-offset ))
              if (( offset < 0 )); then (( --range_day )); elif (( offset >= 1440 )); then (( ++range_day )); fi
            fi
          fi ;;
      esac
      if [[ $flag == --since ]]; then from_day=$range_day; else to_day=$range_day; fi
    done
    if (( from_day > to_day )); then choices=(${choices:#$candidate}); continue; fi
  fi
  if [[ -n $preset ]] && (( ! ${active[(I)--filter]} || ${blank_selectors[(I)--filter]} )); then
    allowed=(${=domains[--preset]})
    if (( ! ${allowed[(Ie)$preset]} )); then choices=(${choices:#$candidate}); continue; fi
  fi
  if [[ $leaf == 'task view' ]] && (( ${active[(I)--sort]} && ! ${active[(I)--include-children]} )); then
    choices=(${choices:#$candidate})
    continue
  fi
  if (( ${active[(I)--sort-order]} && ! ${active[(I)--sort]} )); then choices=(${choices:#$candidate}); continue; fi
  if (( ! ${active[(I)--duration]} != ! ${active[(I)--duration-unit]} )); then choices=(${choices:#$candidate}); continue; fi
  use_natural=${active[(I)--natural]} has_reference=${candidate_flags[(I)--reference]}
  completed_mode=${active[(I)--completed]}
` + zshSelectorExclusions + `  if (( (block_natural && ${active[(I)--natural]}) || (block_reference && ${candidate_flags[(I)--reference]}) )); then choices=(${choices:#$candidate}); continue; fi
  if (( count )); then
    case $leaf in
` + zshFlagOnlyRoutes + `)
        choices=(${choices:#$candidate}); continue ;;
      'completion install'|'completion uninstall')
        target=${target#"${target%%[![:space:]]*}"}
        target=${target%"${target##*[![:space:]]}"}
        target=${target:l}
        if (( count > 1 || ! ${shells[(Ie)$target]} )); then choices=(${choices:#$candidate}); continue; fi ;;
      'skill '*)
        if (( count > 1 || ! ${skill_targets[(Ie)$target]} )); then choices=(${choices:#$candidate}); continue; fi ;;
      'completion '*) choices=(${choices:#$candidate}); continue ;;
      'project '*|'profile '*|'notification '*|'reminder update'|'reminder delete')
        if (( count > 1 )); then choices=(${choices:#$candidate}); continue; fi
        if [[ $leaf == 'profile '* && ( $target != *[^[:space:]]* || $target == *[[:cntrl:]]* ) ]]; then
          choices=(${choices:#$candidate})
          continue
        fi
        if [[ $leaf == 'reminder '* || $leaf == 'notification '* ]]; then
          normalized=${target#"${target%%[![:space:]]*}"}
          normalized=${normalized%"${normalized##*[![:space:]]}"}
          if [[ -z $normalized || ${normalized:l} == id: ]]; then choices=(${choices:#$candidate}); continue; fi
        fi
        conflicts=(--id --all)
        if [[ $leaf == 'project collaborators' ]]; then conflicts=(--id); fi ;;
      'reminder list'|'reminder add') conflicts=(--task) ;;
      'task complete'|'task move') conflicts=(--id --filter) ;;
      'task add'|'inbox add'|add)
        if [[ $task_text != *[^[:space:]]* ]]; then
          choices=(${choices:#$candidate})
          continue
        fi
        conflicts=(--content) ;;
      'task '*|'filter update'|'filter delete') conflicts=(--id) ;;
      'agent run'|'agent apply') conflicts=(--plan --instruction) ;;
      upcoming)
        if (( count > 1 )) || ! [[ $target =~ $positive_days ]]; then choices=(${choices:#$candidate}); continue; fi
        magnitude=${target//[[:space:]+]/}
        magnitude=${magnitude#"${magnitude%%[!0]*}"}
        if (( $#magnitude > 19 )) || { (( $#magnitude == 19 )) && [[ $magnitude > 9223372036854775807 ]]; }; then
          choices=(${choices:#$candidate})
          continue
        fi
        conflicts=(--days) ;;
      view)
        if (( count > 1 )); then choices=(${choices:#$candidate}); continue; fi
        if (( versioned )); then check_view=1; view_target=$target; fi ;;
    esac
  fi
  for flag in "${active[@]}"; do
    if (( ${conflicts[(Ie)$flag]} )); then choices=(${choices:#$candidate}); break; fi
    for group in "${groups[@]}"; do
      if [[ " $group " == *" $flag "* ]]; then conflicts+=(${=group}); fi
    done
    conflicts=("${(@)conflicts:#$flag}")
  done
done
# Global ID validation runs before local help. A group followed by
# --help is no longer a bare resource, unlike a list or the Inbox.
local -i local_help=1
if [[ $output_mode == --ids-only ]] && (( ! help_flag && ! ids_help )); then
  case $route in
    today|upcoming|completed|activity|inbox|'task list'|'project list'|'project collaborators'|\
    'section list'|'label list'|'comment list'|'filter list'|'filter show'|'workspace list'|'reminder list'|'notification list') ;;
    *) local_help=0 ;;
  esac
fi
if (( versioned && ! help_flag && ! topic )); then
  if (( dry_run || preview )) || [[ $output_mode == --plain || $output_mode == --ids-only ]]; then local_help=0; fi
  case $route in
    today|upcoming|completed|add|inbox|'inbox add'|view|'filter show'|\
    'task list'|'task view'|'task add'|'task update'|'task reschedule') ;;
    *) local_help=0 ;;
  esac
fi
# After a routing delimiter only locally registered flags remain.
if (( ! globals && local_help )); then
  case $route in
    'agent schedule print') switches+=(--dry-run --force --help -h) ;;
    skill|'skill '*|'task reopen'|'project archive'|'project unarchive'|'project delete'|'comment delete'|'section delete'|'label delete') ;;
    'auth status'|'auth logout'|'auth repair'|'profile '*|'settings view'|'settings themes'|'filter list'|'workspace list'|view)
      switches+=(--help -h) ;;
    *) if [[ -n $route ]] && (( $#switches || $#valued || $#children )); then switches+=(--help -h); fi ;;
  esac
fi
# Protect separate values that look like flags from _arguments, including
# a literal --. Only adjust the completion parser's copy of earlier words.
if (( ! local_help )) && [[ -z $children ]]; then switches=(); valued=(); fi
task_text=''
block_natural=0 block_reference=0 use_natural=0 has_reference=0
block_strict=0 need_strict=0
local -i empty_cmd=0
local -a required switch_names operand_flags selected_flags
local -i invalid_selector=0
local joined_operand=''
todoist_references=()
blank_selectors=()
local operand=''
for flag in "${switches[@]}"; do switch_names+=("${flag%%[=\[]*}"); done
required=("${valued[@]}")
if (( globals )); then required+=(--config --profile --timeout --base-url --task-output-version); fi
# Hiding a value-taking flag must not turn its prefix into a switch.
# For example, --pla before a plan file must not insert --plain.
if (( separate_value )); then
  for flag in "${required[@]}" --progress-jsonl; do
    if [[ $flag == "${PREFIX:l}"* ]]; then return 1; fi
  done
fi
local -i blocked_operand=0
if (( ${leading[(I)--dry-run]} || ${leading[(I)--ids-only]} || versioned )); then
  blocked_operand=1
fi
if [[ $route == 'skill '* ]] && (( ${leading[(I)--force]} )); then blocked_operand=1; fi
# Keep trailing operands across edits that remove or collapse earlier words.
local literal_operand=''
if (( literal_tail )); then literal_operand=${(Q)words[literal_tail]}; fi
local -i include_children=0 unsorted=0 direction=0 position=1 completed_mode=0 j
for (( i=2; i<CURRENT; ++i )); do
  word=$words[i]
  if [[ $word == -[^-]* ]]; then
    flag="-${word%%=*}"
    if (( ${valued[(Ie)$flag]} || ${switch_names[(Ie)$flag]} )); then
      word="-$word"
      words[i]=$word
    fi
  fi
  if (( $#operands )) && [[ $word == --path || $word == --path=* || $word == --scope || $word == --scope=* ]]; then
    flag=${word%%=*}
    if (( ! ${valued[(Ie)$flag]} || ${operand_flags[(Ie)$flag]} )); then return 1; fi
    operand_flags+=("$flag")
    if [[ $word == *=* ]]; then selection=${word#*=}
    elif (( i+1 < CURRENT )); then selection=$words[i+1]
    else selection=; fi
    if [[ $word == *=* ]] || (( i+1 < CURRENT )); then
      if [[ -z $selection && $route != 'skill list' ]]; then return 1; fi
      if [[ $flag == --scope && -n $selection && $selection != local && $selection != global ]]; then return 1; fi
    fi
  fi
  if [[ $route == add ]]; then
    flag=${word%%=*}
    if [[ $word == *=* ]]; then selection=${word#*=}; else selection=$words[i+1]; fi
` + zshQuickAddInputs + `  fi
  # Empty selectors still occupy their flag. PlanList only trims filter
  # and preset, while taskList checks direct selector values verbatim.
  if [[ $route == 'task list' || $route == 'project move' || $route == 'reminder add' || $route == 'reminder update' ]]; then
    flag=${word%%=*}
    local selector=${word#*=}
    if [[ $word == "$flag" ]]; then selector=$words[i+1]; fi
    case $flag in
      --filter|--preset|--before|--at|--visibility|--to-workspace) if [[ $selector != *[^[:space:]]* ]]; then blank_selectors+=("$flag"); fi ;;
      --project|--section|--parent|--label|--id) if [[ -z $selector ]]; then blank_selectors+=("$flag"); fi ;;
    esac
  fi
  # _arguments treats repeated switches as positional words. Keep only
  # the final effective occurrence, including across help aliases.
  case $word in
    -h|-h=*) word="--help${word#-h}" ;;
    -q) word=--quiet ;;
    -v) word=--verbose ;;
    -n) word=--dry-run ;;
    -f) word=--force ;;
  esac
  words[i]=$word
  flag=${word%%=*}
  if (( ${valued[(Ie)$flag]} )); then
    selected_flags+=("$flag")
    if [[ $word == *=* ]]; then selection=${word#*=}; else selection=$words[i+1]; fi
` + zshValidateOption + `    if (( invalid_source )); then invalid_selector=1; fi
    if [[ $flag == --cmd ]]; then
      if [[ -z $selection ]]; then empty_cmd=1; else empty_cmd=0; fi
    fi
    case "$route:$flag" in
      'task move:--parent'|'task '*:--id|'project '*:--id|'filter '*:--id|'label '*:--id|'reminder '*:--task)
        todoist_references+=("$flag" "$selection") ;;
      'reminder '*:--id|'notification '*:--id)
        normalized=${selection#"${selection%%[![:space:]]*}"}
        normalized=${normalized%"${normalized##*[![:space:]]}"}
        if [[ -z $normalized || ${normalized:l} == id: ]]; then invalid_selector=1; fi ;;
      'task move:--project'|'task move:--section'|'task move:--filter'|'task complete:--filter'|\
      *:--id)
        if [[ $selection != *[^[:space:]]* ]]; then invalid_selector=1; fi ;;
    esac
  elif (( ${switch_names[(Ie)$flag]} )); then
    selected_flags=("${(@)selected_flags:#$flag}")
    case $word in
      *=false|*=False|*=FALSE|*=0|*=f|*=F) ;;
      *) selected_flags+=("$flag") ;;
    esac
  fi
  # Normalize previous repeatable values in the parser copy. This keeps
  # exclusions active without forcing equals syntax on the next value.
  if [[ $word == *=* ]] && (( ${repeatable_flags[(Ie)$flag]} && ${valued[(Ie)$flag]} )); then
    words[i]=("$flag" value)
    word=$flag
    (( ++CURRENT ))
  fi
  # These two globals accept repeated values. Collapse completed pairs
  # so a superseded value cannot be counted as a command by _arguments.
  if [[ $flag == --timeout || $flag == --task-output-version ]]; then
    if [[ $word == "$flag" ]] && (( i+1 < CURRENT )); then
      word="$flag=$words[i+1]"
      words[i]=$word
      words[i+1]=()
      (( --CURRENT ))
    fi
    for (( j=i-1; j>=2; --j )); do
      if [[ $words[j] == "$flag="* ]]; then
        words[j]=()
        (( --CURRENT, --i ))
      fi
    done
  fi
  if [[ $flag == --help ]] || (( ${switch_names[(Ie)$flag]} )); then
    case $word in
      *=true|*=True|*=TRUE|*=1|*=t|*=T) word=$flag; words[i]=$flag ;;
      *=false|*=False|*=FALSE|*=0|*=f|*=F)
        # A final false overrides every earlier occurrence. Flag-shaped
        # values have already been protected, so only switches match.
        if [[ $flag == --natural ]]; then use_natural=0; fi
        if [[ $flag == --reference ]]; then has_reference=1; fi
        if [[ $flag == --completed ]]; then completed_mode=0; fi
        if [[ $flag == --include-children ]]; then include_children=0; fi
        words[i]=$flag
        for (( j=i; j>=2; --j )); do
          if [[ $words[j] == "$flag" ]]; then
            words[j]=()
            (( --CURRENT, --i ))
          fi
        done
        continue ;;
    esac
  fi
  if [[ $word == -?* && $word != -- && $word != *=* && $word != --progress-jsonl ]] && (( ! ${required[(Ie)$word]} )); then
    for (( j=i-1; j>=2; --j )); do
      if [[ $words[j] == "$word" ]]; then
        words[j]=()
        (( --CURRENT, --i ))
      fi
    done
  fi
  case $word in
    --)
      # After a leaf delimiter every remaining word is an operand.
      if (( CURRENT == $#words && position == slot && i+1 == CURRENT && $#operands && (! blocked_operand || help_flag || topic) )); then
        compadd -- "${operands[@]}"
        return
      fi
      return 1 ;;
    --progress-jsonl)
      (( globals )) || continue
      if [[ $words[i+1] != -* ]]; then
        if (( i+1 == CURRENT )); then
          _path_files -/
          return
        fi
        (( ++i ))
      fi ;;
    --dry-run|-n) if (( globals )); then dry_run=1; blocked_operand=1; fi ;;
    --ids-only|--task-output-version|--task-output-version=*) blocked_operand=1 ;;
    --force|-f) if [[ $route == 'skill '* ]]; then blocked_operand=1; fi ;;
    --natural) use_natural=1 ;;
    --reference) has_reference=1 ;;
    --include-children) include_children=1 ;;
    --completed) completed_mode=1 ;;
    --completed=*) completed_mode=0 ;;
    --content) if (( i+1 < CURRENT )); then task_text=$words[i+1]; fi ;;
    --content=*) task_text=${word#*=} ;;
    -?*) ;;
    *) if [[ $route == 'task add' ]] && (( position >= slot )); then task_text+="${task_text:+ }$word"; fi
       if (( position >= slot )); then joined_operand+="${joined_operand:+ }$word"; fi
       operand=$word; (( ++position )) ;;
  esac
  case $word in
    -h=*|--help=*) words[i]=${word%%=*} ;;
    --sort=none) unsorted=1 ;;
    --sort) if [[ $words[i+1] == none ]]; then unsorted=1; fi ;;
    --sort-order|--sort-order=*) direction=1 ;;
  esac
  if (( ${required[(Ie)$word]} && i+1 < CURRENT )); then
    (( ++i ))
    if [[ $words[i] == -* ]]; then words[i]=value; fi
  fi
done
# Local writes have no preview. A manually entered command must not
# invite settings or credential changes under a leading or trailing dry run.
if (( before_command )); then switches=(); valued=(); fi
if (( dry_run && ! help_flag && ! topic && ! editing_help )); then
  if (( local_write || $#operands )) || [[ $route == 'agent run' && $has_export == 1 ]]; then return 1; fi
fi
if (( $#operands && blocked_operand && ! help_flag && ! topic )); then
  switches=()
  valued=()
  if (( ! globals && local_help )); then switches=(--help -h); fi
fi
if (( $#operands && ! help_flag && ! topic )); then
  (( ! missing_value )) || return 1
  for (( i=1; i<=$#tail_flags; ++i )); do
    flag=$tail_flags[i]
    selection=$tail_values[i]
    if (( ${valued[(Ie)$flag]} )); then
      if (( ${operand_flags[(Ie)$flag]} )) || [[ -z $selection && $route != 'skill list' ]]; then return 1; fi
      if [[ $flag == --scope && -n $selection && $selection != local && $selection != global ]]; then return 1; fi
      operand_flags+=("$flag")
    elif (( ${switch_names[(Ie)$flag]} )); then
      case $selection in
        true|True|TRUE|1|t|T|false|False|FALSE|0|f|F) ;;
        *) return 1 ;;
      esac
    else
      return 1
    fi
  done
fi
if (( ! following_count && $#operands && (! blocked_operand || help_flag || topic) )); then
  specs+=("${slot}:${operand_name}:($operands[*])")
fi
if [[ $route == 'task add' ]] && (( literal_tail )); then task_text+="${task_text:+ }${(j: :)literal_words}"; fi
if (( literal_tail )) && [[ -z $children ]]; then
  if (( position == slot )); then operand=$literal_operand; fi
  (( position+=$#literal_words ))
fi
if [[ $route == view ]] && (( versioned && ! globals && position <= slot )); then switches=(); fi
# A positional selector already fills the corresponding option slot.
# Keep the option in the parser so its values cannot become switches.
local -a occupied
# History flags are ignored on active lists. Keep active selectors
# available, but don't suggest history when completed mode is excluded.
if [[ $route == 'task list' ]] && (( ${selected_flags[(I)--id]} || ${selected_flags[(I)--label]} || ${selected_flags[(I)--preset]} )); then
  occupied+=(--completed-by --since --until)
fi
# The shortcut parser accepts --all-projects, but only active lists
# use it. Recognize existing invocations without advertising a no-op.
if [[ $route == completed ]]; then occupied+=(--all-projects); fi
# With redirected output the shell can truncate an input before the CLI
# opens it. Withhold the progress switch at every completion prefix.
if (( redirected_output )); then
  if [[ ${PREFIX:l} == --pro* && --progress-jsonl == "${PREFIX:l}"* ]]; then return 1; fi
  occupied+=(--progress-jsonl)
fi
if [[ $route == 'task complete' && ${PREFIX:l} == --f ]]; then return 1; fi
# Neither confirmation nor permanent completion may be inferred from
# their shared prefix just because the other flag has been filtered.
if [[ $route == 'task complete' && ${PREFIX:l} == --f* && --forever == "${PREFIX:l}"* && --force == "${PREFIX:l}"* ]]; then
  if (( ! routed_boundary || ${selected_flags[(I)--forever]} || ${later_switches[(I)--forever]} )); then
    occupied+=(--force --forever)
  fi
fi
case $route in
  planner|'agent planner')
    if (( empty_cmd || position > slot )); then occupied+=(--set); fi ;;
  'agent apply'|'agent run'|'agent schedule print')
    if [[ $route == 'agent schedule print' ]] && (( position > slot )); then occupied+=(--confirm --force -f); fi
    if (( has_confirm )); then occupied+=(--force -f); fi
    if (( has_force || ${selected_flags[(I)--force]} )); then occupied+=(--confirm); fi ;;
  'project move'|'reminder delete'|'notification read')
    if (( position > slot+1 )); then invalid_selector=1; fi
    if (( position > slot )); then
      normalized=${operand#"${operand%%[![:space:]]*}"}
      normalized=${normalized%"${normalized##*[![:space:]]}"}
      if [[ -z $normalized || ${normalized:l} == id: ]]; then invalid_selector=1; fi
    fi ;;
esac
if (( block_strict )); then occupied+=(--strict); fi
if (( position > slot )); then
  case $route in
` + zshFlagOnlyRoutes + `) invalid_selector=1 ;;
  esac
fi
if (( position > slot )); then
  case $route in
    upcoming) occupied+=(--days) ;;
    'agent apply') occupied+=(--plan) ;;
    'agent run') occupied+=(--plan); occupied+=(--instruction) ;;
    add|'task add'|'inbox add') occupied+=(--content) ;;
    'reminder list'|'reminder add') occupied+=(--task) ;;
    'task complete'|'task move') occupied+=(--id); occupied+=(--filter) ;;
    'notification read') occupied+=(--id --all); switches=(${switches:#--all}) ;;
    'task view'|'task update'|'task reschedule'|'task reopen'|'task delete'|'filter update'|'filter delete'|\
    'project move'|'project view'|'project browse'|'project collaborators'|'reminder update'|'reminder delete'|\
    'notification view'|'notification accept'|'notification reject'|'notification unread') occupied+=(--id) ;;
  esac
fi
if (( check_view )); then operand=$view_target; fi
if (( check_view )) || [[ $route == view && $position -gt $slot ]]; then
  # Match taskResourceURL locally. Only decode validated path bytes.
  local url=${operand#"${operand%%[![:space:]]*}"}
  url=${url%"${url##*[![:space:]]}"}
  if (( ! check_view && position != slot+1 )); then url=''; fi
  # Go validates fragment escapes but leaves the raw query untouched.
  if [[ $url == *'#'* ]]; then
    local fragment=${url#*[#]}
    if [[ ${fragment//[%][[:xdigit:]][[:xdigit:]]/} == *%* ]]; then url=''; fi
  fi
` + zshDecodeResource + `  local todoist_host='^(www[.])?app[.]todoist[.]com(:[0-9]*)?$'
  # Entity parsing strips the literal www. prefix before lowercasing.
  local entity_host=${host#www.}
  local entity_domain='^app[.]todoist[.]com(:[0-9]*)?$'
  local url_form='^([a-zA-Z][a-zA-Z0-9+.-]*:)?//'
  local app_prefix='^/+app/'
  local task_page='^/+app/(today|upcoming|completed|inbox)/*$'
  local entity='^/+app/[[:space:]]*(task|filter|label)[[:space:]]*/[[:space:]]*[^/[:space:]]'
  if ! [[ $url =~ $url_form && ${host:l} =~ $todoist_host && $resource =~ $app_prefix &&
          ( $resource =~ $task_page || ( ${entity_host:l} =~ $entity_domain &&
            ( ${scheme:l} == http || ${scheme:l} == https ) && ${resource:l} =~ $entity ) ) ]]; then
    if (( check_view )); then
      choices=(${choices:#view})
    else
      specs=("${(@)specs:#--task-output-version*}")
      if (( ! globals && versioned )); then switches=(); fi
    fi
  fi
fi
if [[ -n $children ]]; then specs+=("${slot}:command:($choices[*])"); fi
specs+=("${switches[@]}")
for flag in "${valued[@]}"; do
  action='' repeatable=''
  if [[ $route == 'task view' && $flag == --sort* ]] && (( ! include_children )); then
    specs+=("$flag=:${flag#--}:()")
    occupied+=("$flag")
    continue
  fi
  if (( ${repeatable_flags[(Ie)$flag]} )); then repeatable='*'; fi
  if [[ -n ${domains[$flag]} && ( $flag != --type || $route == activity ) && ( $flag != --name || $route == schema ) ]]; then action="(${domains[$flag]})"; fi
  case $flag in
    --sort)
      if (( direction )); then
        action='(due deadline priority added updated completed content order)'
      fi ;;
    --sort-order)
      if (( unsorted )); then continue; fi
      ;;
    --completed-by) action='(completion due)' ;;
    --priority) if [[ $route == 'inbox add' ]]; then action='(1 2 3 4)'; fi ;;
    --path)
      # Uninstall can remove even an empty directory.
      if [[ $route == 'completion uninstall' ]]; then action=''
      elif [[ $route != 'skill '* || $PREFIX == /* || $PREFIX == --path=/* ]]; then
        action='_path_files -/'
      fi ;;
    --out)
      if [[ $route == 'agent run' ]] && (( dry_run )); then continue; fi
      # Review rejects existing files and agent exports can overwrite them.
      action='_path_files -/' ;;
    --plan)
      if (( redirected_output || ${occupied[(I)--plan]} || has_instruction || plan_count > 1 )); then
        specs+=("--plan=:plan:()")
        continue
      fi
      action='_files'
      if (( $#write_paths )) && [[ $words[CURRENT] == --plan=* || $words[CURRENT-1] == --plan ]]; then
        local -a plan_exclusions=()
        local plan_dir=${resolved_plan:-.}
        if [[ $plan_dir == */ ]]; then plan_dir=${plan_dir%/}; plan_dir=${plan_dir:-/}
        else plan_dir=${plan_dir:h}; fi
        local plan_file
        for destination in "${write_paths[@]}"; do
          [[ -e $destination || -L $destination ]] || continue
          for plan_file in "$plan_dir"/*(ND); do
            if [[ $plan_file -ef $destination ]]; then plan_exclusions+=("${(b)plan_file:t}" "*/${(b)plan_file:t}"); fi
          done
        done
        # Zsh can expand abbreviated directories after this check. Do
        # not offer files until the directory can be inspected literally.
        if [[ ! -d $plan_dir ]]; then action='_path_files -/'
        elif (( $#plan_exclusions )); then action='_path_files -F plan_exclusions'; fi
      fi ;;
  esac
  specs+=("$repeatable$flag=:${flag#--}:$action")
done
# Native exclusion lists retain option parsing even when a flag is no
# longer a valid suggestion. Overlapping groups express pairwise conflicts.
groups+=('--json --plain --ndjson --ids-only' '--quiet -q --verbose -v')
if (( ! topic && ! help_flag )); then
  groups+=('--task-output-version --plain --ids-only' '--task-output-version --dry-run -n')
fi
` + zshSelectorExclusions + `local -aU exclude
# Reuse selector groups when the command is already complete. Never
# offer confirmation for incompatible positional and named selectors.
case $route in
  'task delete'|'task complete'|'task move'|'filter delete'|'project move')
    if (( literal_tail )); then joined_operand+="${joined_operand:+ }${(j: :)literal_words}"; fi
    if (( position > slot )); then todoist_references+=(positional "$joined_operand"); fi ;;
esac
` + zshCheckReferences + `if (( invalid_selector || invalid_reference )); then occupied+=(--force -f --yes --confirm); fi
local -a incompatible=("${occupied[@]}")
for flag in "${selected_flags[@]}"; do
  if (( ${incompatible[(Ie)$flag]} )); then occupied+=(--force -f --yes --confirm); break; fi
  if (( ! ${repeatable_flags[(Ie)$flag]} )); then incompatible+=("$flag"); fi
  for group in "${groups[@]}"; do
    if [[ " $group " == *" $flag "* ]]; then incompatible+=(${=group}); fi
  done
done
for (( i=1; i<=$#specs; ++i )); do
  flag=${specs[i]%%[=:\[]*}
  flag=${flag#\*}
  if (( ${later_switches[(Ie)$flag]} )) && [[ $flag == -* ]] &&
     { (( ${switch_names[(Ie)$flag]} )) || [[ $flag == --help || $flag == -h || $flag == --dry-run || $flag == -n || $flag == --force || $flag == -f ]]; }; then
    specs[i]=''
    continue
  fi
  if [[ $flag == --reference && ( $block_reference == 1 || $PREFIX != --reference=* ) ]]; then specs[i]=$flag; fi
  # Empty values can clear fields or silently select a default profile,
  # policy or path. Only keep equals syntax when supplied by the user.
  if (( ! separate_value )) && [[ $flag == -* && $specs[i] == *=* && $specs[i] != *'=-'* &&
        $PREFIX != "$flag"=* && ${words[(I)$flag=*]} == 0 ]]; then
    specs[i]=${specs[i]/=/}
  fi
  exclude=()
  # A filter may override a preset, but a preset cannot override a filter.
  if [[ $route == 'task list' && $flag == --filter ]] && (( ! ${blank_selectors[(I)--filter]} )); then exclude+=(--preset); fi
  for group in "${groups[@]}"; do
    if [[ " $group " == *" $flag "* ]]; then exclude+=(${=group}); fi
  done
  exclude=("${(@)exclude:#$flag}")
  if (( $#exclude )); then specs[i]="($exclude[*])$specs[i]"; fi
  # Hide value options under every matcher while retaining their arity
  # and exclusions for options already present in the editor.
  if [[ $flag == --reference && $block_reference == 1 ]] || [[ $flag == --natural && $block_natural == 1 ]] || (( ${occupied[(Ie)$flag]} )) || { (( separate_value )) && [[ $flag == -* && $specs[i] == *=* ]]; }; then
    specs[i]="!$specs[i]"
  fi
done
_arguments -S "${(@)specs:#}" '*:argument:()'
`

const fishCompletion = `# todoist completion
# Only offer command words at the exact parent, including in help queries.
# Unlike flag matching, a pending value or a local option ends discovery.
function __todoist_needs_command
    # Leave the current option (including --option=path) to Fish.
    string match -q -- '-*' (commandline -ct); and return 1
    set -l words (commandline -opc)
    set -e words[1]
    set -l position 0
    set -l target 0
    if test "$argv[1]" = --target
        set target 1
        set -e argv[1]
    end
    while set -q words[1]
        set -l word "$words[1]"
        set -e words[1]
        switch "$word"
            case --config --profile --base-url --timeout --task-output-version
                set -q words[1]; or return 1
                set -e words[1]
                continue
            case --progress-jsonl
                set -q words[1]; or return 1
                if not string match -q -- '-*' "$words[1]"
                    set -e words[1]
                end
                continue
            case '--config=*' '--profile=*' '--base-url=*' '--timeout=*' '--task-output-version=*' '--progress-jsonl=*' '--help=*' '-h=*'
                continue
            case -h --help --version -q --quiet --quiet-json -v --verbose --accessible --json --plain --ndjson --ids-only
                continue
            case --no-color --no-input -n --dry-run -f --force --fuzzy --no-fuzzy
                continue
            case --path -path --scope -scope
                test $target = 1; and not set -q argv[1]; and set -q words[1]; or return 1
                set -e words[1]
                continue
            case '--path=*' '-path=*' '--scope=*' '-scope=*' --backup -backup --keep-modified -keep-modified \
                 '--backup=*' '-backup=*' '--keep-modified=*' '-keep-modified=*'
                test $target = 1; and not set -q argv[1]; or return 1
                continue
            case '-*'
                return 1
        end
        # The CLI consumes help only in the first or second position.
        if test "$word" = help; and test $position -lt 2; and test $target = 0
            set position 2
            continue
        end
        set -q argv[1]; or return 1
        if test $target = 1; and test $position = 1
            # A shell or skill target follows exactly one of these actions.
            contains -- "$word" $argv; or return 1
            set argv
        else
            test "$word" = "$argv[1]"; or return 1
            set -e argv[1]
        end
        if test $position = 0
            set position 1
        else
            set position 2
        end
    end
    not set -q argv[1]
end

complete -c todoist -f -n '__todoist_needs_command' -a '` + completionWordsRoot + `'

complete -c todoist -f -n '__todoist_needs_command; and __todoist_at help' -a 'examples'

# Raw tokens omit redirects and the current word, retaining the quoting
# needed to distinguish embedded newlines from token separators.
function __todoist_multiline_words
    set -l parsed
    if commandline -pc --tokens-raw 2>/dev/null | read --null --tokenize --array parsed
        # read emits each unquoted newline as a separate token.
        set -l words
        while set -q parsed[2]
            test "$parsed[2]" = \n; or return 1
            set -a words "$parsed[1]"
            set -e parsed[1..2]
        end
        set -q parsed[1]; and set -a words "$parsed[1]"
        set -e words[1]
        string join0 -- $words
        return
    end

    # Older Fish lacks --tokens-raw. Match the full line against the
    # redirect-free words from -opc, which splits embedded newlines.
    set -l line "$argv[1]"
    set -e argv[1]
    printf '%s' "$line" | read --null --tokenize --array parsed; or return 1
    # Padding a redirect leaves the operator token unchanged. Inside quotes
    # the space becomes part of the argument, distinguishing a literal ">".
    # Mark escaped operators, including numeric escapes. Skip pairs of literal backslashes.
    set -l tagged (string replace -ar '\\\\\\\\(*SKIP)(*F)|\\\\[<>xXuU0-7]' X -- "$line" | string collect)
    set -l padded (string replace -ar '((?:[0-9]*|&)(?:>>?|<)[&?]?)' '$1 ' -- "$tagged" | string collect)
    set -l marked
    printf '%s' "$padded" | read --null --tokenize --array marked; or return 1
    test (count $parsed) = (count $marked); or return 1
    set -e parsed[1]
    set -e marked[1]
    set -l current (commandline -ct | string collect)
    test -n "$current"; and set -e parsed[-1]

    set -l words
    while set -q parsed[1]
        set -l token "$parsed[1]"
        if test "$token" = "$marked[1]"; and string match -qr '^([0-9]*|&)(>>?|<)[&?]?$' -- "$token"
            set -q parsed[2]; or break
            set -e parsed[1..2]
            set -e marked[1..2]
        else
            set -a words "$token"
            set -e parsed[1]
            set -e marked[1]
        end
    end
    test (string join \n -- $words | string collect -N) = (string join \n -- $argv | string collect -N); or return 1
    string join0 -- $words
end

# Match the root and, when specified, one of its subcommands. Stop
# before operands so a name or flag value cannot select another route.
function __todoist_at
    set -l words (commandline -opc)
    set -e words[1]
    # Skip unrelated registrations. A hit may still be an option value.
    contains -- "$argv[1]" $words; or return 1
    set -l line (commandline -pc | string collect)
    if string match -qr '[\n\\\\]' -- "$line"
        set -l parsed (__todoist_multiline_words "$line" $words | string split0)
        set -q parsed[1]; and set words $parsed
    end
    set -l root
    while set -q words[1]
        set -l word "$words[1]"
        set -e words[1]
        switch "$word"
            case --config --profile --base-url --timeout --task-output-version
                set -e words[1]
                continue
            case --progress-jsonl
                if set -q words[1]; and not string match -q -- '-*' "$words[1]"
                    set -e words[1]
                end
                continue
            case --
                return 1
            case '-*'
                continue
        end
        if not set -q root[1]
            test "$word" = "$argv[1]"; or return 1
            set -q argv[2]; or return 0
            set root "$word"
        else
            contains -- "$word" $argv[2..]
            return $status
        end
    end
    return 1
end

# Match excluded leaf paths, never option values. Keep scanning after a
# match because a trailing help switch can bypass output validation.
function __todoist_output_allowed
    # Preserve the numeric value menu for an explicitly typed version.
    string match -q -- '--task-output-version=*' (commandline -ct); and return 0
    set -l words (commandline -opc)
    set -e words[1]
    set -l route
    set -l blocked 0
    set -l show_help 0
    while set -q words[1]
        set -l word "$words[1]"
        set -e words[1]
        switch "$word"
            case --
                break
            case --help -h
                set show_help 1
            case '--help=*' '-h=*'
                set show_help 0
                if string match -qr '=(1|t|T|true|True|TRUE)$' -- "$word"
                    set show_help 1
                end
            case --task-output-version
                set -q words[1]; or return 0
                set -e words[1]
            case --config --profile --base-url --timeout
                set -e words[1]
            case --progress-jsonl
                if set -q words[1]; and not string match -q -- '-*' "$words[1]"
                    set -e words[1]
                end
            case '-*'
                if contains -- (string replace -r '^--?' '' -- "$word") ` + completionValueFlags + `
                    set -e words[1]
                end
            case '*'
                if not set -q route[2]
                    if test "$word" = help
                        set -q route[1]; or return 0
                        # Group help has its own output eligibility.
                        set blocked 0
                    else if test "$route[1]" = completion
                        set -l shell (string trim -- "$word" | string lower)
                        if contains -- "$shell" bash zsh fish powershell pwsh
                            set word "$shell"
                        end
                    end
                end
                # The deepest route is agent schedule print.
                set -q route[3]; and continue
                set -a route "$word"
                if contains -- (string join / -- $route) $argv
                    set blocked 1
                end
        end
    end
    test $blocked = 0; or test $show_help = 1
end

# Global flags
# Each registration lists the global flags that would invalidate it.
# Match parseGlobalFlags before checking conflicts so flag-shaped values
# stay attached to their options. Keep file and value completion active.
function __todoist_global_allowed
    set -l words (commandline -opc)
    set -e words[1]
    set -l possible 0
    for name in $argv
        if contains -- "$name" $words
            set possible 1
            break
        end
    end
    if test $possible = 0
        # Only single-use targets also accept an inline value.
        set -q argv[2]; and return 0
        string match -q -- "$argv[1]=*" $words; or return 0
    end
    # Fish can complete a quoted or escaped option name.
    set -l current
    commandline -ct | read --null --tokenize --array current; or return 0
    string match -qr -- '^-[^=]*\z' "$current[1]"; or return 0

    set -l line (commandline -pc | string collect)
    if string match -qr '[\n\\\\]' -- "$line"
        set -l parsed (__todoist_multiline_words "$line" $words | string split0)
        set -q parsed[1]; or return 0
        set words $parsed
    end
    set -l blocked 0
    while set -q words[1]
        set -l word "$words[1]"
        set -e words[1]
        switch "$word"
            case --
                break
            case --version
                # Version exits before output mode validation only.
                if contains -- "$argv[1]" --json --plain --ndjson --ids-only
                    return 0
                end
            case --config --profile --base-url --timeout --task-output-version
                set -q words[1]; or return 0
                set -e words[1]
            case --progress-jsonl
                if set -q words[1]; and not string match -q -- '-*' "$words[1]"
                    set -e words[1]
                end
            case '--config=*' '--profile=*' '--base-url=*' '--progress-jsonl=*'
                set word (string replace -r '(?s)=.*' '' -- "$word")
            case '-*'
                if contains -- (string replace -r '^--?' '' -- "$word") ` + completionValueFlags + `
                    set -e words[1]
                end
        end
        contains -- "$word" $argv; and set blocked 1
    end
    test $blocked = 0
end

complete -c todoist -s h -l help -d "Show help"
complete -c todoist -l version -d "Show version"
complete -c todoist -n '__todoist_global_allowed --verbose -v' -s q -l quiet -d "Suppress non-essential output"
complete -c todoist -l quiet-json -d "Compact single-line JSON errors"
complete -c todoist -n '__todoist_global_allowed --quiet -q' -s v -l verbose -d "Enable verbose output"
complete -c todoist -l accessible -d "Add screen-reader-friendly labels in human output"
complete -c todoist -n '__todoist_global_allowed --plain --ndjson --ids-only' -l json -d "JSON output"
complete -c todoist -n '__todoist_global_allowed --json --ndjson --ids-only' -l plain -d "Plain output"
complete -c todoist -n '__todoist_global_allowed --json --plain --ids-only' -l ndjson -d "NDJSON output"
complete -c todoist -n '__todoist_global_allowed --json --plain --ndjson; and __todoist_output_allowed ` + fishNoIDsOnly + `' -l ids-only -d "One raw ID per line (supported lists only)"
complete -c todoist -n '__todoist_output_allowed ` + fishNoTaskVersion + `' -l task-output-version -x -a '1 2' -d "Task JSON/NDJSON version (1 legacy, 2 faithful)"
complete -c todoist -l no-color -d "Disable color"
complete -c todoist -l no-input -d "Disable prompts"
complete -c todoist -l timeout -x -d "Request timeout"
complete -c todoist -n '__todoist_global_allowed --config' -l config -r -F -d "Config file path"
complete -c todoist -n '__todoist_global_allowed --profile' -l profile -x -d "Profile name"
complete -c todoist -s n -l dry-run -d "Preview changes without applying"
complete -c todoist -s f -l force -d "Skip confirmation prompts"
complete -c todoist -l fuzzy -d "Enable fuzzy name resolution"
complete -c todoist -l no-fuzzy -d "Disable fuzzy name resolution"
complete -c todoist -n '__todoist_global_allowed --progress-jsonl' -l progress-jsonl -d "Emit progress events as JSONL"
complete -c todoist -n '__todoist_global_allowed --base-url' -l base-url -x -d "Override API base URL"

# auth
complete -c todoist -n '__todoist_at auth login migrate; and __todoist_unused credential-store' -l credential-store -x -a 'native file' -d "Credential storage backend"
complete -c todoist -f -n '__todoist_needs_command auth' -a '` + completionWordsAuth + `'
complete -c todoist -n '__todoist_at auth login' -l token-stdin -d "Read token from stdin"
complete -c todoist -n '__todoist_at auth login' -l print-env -d "Print TODOIST_TOKEN export"
complete -c todoist -n '__todoist_at auth login' -l oauth -d "Authenticate via OAuth PKCE flow"
complete -c todoist -n '__todoist_at auth login' -l oauth-device -d "Authenticate via OAuth device flow"
complete -c todoist -n '__todoist_at auth login' -l read-only -d "Request read-only OAuth access"
complete -c todoist -n '__todoist_at auth login' -l no-browser -d "Do not auto-open browser for OAuth flow"
complete -c todoist -n '__todoist_at auth login; and __todoist_unused client-id' -l client-id -x -d "OAuth client ID"
complete -c todoist -n '__todoist_at auth login; and __todoist_unused oauth-authorize-url' -l oauth-authorize-url -x -d "OAuth authorize URL"
complete -c todoist -n '__todoist_at auth login; and __todoist_unused oauth-token-url' -l oauth-token-url -x -d "OAuth token URL"
complete -c todoist -n '__todoist_at auth login; and __todoist_unused oauth-device-url' -l oauth-device-url -x -d "OAuth device code URL"
complete -c todoist -n '__todoist_at auth login; and __todoist_unused oauth-listen' -l oauth-listen -x -d "OAuth callback listen address"
complete -c todoist -n '__todoist_at auth login; and __todoist_unused oauth-redirect-uri' -l oauth-redirect-uri -x -d "OAuth redirect URI"

# profile
complete -c todoist -f -n '__todoist_needs_command profile' -a '` + completionWordsProfile + `'

# Only filter option names. Keep the argument mode active while typing
# values, even if an option was entered again by hand.
function __todoist_unused
    set -l current (commandline -ct)
    string match -q -- '-*' "$current"; or return 0
    string match -q -- '*=*' "$current"; and return 0

    set -l words (commandline -opc)
    set -e words[1]
    string match -qr -- "^--?$argv[1](=|\z)" $words; or return 0

    set -l line (commandline -pc | string collect)
    if string match -qr '[\n\\\\]' -- "$line"
        set -l parsed (__todoist_multiline_words "$line" $words | string split0)
        set -q parsed[1]; or return 0
        set words $parsed
    end
    while set -q words[1]
        set -l word "$words[1]"
        set -e words[1]
        switch "$word"
            case --
                break
            case --progress-jsonl
                if set -q words[1]; and not string match -q -- '-*' "$words[1]"
                    set -e words[1]
                end
            case --profile --config --base-url --timeout --task-output-version
                set -e words[1]
            case "-$argv[1]=*" "--$argv[1]=*"
                return 1
            case "-$argv[1]" "--$argv[1]"
                not set -q words[1]
                return $status
            case '-*'
                if contains -- (string replace -r '^--?' '' -- "$word") ` + completionValueFlags + `
                    set -e words[1]
                end
        end
    end
    return 0
end

# task
complete -c todoist -f -n '__todoist_needs_command task' -a '` + completionWordsTask + `'
complete -c todoist -n '__todoist_at task list ls view show update move complete reschedule reopen delete rm del; and __todoist_unused id' -l id -x
complete -c todoist -n '__todoist_at task list ls move complete; and __todoist_unused filter' -l filter -x
complete -c todoist -n '__todoist_at task list ls add update move; and __todoist_unused project' -l project -x
complete -c todoist -n '__todoist_at task list ls add move; and __todoist_unused section' -l section -x
complete -c todoist -n '__todoist_at task list ls add move; and __todoist_unused parent' -l parent -x
complete -c todoist -n '__todoist_at task list ls; and __todoist_unused label' -l label -x
complete -c todoist -n '__todoist_at task add update' -l label -x
complete -c todoist -n '__todoist_at task list ls; and __todoist_unused cursor' -l cursor -x
complete -c todoist -n '__todoist_at task list ls; and __todoist_unused limit' -l limit -x
complete -c todoist -n '__todoist_at task list ls; and __todoist_unused since' -l since -x
complete -c todoist -n '__todoist_at task list ls; and __todoist_unused until' -l until -x
complete -c todoist -n '__todoist_at task list ls; and __todoist_unused truncate-width' -l truncate-width -x
complete -c todoist -n '__todoist_at task list ls' -l all -l all-projects -l completed -l wide
complete -c todoist -n '__todoist_at task list ls; and __todoist_unused completed-by' -l completed-by -x -a 'completion due'
complete -c todoist -n '__todoist_at task list ls; and __todoist_unused preset' -l preset -x -a 'today overdue next7'
complete -c todoist -n '__todoist_at task list ls view show; and __todoist_unused sort' -l sort -x -a 'due deadline priority added updated completed content order none'
complete -c todoist -n '__todoist_at task list ls view show; and __todoist_unused sort-order' -l sort-order -x -a 'asc desc'
complete -c todoist -n '__todoist_at task view show' -l full -l include-children
complete -c todoist -n '__todoist_at task add' -l quick
complete -c todoist -n '__todoist_at task add update' -l natural -l reference
complete -c todoist -n '__todoist_at task add update; and __todoist_unused content' -l content -x
complete -c todoist -n '__todoist_at task add update; and __todoist_unused description' -l description -x
complete -c todoist -n '__todoist_at task add update; and __todoist_unused due' -l due -x
complete -c todoist -n '__todoist_at task add update; and __todoist_unused due-lang' -l due-lang -x
complete -c todoist -n '__todoist_at task add update; and __todoist_unused duration' -l duration -x
complete -c todoist -n '__todoist_at task add update; and __todoist_unused deadline' -l deadline -x
complete -c todoist -n '__todoist_at task add update; and __todoist_unused assignee' -l assignee -x
complete -c todoist -n '__todoist_at task add update; and __todoist_unused order' -l order -x
complete -c todoist -n '__todoist_at task add update; and __todoist_unused duration-unit' -l duration-unit -x -a 'minute day'
complete -c todoist -n '__todoist_at task add update; and __todoist_unused priority' -l priority -x -a '1\tp4 2\tp3 3\tp2 4\tp1 p1\tHighest p2\tAPI\ 3 p3\tAPI\ 2 p4\tLowest'
complete -c todoist -n '__todoist_at add; and __todoist_unused priority' -l priority -x -a '1\tp4 2\tp3 3\tp2 4\tp1 p1\tHighest p2\tAPI\ 3 p3\tAPI\ 2 p4\tLowest'
complete -c todoist -n '__todoist_at task add update reschedule; and __todoist_unused due-date' -l due-date -x
complete -c todoist -n '__todoist_at task add update reschedule; and __todoist_unused due-datetime' -l due-datetime -x
complete -c todoist -n '__todoist_at task reschedule; and __todoist_unused due-local-datetime' -l due-local-datetime -x
complete -c todoist -n '__todoist_at task update' -l clear-due -l clear-deadline -l clear-labels -l clear-assignee -l clear-description
complete -c todoist -n '__todoist_at task move' -l clear-parent -l clear-section
complete -c todoist -n '__todoist_at task complete' -l forever
complete -c todoist -n '__todoist_at task move complete delete rm del' -l yes

# project
complete -c todoist -f -n '__todoist_needs_command project' -a '` + completionWordsProject + `'
complete -c todoist -n '__todoist_at project list ls' -l archived
complete -c todoist -n '__todoist_at project list ls collaborators' -l all
complete -c todoist -n '__todoist_at project list ls collaborators; and __todoist_unused cursor' -l cursor -x
complete -c todoist -n '__todoist_at project list ls collaborators; and __todoist_unused limit' -l limit -x
complete -c todoist -n '__todoist_at project view show browse collaborators update move archive unarchive delete rm del; and __todoist_unused id' -l id -x
complete -c todoist -n '__todoist_at project add create update' -l favorite
complete -c todoist -n '__todoist_at project add create update; and __todoist_unused name' -l name -x
complete -c todoist -n '__todoist_at project add create update; and __todoist_unused description' -l description -x
complete -c todoist -n '__todoist_at project add create update; and __todoist_unused color' -l color -x
complete -c todoist -n '__todoist_at project add create update; and __todoist_unused view' -l view -x
complete -c todoist -n '__todoist_at project add create; and __todoist_unused parent' -l parent -x
complete -c todoist -n '__todoist_at project add create; and __todoist_unused workspace' -l workspace -x
complete -c todoist -n '__todoist_at project move' -l to-personal -l yes
complete -c todoist -n '__todoist_at project move; and __todoist_unused to-workspace' -l to-workspace -x
complete -c todoist -n '__todoist_at project move; and __todoist_unused visibility' -l visibility -x -a 'restricted team public'

# workspace
complete -c todoist -f -n '__todoist_needs_command workspace' -a '` + completionWordsWorkspace + `'

# filter
complete -c todoist -f -n '__todoist_needs_command filter' -a '` + completionWordsFilter + `'
complete -c todoist -n '__todoist_at filter show; and __todoist_unused sort' -l sort -x -a 'due deadline priority added updated completed content order none'
complete -c todoist -n '__todoist_at filter show; and __todoist_unused sort-order' -l sort-order -x -a 'asc desc'
complete -c todoist -n '__todoist_at filter add update; and __todoist_unused name' -l name -x
complete -c todoist -n '__todoist_at filter add update; and __todoist_unused query' -l query -x
complete -c todoist -n '__todoist_at filter add update; and __todoist_unused color' -l color -x
complete -c todoist -n '__todoist_at filter add update' -l favorite
complete -c todoist -n '__todoist_at filter update' -l unfavorite
complete -c todoist -n '__todoist_at filter update delete rm del; and __todoist_unused id' -l id -x
complete -c todoist -n '__todoist_at filter delete rm del' -l yes

# section
complete -c todoist -f -n '__todoist_needs_command section' -a '` + completionWordsSection + `'
complete -c todoist -n '__todoist_at section list ls' -l all
complete -c todoist -n '__todoist_at section list ls; and __todoist_unused cursor' -l cursor -x
complete -c todoist -n '__todoist_at section list ls; and __todoist_unused limit' -l limit -x
complete -c todoist -n '__todoist_at section list ls add; and __todoist_unused project' -l project -x
complete -c todoist -n '__todoist_at section add update; and __todoist_unused name' -l name -x
complete -c todoist -n '__todoist_at section update delete rm del; and __todoist_unused id' -l id -x

# label
complete -c todoist -f -n '__todoist_needs_command label' -a '` + completionWordsLabel + `'
complete -c todoist -n '__todoist_at label list ls' -l all
complete -c todoist -n '__todoist_at label list ls; and __todoist_unused cursor' -l cursor -x
complete -c todoist -n '__todoist_at label list ls; and __todoist_unused limit' -l limit -x
complete -c todoist -n '__todoist_at label add update; and __todoist_unused name' -l name -x
complete -c todoist -n '__todoist_at label add update; and __todoist_unused color' -l color -x
complete -c todoist -n '__todoist_at label add update; and __todoist_unused order' -l order -x
complete -c todoist -n '__todoist_at label add update' -l favorite
complete -c todoist -n '__todoist_at label update' -l unfavorite
complete -c todoist -n '__todoist_at label update delete rm del; and __todoist_unused id' -l id -x

# comment
complete -c todoist -f -n '__todoist_needs_command comment' -a '` + completionWordsComment + `'
complete -c todoist -n '__todoist_at comment list ls' -l all
complete -c todoist -n '__todoist_at comment list ls; and __todoist_unused cursor' -l cursor -x
complete -c todoist -n '__todoist_at comment list ls; and __todoist_unused limit' -l limit -x
complete -c todoist -n '__todoist_at comment list ls add; and __todoist_unused task' -l task -x
complete -c todoist -n '__todoist_at comment list ls add; and __todoist_unused project' -l project -x
complete -c todoist -n '__todoist_at comment add update; and __todoist_unused content' -l content -x
complete -c todoist -n '__todoist_at comment update delete rm del; and __todoist_unused id' -l id -x

# reminder
complete -c todoist -f -n '__todoist_needs_command reminder' -a '` + completionWordsReminder + `'
complete -c todoist -n '__todoist_at reminder list ls add; and __todoist_unused task' -l task -x
complete -c todoist -n '__todoist_at reminder add update; and __todoist_unused before' -l before -x
complete -c todoist -n '__todoist_at reminder add update; and __todoist_unused at' -l at -x
complete -c todoist -n '__todoist_at reminder update delete rm del; and __todoist_unused id' -l id -x
complete -c todoist -n '__todoist_at reminder delete rm del' -l yes

# notification
complete -c todoist -f -n '__todoist_needs_command notification' -a '` + completionWordsNotification + `'
complete -c todoist -n '__todoist_at notification list ls; and __todoist_unused type' -l type -x
complete -c todoist -n '__todoist_at notification list ls; and __todoist_unused limit' -l limit -x
complete -c todoist -n '__todoist_at notification list ls; and __todoist_unused offset' -l offset -x
complete -c todoist -n '__todoist_at notification list ls' -l unread -l read
complete -c todoist -n '__todoist_at notification view accept reject read unread; and __todoist_unused id' -l id -x
complete -c todoist -n '__todoist_at notification read' -l all -l yes

# activity
complete -c todoist -n '__todoist_at activity; and __todoist_unused since' -l since -x
complete -c todoist -n '__todoist_at activity; and __todoist_unused until' -l until -x
complete -c todoist -n '__todoist_at activity; and __todoist_unused type' -l type -x
complete -c todoist -n '__todoist_at activity; and __todoist_unused event' -l event -x
complete -c todoist -n '__todoist_at activity; and __todoist_unused project' -l project -x
complete -c todoist -n '__todoist_at activity; and __todoist_unused by' -l by -x
complete -c todoist -n '__todoist_at activity; and __todoist_unused limit' -l limit -x
complete -c todoist -n '__todoist_at activity; and __todoist_unused cursor' -l cursor -x
complete -c todoist -n '__todoist_at activity' -l all

# stats
complete -c todoist -n '__fish_seen_subcommand_from stats'
complete -c todoist -f -n '__todoist_needs_command stats' -a '` + completionWordsStats + `'
complete -c todoist -n '__todoist_at stats goals; and __todoist_unused daily' -l daily -x
complete -c todoist -n '__todoist_at stats goals; and __todoist_unused weekly' -l weekly -x
complete -c todoist -n '__todoist_at stats vacation' -l on -l off

# settings
complete -c todoist -f -n '__todoist_needs_command settings' -a '` + completionWordsSettings + `'
complete -c todoist -n '__todoist_at settings update; and __todoist_unused timezone' -l timezone -x
complete -c todoist -n '__todoist_at settings update; and __todoist_unused auto-reminder' -l auto-reminder -x
complete -c todoist -n '__todoist_at settings update; and __todoist_unused start-page' -l start-page -x
complete -c todoist -n '__todoist_at settings update; and __todoist_unused time-format' -l time-format -x -a '12 12h 24 24h'
complete -c todoist -n '__todoist_at settings update; and __todoist_unused date-format' -l date-format -x -a 'us mm-dd-yyyy mdy intl dd-mm-yyyy dmy'
complete -c todoist -n '__todoist_at settings update; and __todoist_unused start-day' -l start-day -x -a 'monday tuesday wednesday thursday friday saturday sunday mon tue wed thu fri sat sun'
complete -c todoist -n '__todoist_at settings update; and __todoist_unused next-week' -l next-week -x -a 'monday tuesday wednesday thursday friday saturday sunday mon tue wed thu fri sat sun'
complete -c todoist -n '__todoist_at settings update; and __todoist_unused theme' -l theme -x -a 'todoist dark moonstone tangerine kale blueberry lavender raspberry'
complete -c todoist -n '__todoist_at settings update; and __todoist_unused reminder-push' -l reminder-push -x -a 'true on yes 1 false off no 0'
complete -c todoist -n '__todoist_at settings update; and __todoist_unused reminder-desktop' -l reminder-desktop -x -a 'true on yes 1 false off no 0'
complete -c todoist -n '__todoist_at settings update; and __todoist_unused reminder-email' -l reminder-email -x -a 'true on yes 1 false off no 0'
complete -c todoist -n '__todoist_at settings update; and __todoist_unused completed-sound-desktop' -l completed-sound-desktop -x -a 'true on yes 1 false off no 0'
complete -c todoist -n '__todoist_at settings update; and __todoist_unused completed-sound-mobile' -l completed-sound-mobile -x -a 'true on yes 1 false off no 0'

# inbox
complete -c todoist -f -n '__todoist_needs_command inbox' -a '` + completionWordsInbox + `'
complete -c todoist -n '__todoist_at inbox; and __todoist_unused sort' -l sort -x -a 'due deadline priority added updated completed content order none'
complete -c todoist -n '__todoist_at inbox; and __todoist_unused sort-order' -l sort-order -x -a 'asc desc'
complete -c todoist -n '__todoist_at inbox; and __todoist_unused content' -l content -x
complete -c todoist -n '__todoist_at inbox; and __todoist_unused description' -l description -x
complete -c todoist -n '__todoist_at inbox; and __todoist_unused section' -l section -x
complete -c todoist -n '__todoist_at inbox' -l label -x
complete -c todoist -n '__todoist_at inbox; and __todoist_unused due' -l due -x
complete -c todoist -n '__todoist_at inbox; and __todoist_unused due-date' -l due-date -x
complete -c todoist -n '__todoist_at inbox; and __todoist_unused due-datetime' -l due-datetime -x
complete -c todoist -n '__todoist_at inbox; and __todoist_unused due-lang' -l due-lang -x
complete -c todoist -n '__todoist_at inbox; and __todoist_unused duration' -l duration -x
complete -c todoist -n '__todoist_at inbox; and __todoist_unused deadline' -l deadline -x
complete -c todoist -n '__todoist_at inbox; and __todoist_unused assignee' -l assignee -x
complete -c todoist -n '__todoist_at inbox; and __todoist_unused priority' -l priority -x -a '1 2 3 4'
complete -c todoist -n '__todoist_at inbox; and __todoist_unused duration-unit' -l duration-unit -x -a 'minute day'

# review
complete -c todoist -n '__todoist_at review; and __todoist_unused filter' -l filter -x
complete -c todoist -n '__todoist_at review; and __todoist_unused out' -l out -r -F

# today
complete -c todoist -n '__todoist_at today; and __todoist_unused sort' -l sort -x -a 'due deadline priority added updated completed content order none'
complete -c todoist -n '__todoist_at today; and __todoist_unused sort-order' -l sort-order -x -a 'asc desc'

# completed
complete -c todoist -n '__todoist_at completed; and __todoist_unused completed-by' -l completed-by -x -a 'completion due'
complete -c todoist -n '__todoist_at completed; and __todoist_unused since' -l since -x
complete -c todoist -n '__todoist_at completed; and __todoist_unused until' -l until -x
complete -c todoist -n '__todoist_at completed; and __todoist_unused project' -l project -x
complete -c todoist -n '__todoist_at completed; and __todoist_unused section' -l section -x
complete -c todoist -n '__todoist_at completed; and __todoist_unused filter' -l filter -x
complete -c todoist -n '__todoist_at completed; and __todoist_unused cursor' -l cursor -x
complete -c todoist -n '__todoist_at completed; and __todoist_unused limit' -l limit -x
complete -c todoist -n '__todoist_at completed' -l all -l wide
complete -c todoist -n '__todoist_at completed; and __todoist_unused sort' -l sort -x -a 'due deadline priority added updated completed content order none'
complete -c todoist -n '__todoist_at completed; and __todoist_unused sort-order' -l sort-order -x -a 'asc desc'

# upcoming
complete -c todoist -n '__todoist_at upcoming; and __todoist_unused days' -l days -x
complete -c todoist -n '__todoist_at upcoming; and __todoist_unused project' -l project -x
complete -c todoist -n '__todoist_at upcoming; and __todoist_unused label' -l label -x
complete -c todoist -n '__todoist_at upcoming; and __todoist_unused truncate-width' -l truncate-width -x
complete -c todoist -n '__todoist_at upcoming' -l wide
complete -c todoist -n '__todoist_at upcoming; and __todoist_unused sort' -l sort -x -a 'due deadline priority added updated completed content order none'
complete -c todoist -n '__todoist_at upcoming; and __todoist_unused sort-order' -l sort-order -x -a 'asc desc'

# add alias
complete -c todoist -n '__todoist_at add; and __todoist_unused content' -l content -x
complete -c todoist -n '__todoist_at add; and __todoist_unused project' -l project -x
complete -c todoist -n '__todoist_at add; and __todoist_unused section' -l section -x
complete -c todoist -n '__todoist_at add' -l label -x
complete -c todoist -n '__todoist_at add; and __todoist_unused due' -l due -x
complete -c todoist -n '__todoist_at add' -l strict

# agent
complete -c todoist -f -n '__todoist_needs_command agent' -a '` + completionWordsAgent + `'
complete -c todoist -f -n '__todoist_needs_command agent schedule' -a '` + completionWordsAgentSchedule + `'
complete -c todoist -n '__todoist_at agent apply run schedule; and __todoist_unused confirm' -l confirm -x
complete -c todoist -n '__todoist_at agent run schedule; and __todoist_unused instruction' -l instruction -x
complete -c todoist -n '__todoist_at agent plan apply run schedule; and __todoist_unused plan-version' -l plan-version -x
complete -c todoist -n '__todoist_at agent plan apply run schedule' -l context-project -x
complete -c todoist -n '__todoist_at agent plan apply run schedule' -l context-label -x
complete -c todoist -n '__todoist_at agent plan apply run schedule; and __todoist_unused context-completed' -l context-completed -x
complete -c todoist -n '__todoist_at agent plan run; and __todoist_unused out' -l out -r -F
complete -c todoist -n '__todoist_at agent plan apply run schedule; and __todoist_unused planner' -l planner -r -F
complete -c todoist -n '__todoist_at agent apply run schedule; and __todoist_unused policy' -l policy -r -F
complete -c todoist -n '__todoist_at agent apply run schedule; and __todoist_unused plan' -l plan -r -F
complete -c todoist -n '__todoist_at agent apply run schedule; and __todoist_unused on-error' -l on-error -x -a 'fail continue'

# skill
complete -c todoist -f -n '__todoist_needs_command skill' -a '` + completionWordsSkill + `'
complete -c todoist -f -n '__todoist_needs_command --target skill install list update uninstall' -a '` + completionSkillTargets + `'
complete -c todoist -n '__todoist_at skill; and __todoist_unused scope' -l scope -x -a 'local global'
complete -c todoist -n '__todoist_at skill; and __todoist_unused path' -l path -r -a '(__fish_complete_directories)'
complete -c todoist -n '__todoist_at skill update' -l backup
complete -c todoist -n '__todoist_at skill uninstall' -l keep-modified

# doctor
complete -c todoist -n '__todoist_at doctor' -l strict

# schema
complete -c todoist -n '__todoist_at schema; and __todoist_unused name' -l name -x

# planner
complete -c todoist -n '__todoist_at planner; or __todoist_at agent planner' -l set
complete -c todoist -n '__todoist_at planner; and __todoist_unused cmd' -l cmd -r -F
complete -c todoist -n '__todoist_at agent planner; and __todoist_unused cmd' -l cmd -r -F

# completion helper
complete -c todoist -f -n '__todoist_needs_command completion' -a '` + completionWordsCompletion + `'
complete -c todoist -f -n '__todoist_needs_command --target completion install uninstall' -a 'bash zsh fish powershell pwsh'
`
