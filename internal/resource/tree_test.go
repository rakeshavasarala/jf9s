package resource

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rakeshavasarala/jf9s/internal/client"
	"github.com/rakeshavasarala/jf9s/internal/config"
	"github.com/rakeshavasarala/jf9s/internal/model"
	"github.com/stretchr/testify/require"
)

func TestTreeSkipsCurrentFolderDot(t *testing.T) {
	payload := model.AQLResult{
		Results: []map[string]any{
			{"repo": "example-repo-local", "path": ".", "name": ".", "type": "folder"},
			{"repo": "example-repo-local", "path": ".", "name": "readme.txt", "type": "file", "size": float64(11)},
			{"repo": "example-repo-local", "path": ".", "name": "team", "type": "folder"},
		},
		Range: model.AQLRange{Total: 3},
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/artifactory/api/search/aql", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(payload)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	cli, err := client.New(config.Context{URL: srv.URL, Token: "tok", Transport: "http"}, client.Options{})
	require.NoError(t, err)
	view := NewTree(NewBackend(cli, nil, config.Context{ID: "lab"}))
	page, err := view.List(context.Background(), Scope{Repo: "example-repo-local"}, "")
	require.NoError(t, err)
	require.Len(t, page.Rows, 2)
	require.Equal(t, "readme.txt", page.Rows[0].Cells[0])
}
