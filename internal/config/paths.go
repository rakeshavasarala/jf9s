package config

import (
	"os"
	"path/filepath"
	"strings"
)

func expandHome(p string) string {
	if p == "" {
		return p
	}
	if p == "~" {
		home, err := os.UserHomeDir()
		if err != nil {
			return p
		}
		return home
	}
	if strings.HasPrefix(p, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return p
		}
		return filepath.Join(home, p[2:])
	}
	return p
}

func homeDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "."
	}
	return home
}

// ConfigDir returns ~/.config/jf9s, honouring XDG_CONFIG_HOME.
func ConfigDir() string {
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "jf9s")
	}
	return filepath.Join(homeDir(), ".config", "jf9s")
}

// StateDir returns ~/.local/state/jf9s, honouring XDG_STATE_HOME.
func StateDir() string {
	if xdg := os.Getenv("XDG_STATE_HOME"); xdg != "" {
		return filepath.Join(xdg, "jf9s")
	}
	return filepath.Join(homeDir(), ".local", "state", "jf9s")
}

func ConfigFile() string {
	return filepath.Join(ConfigDir(), "config.yaml")
}

func HotkeysFile() string {
	return filepath.Join(ConfigDir(), "hotkeys.yaml")
}

func DefaultLogFile() string {
	return filepath.Join(StateDir(), "jf9s.log")
}

func AuditLogFile() string {
	return filepath.Join(StateDir(), "audit.log")
}

// JFCLIConfigPath returns the jf CLI config path.
func JFCLIConfigPath() string {
	if dir := os.Getenv("JFROG_CLI_HOME_DIR"); dir != "" {
		return filepath.Join(dir, "jfrog-cli.conf.v6")
	}
	return filepath.Join(homeDir(), ".jfrog", "jfrog-cli.conf.v6")
}
