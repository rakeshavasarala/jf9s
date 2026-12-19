package config

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func TestDurationAndPaths(t *testing.T) {
	var d Duration
	require.NoError(t, yaml.Unmarshal([]byte(`""`), &d))
	require.Equal(t, int64(0), int64(d.Duration))
	require.NoError(t, yaml.Unmarshal([]byte(`45s`), &d))
	out, err := d.MarshalYAML()
	require.NoError(t, err)
	require.Equal(t, "45s", out)
	zero := Duration{}
	out, err = zero.MarshalYAML()
	require.NoError(t, err)
	require.Equal(t, "", out)
	require.Error(t, yaml.Unmarshal([]byte(`nope`), &d))

	require.Equal(t, "", expandHome(""))
	home, err := os.UserHomeDir()
	require.NoError(t, err)
	require.Equal(t, home, expandHome("~"))
	require.Equal(t, filepath.Join(home, "x"), expandHome("~/x"))
	require.Equal(t, "/abs", expandHome("/abs"))
}

func TestJFCLIErrorsAndEnvServer(t *testing.T) {
	dir := t.TempDir()
	bad := filepath.Join(dir, "bad.json")
	require.NoError(t, os.WriteFile(bad, []byte("{"), 0o600))
	_, _, err := LoadJFCLI(bad, false)
	require.Error(t, err)

	src, err := os.ReadFile(filepath.Join("..", "..", "testdata", "config", "jfrog-cli.conf.v6"))
	require.NoError(t, err)
	path := filepath.Join(dir, "jfrog-cli.conf.v6")
	require.NoError(t, os.WriteFile(path, src, 0o600))
	t.Setenv("JFROG_CLI_SERVER_ID", "lab")
	ctxs, current, err := LoadJFCLI(path, false)
	require.NoError(t, err)
	require.Equal(t, "lab", current)
	require.Equal(t, "unavailable", ctxs[1].AuthType())

	_, err = DecodeExportToken("%%%")
	require.Error(t, err)
	_, err = DecodeExportToken("e30") // {}
	require.NoError(t, err)
}

func TestLoadFileErrorsAndDefaults(t *testing.T) {
	dir := t.TempDir()
	bad := filepath.Join(dir, "bad.yaml")
	require.NoError(t, os.WriteFile(bad, []byte(":"), 0o600))
	_, err := LoadFile(bad)
	require.Error(t, err)

	empty := filepath.Join(dir, "empty.yaml")
	require.NoError(t, os.WriteFile(empty, []byte("jf9s:\n  logFile: ~/logs/jf9s.log\n"), 0o600))
	cfg, err := LoadFile(empty)
	require.NoError(t, err)
	require.Equal(t, "info", cfg.JF9s.LogLevel)
	require.Equal(t, "default", cfg.JF9s.Skin)
	require.Contains(t, cfg.JF9s.LogFile, "logs/jf9s.log")

	err = SaveFile(filepath.Join(dir, "no-dir-file"), File{})
	require.NoError(t, err)
}

func TestFakeJFHelpers(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "jf")
	require.NoError(t, os.WriteFile(script, []byte("#!/bin/sh\necho 'jf version 2.80.0'\n"), 0o755))
	t.Setenv("PATH", dir)
	require.True(t, JFAvailable())
	require.Contains(t, JFVersion(), "2.80.0")
	require.NoError(t, UseJF("acme-prod"))
	require.NoError(t, PingJF("acme-prod"))

	src, err := os.ReadFile(filepath.Join("..", "..", "testdata", "config", "jfrog-cli.conf.v6"))
	require.NoError(t, err)
	path := filepath.Join(dir, "jfrog-cli.conf.v6")
	require.NoError(t, os.WriteFile(path, src, 0o600))
	payload := base64.StdEncoding.EncodeToString([]byte(`{"url":"https://lab.example.internal","user":"admin","accessToken":"from-jftoken","serverId":"lab"}`))
	require.NoError(t, os.WriteFile(script, []byte("#!/bin/sh\nif [ \"$1\" = '--version' ]; then echo v; exit 0; fi\necho '"+payload+"'\n"), 0o755))
	ctxs, _, err := LoadJFCLI(path, true)
	require.NoError(t, err)
	require.Equal(t, "from-jftoken", ctxs[1].Token)
	require.Empty(t, ctxs[1].DisabledReason)

	_, ok := FindContext(ctxs, "missing")
	require.False(t, ok)
	bad := Context{TokenCommand: []string{filepath.Join(dir, "missing-bin")}}
	require.Error(t, bad.ResolveToken())
}

func TestResolveUnknownAndOverlay(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("JFROG_CLI_HOME_DIR", dir)
	_, err := Resolve(Options{ContextID: "missing"})
	require.Error(t, err)

	dst := Context{ID: "a", Transport: "http"}
	overlay(&dst, Context{ReadOnly: true, Project: "p", Transport: "jf", ProxyURL: "http://proxy", CAFile: "ca", CAData: "Zg==", TLSServerName: "n", InsecureSkipTLSVerify: true, TokenCommand: []string{"echo"}})
	require.True(t, dst.ReadOnly)
	require.Equal(t, "p", dst.Project)
	require.Equal(t, "jf", dst.Transport)
}
