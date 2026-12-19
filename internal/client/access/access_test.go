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

func TestUsersAlwaysPassLimit(t *testing.T) {
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "fixtures", "access", "users.json"))
	require.NoError(t, err)
	mux := http.NewServeMux()
	mux.HandleFunc("/access/api/v2/users", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "1000", r.URL.Query().Get("limit"))
		_, _ = w.Write(body)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	c, err := client.New(config.Context{URL: srv.URL, Token: "tok", Transport: "http"}, client.Options{})
	require.NoError(t, err)
	list, err := New(c).Users(context.Background(), 0, "")
	require.NoError(t, err)
	require.Equal(t, "admin", list.Users[0].Username)
}

func TestRevokeGoesThroughMutate(t *testing.T) {
	c, err := client.New(config.Context{URL: "http://127.0.0.1", Token: "tok"}, client.Options{ReadOnly: true})
	require.NoError(t, err)
	err = New(c).RevokeToken(context.Background(), "abc")
	require.Error(t, err)
	require.Contains(t, err.Error(), "read-only")
}
