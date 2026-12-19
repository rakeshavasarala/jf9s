package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestResolveURLBasicAndToken(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("JFROG_CLI_HOME_DIR", dir)
	t.Setenv("JF9S_ACCESS_TOKEN", "tok")
	t.Setenv("JF9S_USER", "")
	t.Setenv("JF9S_PASSWORD", "")
	res, err := Resolve(Options{URL: "https://acme.jfrog.io", ReadOnly: true})
	require.NoError(t, err)
	require.Equal(t, "flag", res.Current.ID)
	require.Equal(t, "token", res.Current.AuthType())
	require.True(t, res.Current.ReadOnly)
	require.Equal(t, "https://acme.jfrog.io/artifactory/", res.Current.ArtifactoryURL)

	t.Setenv("JF9S_ACCESS_TOKEN", "")
	t.Setenv("JF9S_USER", "admin")
	t.Setenv("JF9S_PASSWORD", "password")
	res, err = Resolve(Options{URL: "http://localhost:8082"})
	require.NoError(t, err)
	require.Equal(t, "basic", res.Current.AuthType())
}

func TestResolveFromJFCLIAndSave(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("XDG_STATE_HOME", dir)
	t.Setenv("JFROG_CLI_HOME_DIR", dir)
	src, err := os.ReadFile(filepath.Join("..", "..", "testdata", "config", "jfrog-cli.conf.v6"))
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "jfrog-cli.conf.v6"), src, 0o600))
	cfgSrc, err := os.ReadFile(filepath.Join("..", "..", "testdata", "config", "jf9s.yaml"))
	require.NoError(t, err)
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "jf9s"), 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "jf9s", "config.yaml"), cfgSrc, 0o600))

	res, err := Resolve(Options{})
	require.NoError(t, err)
	require.Equal(t, "acme-prod", res.Current.ID)
	require.NotEmpty(t, res.Contexts)

	res, err = Resolve(Options{ContextID: "extra"})
	require.NoError(t, err)
	require.Equal(t, "extra", res.Current.ID)
	require.True(t, res.Current.ReadOnly)

	_, ok := FindContext(res.Contexts, "extra")
	require.True(t, ok)

	path := filepath.Join(dir, "jf9s", "saved.yaml")
	require.NoError(t, SaveFile(path, res.File))
	loaded, err := LoadFile(path)
	require.NoError(t, err)
	require.Equal(t, "acme-prod", loaded.JF9s.CurrentContext)
}

func TestAuthTypesAndMissingFile(t *testing.T) {
	require.Equal(t, "tokenCommand", Context{TokenCommand: []string{"echo"}}.AuthType())
	require.Equal(t, "mTLS", Context{ClientCert: "c"}.AuthType())
	require.Equal(t, "unavailable", Context{DisabledReason: "x"}.AuthType())
	require.Equal(t, "none", Context{}.AuthType())
	cfg, err := LoadFile(filepath.Join(t.TempDir(), "missing.yaml"))
	require.NoError(t, err)
	require.Equal(t, "repos", cfg.JF9s.UI.DefaultView)
	_, _, err = LoadJFCLI(filepath.Join(t.TempDir(), "nope"), false)
	require.NoError(t, err)
	require.Equal(t, HotkeysFile(), filepath.Join(ConfigDir(), "hotkeys.yaml"))
	require.Contains(t, AuditLogFile(), "audit.log")
	require.False(t, JFAvailable() && JFVersion() == "never")
}
