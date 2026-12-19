package config

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoadJFCLIPlainAndEncrypted(t *testing.T) {
	path := filepath.Join("..", "..", "testdata", "config", "jfrog-cli.conf.v6")
	ctxs, current, err := LoadJFCLI(path, false)
	require.NoError(t, err)
	require.Equal(t, "acme-prod", current)
	require.Len(t, ctxs, 2)
	require.Equal(t, "jdoe", ctxs[0].User)
	require.Equal(t, "https://acme.jfrog.io/artifactory/", ctxs[0].ArtifactoryURL)
	require.True(t, ctxs[1].Encrypted)
	require.NotEmpty(t, ctxs[1].DisabledReason)
}

func TestLoadFileAndXDG(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("XDG_STATE_HOME", dir)
	require.Equal(t, filepath.Join(dir, "jf9s"), ConfigDir())
	require.Equal(t, filepath.Join(dir, "jf9s", "jf9s.log"), DefaultLogFile())

	src := filepath.Join("..", "..", "testdata", "config", "jf9s.yaml")
	cfg, err := LoadFile(src)
	require.NoError(t, err)
	require.Equal(t, "acme-prod", cfg.JF9s.CurrentContext)
	require.Equal(t, "repos docker-local", cfg.Aliases["dl"])
	require.True(t, cfg.JF9s.Contexts["extra"].ReadOnly)
}

func TestDecodeExportToken(t *testing.T) {
	raw := `{"url":"https://acme.jfrog.io","artifactoryUrl":"https://acme.jfrog.io/artifactory/","user":"jdoe","accessToken":"tok","serverId":"acme-prod"}`
	token := base64.StdEncoding.EncodeToString([]byte(raw))
	ctx, err := DecodeExportToken(token)
	require.NoError(t, err)
	require.Equal(t, "acme-prod", ctx.ID)
	require.Equal(t, "tok", ctx.Token)
}

func TestFakeJFExport(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "jf")
	payload := base64.StdEncoding.EncodeToString([]byte(`{"url":"https://acme.jfrog.io","user":"jdoe","accessToken":"from-export","serverId":"acme-prod"}`))
	require.NoError(t, os.WriteFile(script, []byte("#!/bin/sh\necho '"+payload+"'\n"), 0o755))
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	require.True(t, JFAvailable())
	ctx, err := ExportJF("acme-prod")
	require.NoError(t, err)
	require.Equal(t, "from-export", ctx.Token)
}

func TestResolveFlagRequiresEnv(t *testing.T) {
	t.Setenv("JF9S_ACCESS_TOKEN", "")
	t.Setenv("JF9S_USER", "")
	t.Setenv("JF9S_PASSWORD", "")
	_, err := Resolve(Options{URL: "https://acme.jfrog.io"})
	require.Error(t, err)
}

func TestTokenCommand(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "tok")
	require.NoError(t, os.WriteFile(script, []byte("#!/bin/sh\necho abc123\n"), 0o755))
	ctx := Context{TokenCommand: []string{script}}
	require.NoError(t, ctx.ResolveToken())
	require.Equal(t, "abc123", ctx.Token)
}
