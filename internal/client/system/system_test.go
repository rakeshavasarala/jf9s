package system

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

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "fixtures", "system", name))
	require.NoError(t, err)
	return b
}

func TestSystemEndpoints(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/router/api/v1/system/health", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(fixture(t, "health.json"))
	})
	mux.HandleFunc("/artifactory/api/system/ping", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("OK"))
	})
	mux.HandleFunc("/artifactory/api/system/version", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(fixture(t, "artifactory-version.json"))
	})
	mux.HandleFunc("/xray/api/v1/system/ping", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})
	mux.HandleFunc("/xray/api/v1/system/version", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	c, err := client.New(config.Context{URL: srv.URL, Token: "tok", Transport: "http"}, client.Options{})
	require.NoError(t, err)
	api := New(c)
	h, lat, err := api.Health(context.Background())
	require.NoError(t, err)
	require.Equal(t, "HEALTHY", h.Router.State)
	require.GreaterOrEqual(t, lat.Nanoseconds(), int64(0))
	body, _, err := api.ArtifactoryPing(context.Background())
	require.NoError(t, err)
	require.Equal(t, "OK", body)
	ver, err := api.ArtifactoryVersion(context.Background())
	require.NoError(t, err)
	require.Equal(t, "7.161.26", ver.Version)
	_, _, err = api.XrayPing(context.Background())
	require.Error(t, err)
	_, err = api.XrayVersion(context.Background())
	require.Error(t, err)
}
