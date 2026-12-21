package plugins

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"

	"github.com/rakeshavasarala/jf9s/internal/config"
	"github.com/rakeshavasarala/tui9s/plugin"
)

//go:embed defaults.yaml
var defaults []byte

func Defaults() []byte { return defaults }

func Env(ctx config.Context) (map[string]string, error) {
	if !ctx.FromJF {
		return nil, fmt.Errorf("plugin needs a jf CLI context; %s exists only in jf9s config", ctx.ID)
	}
	if ctx.ID == "" {
		return nil, fmt.Errorf("plugin needs a jf CLI context")
	}
	return map[string]string{"JFROG_CLI_SERVER_ID": ctx.ID}, nil
}

func AppVarNames() []string {
	return []string{"URL", "ARTIFACTORY_URL", "XRAY_URL"}
}

func AppVars(ctx config.Context) map[string]string {
	return map[string]string{
		"URL":             ctx.URL,
		"ARTIFACTORY_URL": ctx.ArtifactoryURL,
		"XRAY_URL":        ctx.XrayURL,
	}
}

func Audit(e plugin.PluginAuditEntry) {
	path := config.AuditLogFile()
	if path == "" {
		return
	}
	_ = os.MkdirAll(filepath.Dir(path), 0o700)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer func() { _ = f.Close() }()
	_, _ = fmt.Fprintln(f, plugin.FormatAudit(e))
}
