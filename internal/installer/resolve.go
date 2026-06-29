package installer

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type resolver struct {
	// toolQuery runs a command to ask the tool where its config lives.
	// Returns empty string if the tool is not installed or doesn't support it.
	toolQuery func() string
	// candidates are checked in order; first existing path wins.
	candidates []string
	// defaultPath is used when nothing else is found.
	defaultPath string
}

var resolvers = map[string]resolver{
	"nvim": {
		toolQuery: func() string {
			out, err := exec.Command("nvim", "--headless", "-c", "echo stdpath('config')", "+qa").CombinedOutput()
			if err != nil {
				return ""
			}
			return strings.TrimSpace(string(out))
		},
		defaultPath: filepath.Join(home(), ".config", "nvim"),
	},
	"zellij": {
		candidates:  []string{filepath.Join(home(), ".config", "zellij")},
		defaultPath: filepath.Join(home(), ".config", "zellij"),
	},
	"wezterm": {
		candidates: []string{
			filepath.Join(home(), ".wezterm.lua"),
			filepath.Join(home(), ".config", "wezterm", "wezterm.lua"),
		},
		defaultPath: filepath.Join(home(), ".wezterm.lua"),
	},
	"starship": {
		toolQuery: func() string {
			return os.Getenv("STARSHIP_CONFIG")
		},
		candidates:  []string{filepath.Join(home(), ".config", "starship.toml")},
		defaultPath: filepath.Join(home(), ".config", "starship.toml"),
	},
}

// Resolve returns the destination path for a named config.
// Returns empty string if the config is unknown.
func Resolve(name string) string {
	r, ok := resolvers[name]
	if !ok {
		return filepath.Join(home(), ".config", name)
	}

	if r.toolQuery != nil {
		if p := r.toolQuery(); p != "" {
			return p
		}
	}

	for _, p := range r.candidates {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}

	return r.defaultPath
}

func home() string {
	h, _ := os.UserHomeDir()
	return h
}
