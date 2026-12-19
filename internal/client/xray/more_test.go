package xray

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rakeshavasarala/jf9s/internal/client"
	"github.com/rakeshavasarala/jf9s/internal/config"
	"github.com/stretchr/testify/require"
)

func TestWatchesPoliciesStatusScan(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/xray/api/v2/watches", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`[{"name":"w1","resources":"all"}]`))
	})
	mux.HandleFunc("/xray/api/v2/policies", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"policies":[{"name":"p1","type":"security"}]}`))
	})
	mux.HandleFunc("/xray/api/v1/artifact/status", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"overall":{"status":"DONE"}}`))
	})
	mux.HandleFunc("/xray/api/v1/scanArtifact", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("/xray/api/v2/violations", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"total_violations":1,"violations":[{"severity":"High","issue_id":"abc"}],"page_info":{"next_cursor":"n2"}}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	c, err := client.New(config.Context{URL: srv.URL, Token: "tok", Transport: "http"}, client.Options{})
	require.NoError(t, err)
	api := New(c)
	watches, err := api.Watches(context.Background())
	require.NoError(t, err)
	require.Equal(t, "w1", watches[0]["name"])
	policies, err := api.Policies(context.Background())
	require.NoError(t, err)
	require.Equal(t, "p1", policies[0]["name"])
	st, err := api.ArtifactStatus(context.Background(), "generic-local", "readme.txt")
	require.NoError(t, err)
	require.NotNil(t, st["overall"])
	require.NoError(t, api.ScanArtifact(context.Background(), "generic-local", "readme.txt"))
	resp, next, err := api.Violations(context.Background(), ViolationQuery{Limit: 10, Severity: "High"})
	require.NoError(t, err)
	require.Equal(t, "n2", next)
	require.Equal(t, "High", resp.Violations[0].Severity)
}

func TestScanReadOnly(t *testing.T) {
	c, err := client.New(config.Context{URL: "http://127.0.0.1", Token: "tok"}, client.Options{ReadOnly: true})
	require.NoError(t, err)
	err = New(c).ScanArtifact(context.Background(), "r", "p")
	require.Error(t, err)
}
