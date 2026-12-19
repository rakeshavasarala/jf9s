package ui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoadSkinVariants(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	s := LoadSkin("default")
	require.Equal(t, "white", s.Fg)
	t.Setenv("NO_COLOR", "")
	require.Equal(t, "navy", LoadSkin("light").Header)

	dir := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(dir, "skins"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "skins", "custom.yaml"), []byte("fg: aqua\nbg: black\n"), 0o644))
	wd, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, os.Chdir(dir))
	t.Cleanup(func() { _ = os.Chdir(wd) })
	require.Equal(t, "aqua", LoadSkin("custom").Fg)
	require.Equal(t, DefaultSkin().Fg, LoadSkin("missing").Fg)
	require.NotNil(t, Color("red"))
}
