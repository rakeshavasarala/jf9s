package resource

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSafetyLint(t *testing.T) {
	root := "."
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		src := string(data)
		if strings.Contains(src, "http.MethodDelete") || strings.Contains(src, "http.MethodPut") {
			t.Errorf("%s contains a write method; writes belong in client.Mutate", path)
		}
		if strings.Contains(src, "http.MethodPost") && !strings.Contains(path, "aql") {
			// resources must not POST; AQL lives in the client
			if strings.Contains(src, "http.MethodPost") {
				t.Errorf("%s contains POST; reads that POST belong in the client", path)
			}
		}
		if strings.Contains(src, "github.com/rivo/tview") || strings.Contains(src, "github.com/gdamore/tcell") {
			t.Errorf("%s imports tview/tcell", path)
		}
		return nil
	})
	require.NoError(t, err)
}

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
