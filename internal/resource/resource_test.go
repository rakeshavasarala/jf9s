package resource

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestModelDoesNotImportTview(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "model", "model.go"))
	require.NoError(t, err)
	require.NotContains(t, string(data), "tview")
}

func TestFilterActionsReadOnly(t *testing.T) {
	actions := []Action{
		{Binding: "d", Name: "describe"},
		{Binding: "ctrl-d", Name: "delete", Mutates: true},
	}
	got := FilterActions(actions, Capabilities{ReadOnly: true, WritesEnabled: false})
	require.Len(t, got, 1)
	require.Equal(t, "d", got[0].Binding)
}

func TestFormatBytes(t *testing.T) {
	require.Equal(t, "1.0 KiB", FormatBytes(1024))
	require.Equal(t, int64(1024*1024), ParseSize("1 MiB"))
}
