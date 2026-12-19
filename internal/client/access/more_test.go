package access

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

func TestAccessReads(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/access/api/v2/users/admin", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"username":"admin","realm":"internal","status":"enabled","admin":true}`))
	})
	mux.HandleFunc("/access/api/v2/groups", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"groups":[{"group_name":"readers","uri":"/access/api/v2/groups/readers"}],"cursor":""}`))
	})
	mux.HandleFunc("/access/api/v2/permissions", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"permissions":[{"name":"Anything","uri":"/access/api/v2/permissions/Anything"}],"cursor":""}`))
	})
	mux.HandleFunc("/access/api/v2/permissions/Anything", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"name":"Anything"}`))
	})
	mux.HandleFunc("/access/api/v1/tokens", func(w http.ResponseWriter, r *http.Request) {
		b, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "fixtures", "access", "tokens.json"))
		require.NoError(t, err)
		_, _ = w.Write(b)
	})
	mux.HandleFunc("/access/api/v1/tokens/123", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("/access/api/v1/projects", func(w http.ResponseWriter, r *http.Request) {
		b, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "fixtures", "access", "projects.json"))
		require.NoError(t, err)
		_, _ = w.Write(b)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	c, err := client.New(config.Context{URL: srv.URL, Token: "tok", Transport: "http"}, client.Options{})
	require.NoError(t, err)
	api := New(c)
	user, raw, err := api.User(context.Background(), "admin")
	require.NoError(t, err)
	require.True(t, user.Admin)
	require.NotEmpty(t, raw)
	groups, err := api.Groups(context.Background(), 0, "")
	require.NoError(t, err)
	require.Equal(t, "readers", groups.Groups[0].Name)
	perms, err := api.Permissions(context.Background(), 10, "")
	require.NoError(t, err)
	require.Equal(t, "Anything", perms.Permissions[0].Name)
	_, body, err := api.Permission(context.Background(), "Anything")
	require.NoError(t, err)
	require.Contains(t, string(body), "Anything")
	toks, err := api.Tokens(context.Background())
	require.NoError(t, err)
	require.Equal(t, "123", toks.Tokens[0].TokenID)
	require.NoError(t, api.RevokeToken(context.Background(), "123"))
	projects, err := api.Projects(context.Background())
	require.NoError(t, err)
	require.Equal(t, "platform", projects[0].ProjectKey)
}
