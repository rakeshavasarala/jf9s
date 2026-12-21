package config

import (
	"os"
	"path/filepath"

	tui "github.com/rakeshavasarala/tui9s/config"
)

var paths = tui.NewPaths("jf9s")

func expandHome(p string) string { return tui.ExpandHome(p) }

func homeDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "."
	}
	return home
}

// ConfigDir returns ~/.config/jf9s, honouring XDG_CONFIG_HOME.
func ConfigDir() string { return paths.ConfigDir() }

// StateDir returns ~/.local/state/jf9s, honouring XDG_STATE_HOME.
func StateDir() string { return paths.StateDir() }

func ConfigFile() string { return paths.ConfigFile() }

func HotkeysFile() string { return paths.HotkeysFile() }

func DefaultLogFile() string { return paths.DefaultLogFile() }

func AuditLogFile() string { return paths.AuditLogFile() }

// JFCLIConfigPath returns the jf CLI config path.
func JFCLIConfigPath() string {
	if dir := os.Getenv("JFROG_CLI_HOME_DIR"); dir != "" {
		return filepath.Join(dir, "jfrog-cli.conf.v6")
	}
	return filepath.Join(homeDir(), ".jfrog", "jfrog-cli.conf.v6")
}
