package cli

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"unicode"

	apprefs "github.com/agisilaos/todoist-cli/internal/app/refs"
)

type viewTarget struct {
	Command string
	Args    []string
}

func viewCommand(ctx *Context, args []string) error {
	raw, help, err := parseViewArgs(args)
	if err != nil {
		return &CodeError{Code: exitUsage, Err: err}
	}
	if help {
		printViewHelp(ctx.Stdout)
		return nil
	}
	if raw == "" {
		return &CodeError{Code: exitUsage, Err: errors.New("view requires a Todoist URL")}
	}
	target, err := resolveViewTarget(raw, ctx)
	if err != nil {
		return &CodeError{Code: exitUsage, Err: err}
	}
	return dispatchViewTarget(ctx, target)
}

func parseViewArgs(args []string) (string, bool, error) {
	fs := newFlagSet("view")
	var help bool
	bindHelpFlag(fs, &help)
	if err := parseFlagSetInterspersed(fs, args); err != nil {
		return "", false, err
	}
	if !help && fs.NArg() > 1 {
		return "", false, errors.New("view accepts one Todoist URL")
	}
	return fs.Arg(0), help, nil
}

func dispatchViewTarget(ctx *Context, target viewTarget) error {
	switch target.Command {
	case "task":
		return taskCommand(ctx, target.Args)
	case "project":
		return projectCommand(ctx, target.Args)
	case "filter":
		return filterCommand(ctx, target.Args)
	case "today":
		return todayCommand(ctx, target.Args)
	case "upcoming":
		return upcomingCommand(ctx, target.Args)
	case "completed":
		return completedCommand(ctx, target.Args)
	case "settings":
		return settingsCommand(ctx, target.Args)
	case "activity":
		return activityCommand(ctx, target.Args)
	default:
		return &CodeError{Code: exitUsage, Err: fmt.Errorf("unsupported view target: %s", target.Command)}
	}
}

func resolveViewTarget(raw string, ctx *Context) (viewTarget, error) {
	if parsed, ok := apprefs.ParseTodoistEntityURL(raw); ok {
		switch parsed.Entity {
		case "task":
			return viewTarget{Command: "task", Args: []string{"view", "id:" + parsed.ID}}, nil
		case "project":
			ref, err := resolveProjectRefFromURL(ctx, raw, parsed.ID)
			if err != nil {
				return viewTarget{}, err
			}
			return viewTarget{Command: "project", Args: []string{"view", ref}}, nil
		case "filter":
			return viewTarget{Command: "filter", Args: []string{"show", "id:" + parsed.ID}}, nil
		case "label":
			name, err := resolveLabelNameByID(ctx, parsed.ID)
			if err != nil {
				return viewTarget{}, err
			}
			return viewTarget{Command: "task", Args: []string{"list", "--label", name}}, nil
		default:
			return viewTarget{}, fmt.Errorf("unsupported Todoist entity URL: %s", parsed.Entity)
		}
	}

	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return viewTarget{}, fmt.Errorf("invalid URL")
	}
	host := strings.ToLower(strings.TrimPrefix(u.Hostname(), "www."))
	if host != "app.todoist.com" {
		return viewTarget{}, fmt.Errorf("unsupported URL host: %s", u.Hostname())
	}
	switch strings.Trim(u.Path, "/") {
	case "app/inbox":
		return viewTarget{Command: "task", Args: []string{"list"}}, nil
	case "app/today":
		return viewTarget{Command: "today", Args: nil}, nil
	case "app/upcoming":
		return viewTarget{Command: "upcoming", Args: nil}, nil
	case "app/completed":
		return viewTarget{Command: "completed", Args: nil}, nil
	case "app/settings":
		return viewTarget{Command: "settings", Args: []string{"view"}}, nil
	case "app/activity":
		return viewTarget{Command: "activity", Args: nil}, nil
	default:
		return viewTarget{}, fmt.Errorf("unsupported Todoist URL path: %s", u.Path)
	}
}

func resolveProjectRefFromURL(ctx *Context, rawURL, parsedID string) (string, error) {
	if err := ensureClient(ctx); err != nil {
		return "", err
	}
	projects, err := projectSnapshot(ctx)
	if err != nil {
		return "", err
	}
	for i := range projects {
		if projects[i].ID == parsedID {
			return "id:" + parsedID, nil
		}
	}

	slug := projectURLSlug(rawURL)
	if slug == "" {
		return "id:" + parsedID, nil
	}
	match := -1
	for i := range projects {
		name := projects[i].Name
		// Most unrelated names differ at the first ASCII letter.
		if len(name) > 0 {
			first := name[0] | ('a' - 'A')
			if first >= 'a' && first <= 'z' && first != slug[0] {
				continue
			}
		}
		if matchesProjectSlug(name, slug) {
			if match >= 0 {
				return "id:" + parsedID, nil
			}
			match = i
		}
	}
	if match >= 0 {
		return projects[match].Name, nil
	}
	return "id:" + parsedID, nil
}

func projectURLSlug(rawURL string) string {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return ""
	}
	path, ok := strings.CutPrefix(strings.Trim(u.Path, "/"), "app/project/")
	if !ok {
		return ""
	}
	segment, _, _ := strings.Cut(path, "/")
	slug := strings.ToLower(strings.TrimSpace(segment))
	// Strip only a final dash followed by one or more ASCII digits.
	if i := strings.LastIndexByte(slug, '-'); i >= 0 && i+1 < len(slug) && strings.TrimLeft(slug[i+1:], "0123456789") == "" {
		slug = slug[:i]
	}
	return strings.Trim(slug, "-")
}

// Compare the lowercase ASCII slug directly. Delay emitting a separator
// until another letter or digit follows it, dropping leading and trailing runs.
func matchesProjectSlug(name, slug string) bool {
	pos := 0
	separator := false
	for _, r := range name {
		if r >= 'A' && r <= 'Z' {
			r += 'a' - 'A'
		} else if r > unicode.MaxASCII {
			// Some non-ASCII letters lowercase to ASCII, including the Kelvin sign.
			r = unicode.ToLower(r)
		}
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9') {
			separator = pos > 0
			continue
		}
		if separator {
			if pos >= len(slug) || slug[pos] != '-' {
				return false
			}
			pos++
			separator = false
		}
		if pos >= len(slug) || slug[pos] != byte(r) {
			return false
		}
		pos++
	}
	return pos == len(slug)
}

func resolveLabelNameByID(ctx *Context, id string) (string, error) {
	if err := ensureClient(ctx); err != nil {
		return "", err
	}
	labels, err := labelSnapshot(ctx)
	if err != nil {
		return "", err
	}
	for _, label := range labels {
		if label.ID == id {
			return label.Name, nil
		}
	}
	return "", fmt.Errorf("label %q not found", id)
}

func printViewHelp(out interface{ Write([]byte) (int, error) }) {
	fmt.Fprint(out, `Usage:
  todoist view <url>

Notes:
  - Opens Todoist web URLs via equivalent CLI commands.
  - Supported entity URLs: task, project, label, filter.
  - Supported page URLs: inbox, today, upcoming, completed, settings, activity.

Examples:
  todoist view https://app.todoist.com/app/task/call-mom-6f3qg8mgqp99mFVJ
  todoist view https://app.todoist.com/app/project/home-2203306141
  todoist view https://app.todoist.com/app/settings
`)
}
