package resource

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/rakeshavasarala/jf9s/internal/client"
	"github.com/rakeshavasarala/jf9s/internal/config"
	"github.com/stretchr/testify/require"
)

func TestReposColumnsAndChild(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/artifactory/api/repositories", func(w http.ResponseWriter, r *http.Request) {
		b, _ := os.ReadFile(filepath.Join("..", "..", "testdata", "fixtures", "artifactory", "repositories", "list.json"))
		_, _ = w.Write(b)
	})
	mux.HandleFunc("/artifactory/api/storageinfo", func(w http.ResponseWriter, r *http.Request) {
		b, _ := os.ReadFile(filepath.Join("..", "..", "testdata", "fixtures", "artifactory", "storageinfo", "summary.json"))
		_, _ = w.Write(b)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	cli, err := client.New(config.Context{URL: srv.URL, Token: "tok", Transport: "http"}, client.Options{})
	require.NoError(t, err)
	b := NewBackend(cli, nil, config.Context{ID: "lab"})
	view := NewRepos(b)
	require.Equal(t, "KEY", view.Columns(false)[0].Name)
	page, err := view.List(context.Background(), Scope{}, "")
	require.NoError(t, err)
	require.Len(t, page.Rows, 2)
	require.Equal(t, "5", page.Rows[0].Cells[4])
	child, scope, ok := view.Child(page.Rows[0])
	require.True(t, ok)
	require.Equal(t, "tree", child)
	require.Equal(t, "libs-releases-local", scope.Get("repo"))
	acts := view.Actions(page.Rows[0], Capabilities{ReadOnly: true, WritesEnabled: false})
	for _, a := range acts {
		require.False(t, a.Mutates)
	}
}
