package client

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/rakeshavasarala/jf9s/internal/config"
	"github.com/stretchr/testify/require"
)

func TestRedactJSON(t *testing.T) {
	in := []byte(`{"accessToken":"secret","user":"jdoe","nested":{"password":"x"}}`)
	out := RedactJSON(in)
	require.NotContains(t, string(out), "secret")
	require.Contains(t, string(out), "jdoe")
	require.Equal(t, "[redacted]", RedactHeader("Authorization", "Bearer abc"))
}

func TestRetriesAndAuth(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		require.Equal(t, "Bearer tok", r.Header.Get("Authorization"))
		if hits < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"version":"7.161.26","revision":"1","addons":[]}`))
	}))
	defer srv.Close()

	c, err := New(config.Context{URL: srv.URL, Token: "tok", Transport: "http"}, Options{})
	require.NoError(t, err)
	resp, err := c.Get(context.Background(), "/artifactory/api/system/version", nil)
	require.NoError(t, err)
	require.Equal(t, 200, resp.Status)
	require.GreaterOrEqual(t, hits, 3)
}

func TestErrorMapping(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"errors":[{"status":403,"message":"denied"}]}`))
	}))
	defer srv.Close()
	c, err := New(config.Context{URL: srv.URL, User: "jdoe", Password: "x", Transport: "http"}, Options{})
	require.NoError(t, err)
	_, err = c.Get(context.Background(), "/artifactory/api/repositories", nil)
	require.Error(t, err)
	require.Equal(t, "not permitted for jdoe", UserMessage(err, "jdoe"))
}

func TestMutateReadOnly(t *testing.T) {
	c, err := New(config.Context{URL: "http://127.0.0.1", Token: "tok"}, Options{ReadOnly: true})
	require.NoError(t, err)
	_, err = c.Mutate(context.Background(), Op{Method: http.MethodDelete, Path: "/artifactory/x", Summary: "delete"})
	require.Error(t, err)
	require.Contains(t, err.Error(), "read-only")
}

func TestFixtureRoundTrip(t *testing.T) {
	body, err := os.ReadFile(filepath.Join("..", "..", "testdata", "fixtures", "artifactory", "repositories", "list.json"))
	require.NoError(t, err)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/artifactory/api/repositories", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	}))
	defer srv.Close()
	c, err := New(config.Context{URL: srv.URL, Token: "tok", Transport: "http"}, Options{})
	require.NoError(t, err)
	resp, err := c.Get(context.Background(), "/artifactory/api/repositories", nil)
	require.NoError(t, err)
	require.Contains(t, string(resp.Body), "libs-releases-local")
}
