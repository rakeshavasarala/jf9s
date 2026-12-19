package xray

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/rakeshavasarala/jf9s/internal/client"
	"github.com/rakeshavasarala/jf9s/internal/config"
	"github.com/stretchr/testify/require"
)

func TestViolationsV1WhenV2Missing(t *testing.T) {
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "fixtures", "xray", "violations.json"))
	require.NoError(t, err)
	mux := http.NewServeMux()
	mux.HandleFunc("/xray/api/v2/violations", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})
	mux.HandleFunc("/xray/api/v1/violations", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(body)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	c, err := client.New(config.Context{URL: srv.URL, Token: "tok", Transport: "http"}, client.Options{})
	require.NoError(t, err)
	resp, _, err := New(c).Violations(context.Background(), ViolationQuery{Limit: 100})
	require.NoError(t, err)
	require.Equal(t, 1, resp.TotalViolations)
	require.Equal(t, "High", resp.Violations[0].Severity)
}

func TestArtifactSummary(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/xray/api/v1/summary/artifact", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"artifacts": []any{}})
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	c, err := client.New(config.Context{URL: srv.URL, Token: "tok", Transport: "http"}, client.Options{})
	require.NoError(t, err)
	_, raw, err := New(c).ArtifactSummary(context.Background(), "generic-local/readme.txt")
	require.NoError(t, err)
	require.Contains(t, string(raw), "artifacts")
}
