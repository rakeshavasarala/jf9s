package xray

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

func TestViolationsV1PagingAndWrappedLists(t *testing.T) {
	body, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "fixtures", "xray", "violations.json"))
	require.NoError(t, err)
	mux := http.NewServeMux()
	mux.HandleFunc("/xray/api/v2/violations", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})
	mux.HandleFunc("/xray/api/v1/violations", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(body)
	})
	mux.HandleFunc("/xray/api/v2/watches", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"watches":[{"name":"w2"}]}`))
	})
	mux.HandleFunc("/xray/api/v2/policies", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`not-json`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	c, err := client.New(config.Context{URL: srv.URL, Token: "tok", Transport: "http"}, client.Options{})
	require.NoError(t, err)
	api := New(c)
	resp, next, err := api.Violations(context.Background(), ViolationQuery{Limit: 1, Offset: 0, Type: "Operational_Risk", Watch: "OpRiskWatch", Project: "platform"})
	require.NoError(t, err)
	require.Equal(t, 1, resp.TotalViolations)
	require.Empty(t, next)
	watches, err := api.Watches(context.Background())
	require.NoError(t, err)
	require.Equal(t, "w2", watches[0]["name"])
	_, err = api.Policies(context.Background())
	require.Error(t, err)
	require.Equal(t, "0", itoa(0))
	require.Equal(t, "12", itoa(12))
}
