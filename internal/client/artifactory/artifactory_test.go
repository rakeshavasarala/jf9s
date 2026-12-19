package artifactory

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

func fixture(t *testing.T, parts ...string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(append([]string{"..", "..", "..", "testdata", "fixtures"}, parts...)...))
	require.NoError(t, err)
	return b
}

func TestListAndAQL(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/artifactory/api/repositories", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(fixture(t, "artifactory", "repositories", "list.json"))
	})
	mux.HandleFunc("/artifactory/api/search/aql", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "text/plain", r.Header.Get("Content-Type"))
		_, _ = w.Write(fixture(t, "artifactory", "aql", "folder.json"))
	})
	mux.HandleFunc("/artifactory/api/storageinfo", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(fixture(t, "artifactory", "storageinfo", "summary.json"))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	c, err := client.New(config.Context{URL: srv.URL, Token: "tok", Transport: "http"}, client.Options{})
	require.NoError(t, err)
	api := New(c)
	list, err := api.ListRepositories(context.Background(), "", "", "", 0, 0)
	require.NoError(t, err)
	require.Len(t, list.Repos, 2)
	require.False(t, list.Paginated)
	info, err := api.StorageInfo(context.Background())
	require.NoError(t, err)
	require.Equal(t, "libs-releases-local", info.RepositoriesSummaryList[0].RepoKey)
	aql, err := api.FolderAQL(context.Background(), "libs-releases-local", "", 0, 500)
	require.NoError(t, err)
	require.Equal(t, 2, aql.Range.Total)
}
