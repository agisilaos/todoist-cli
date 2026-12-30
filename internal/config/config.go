package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const (
	defaultConfigFile      = "config.json"
	defaultCredentialsFile = "credentials.json"
	projectConfigFile      = ".todoist.json"
)

type Config struct {
	CredentialStore    string   `json:"credential_store,omitempty"`
	BaseURL            string   `json:"base_url"`
	TimeoutSeconds     int      `json:"timeout_seconds"`
	DefaultProfile     string   `json:"default_profile"`
	DefaultInboxLabels []string `json:"default_inbox_labels"`
	DefaultInboxDue    string   `json:"default_inbox_due"`
	TableWidth         int      `json:"table_width"`
	PlannerCmd         string   `json:"planner_cmd"`
}

type Credentials struct {
	extra    map[string]json.RawMessage
	Profiles map[string]Credential `json:"profiles"`
}

type Credential struct {
	extra         map[string]json.RawMessage
	Token         string          `json:"token"`
	Authorization json.RawMessage `json:"authorization,omitempty"`
	Storage       json.RawMessage `json:"storage,omitempty"`
}

func DefaultUserConfigPath() (string, error) {
	return DefaultUserConfigPathWithEnv(os.Getenv)
}

// DefaultUserConfigPathWithEnv allows an invocation to select XDG configuration
// independently of the process environment. Home directory discovery is unchanged.
func DefaultUserConfigPathWithEnv(getenv func(string) string) (string, error) {
	xdg := getenv("XDG_CONFIG_HOME")
	if xdg == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		xdg = home + string(os.PathSeparator) + ".config"
	}
	// Do not clean link/.. before ResolveConfigPath can follow the link.
	return xdg + string(os.PathSeparator) + filepath.Join("todoist", defaultConfigFile), nil
}

func DefaultProjectConfigPath(cwd string) string {
	return filepath.Join(cwd, projectConfigFile)
}

// AnchorPath anchors a relative path to the physical working directory.
// Resolve only the base. Cleaning a supplied link/.. can select a different file.
func AnchorPath(path string) (string, error) {
	if filepath.IsAbs(path) {
		return path, nil
	}
	if filepath.VolumeName(path) != "" || (len(path) > 0 && os.IsPathSeparator(path[0])) {
		return filepath.Abs(path)
	}
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	base, err := filepath.EvalSymlinks(cwd)
	if err != nil {
		return "", err
	}
	if !os.IsPathSeparator(base[len(base)-1]) {
		base += string(os.PathSeparator)
	}
	return base + path, nil
}

// ResolveConfigPath keeps config reads and credential writes in the same
// directory. Resolve through the last parent step before filepath.Dir can
// discard a symlink. A missing suffix can still be created on first login.
func ResolveConfigPath(path string) (string, error) {
	parent, file := filepath.Split(path)
	if file == "" || file == "." || file == ".." {
		return "", errors.New("expected a configuration filename, not a directory")
	}
	for parent != "" {
		end := len(parent) - 1
		start := end
		for start > 0 && !os.IsPathSeparator(parent[start-1]) {
			start--
		}
		if parent[start:end] == ".." {
			prefix, err := AnchorPath(parent[:end])
			if err != nil {
				return "", err
			}
			resolved, err := filepath.EvalSymlinks(prefix)
			if err != nil {
				return "", err
			}
			// A symlink before .. can make the config reader and the
			// credential store select different directories. Do not silently
			// redirect commands that previously selected another profile.
			logical, err := filepath.Abs(parent[:end])
			if err != nil {
				return "", err
			}
			for _, candidate := range []string{logical, filepath.Clean(prefix)} {
				lexical, err := CanonicalDirectory(candidate)
				if err != nil {
					return "", err
				}
				if lexical != resolved {
					left, lerr := os.Stat(lexical)
					right, rerr := os.Stat(resolved)
					if lerr != nil || rerr != nil || !os.SameFile(left, right) {
						return "", fmt.Errorf("ambiguous configuration path across a symlink: reconcile %q and %q, then specify the verified physical config path", lexical, resolved)
					}
				}
			}
			return filepath.Join(resolved, path[len(parent):]), nil
		}
		parent = parent[:start]
	}
	return path, nil
}

func CredentialsPathFromConfig(configPath string) string {
	dir := filepath.Dir(configPath)
	return filepath.Join(dir, defaultCredentialsFile)
}

func LoadConfig(path string) (Config, bool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Config{}, false, nil
		}
		return Config{}, false, err
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, true, fmt.Errorf("parse config: %w", err)
	}
	return cfg, true, nil
}

func EnsureDir(path string) error {
	if path == "" || path == "." {
		return nil
	}
	return os.MkdirAll(path, 0o700)
}

func SaveConfig(path string, cfg Config) error {
	if err := EnsureDir(filepath.Dir(path)); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("encode config: %w", err)
	}
	return (SelectionDisk{}).Write(path, data)
}

func MergeConfig(base Config, override Config) Config {
	result := base
	if override.BaseURL != "" {
		result.BaseURL = override.BaseURL
	}
	if override.TimeoutSeconds > 0 {
		result.TimeoutSeconds = override.TimeoutSeconds
	}
	if override.DefaultProfile != "" {
		result.DefaultProfile = override.DefaultProfile
	}
	if len(override.DefaultInboxLabels) > 0 {
		result.DefaultInboxLabels = override.DefaultInboxLabels
	}
	if override.DefaultInboxDue != "" {
		result.DefaultInboxDue = override.DefaultInboxDue
	}
	if override.TableWidth > 0 {
		result.TableWidth = override.TableWidth
	}
	if override.PlannerCmd != "" {
		result.PlannerCmd = override.PlannerCmd
	}
	return result
}

// CanonicalDirectory resolves existing ancestors of an absolute directory,
// keeping missing trailing components for first-use paths.
func CanonicalDirectory(path string) (string, error) {
	real, err := filepath.EvalSymlinks(path)
	if err == nil {
		return real, nil
	}
	if !os.IsNotExist(err) {
		return "", err
	}
	parent := filepath.Dir(path)
	if parent == path {
		return "", err
	}
	real, err = CanonicalDirectory(parent)
	if err != nil {
		return "", err
	}
	return filepath.Join(real, filepath.Base(path)), nil
}
