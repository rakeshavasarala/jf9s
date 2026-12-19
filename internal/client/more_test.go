package client

import (
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/rakeshavasarala/jf9s/internal/config"
	"github.com/stretchr/testify/require"
)

func TestPostJSONAndTextAndMutate(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/xray/api/v1/violations", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		_, _ = w.Write([]byte(`{"total_violations":0,"violations":[]}`))
	})
	mux.HandleFunc("/artifactory/api/search/aql", func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "text/plain", r.Header.Get("Content-Type"))
		_, _ = w.Write([]byte(`{"results":[],"range":{"total":0}}`))
	})
	mux.HandleFunc("/artifactory/x", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Deprecation", "true")
		w.WriteHeader(http.StatusNoContent)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	c, err := New(config.Context{URL: srv.URL, User: "admin", Password: "password", Transport: "http"}, Options{Timeout: 5 * time.Second})
	require.NoError(t, err)
	var dest map[string]any
	_, err = c.PostJSON(context.Background(), "/xray/api/v1/violations", nil, map[string]any{"filters": map[string]any{}}, &dest)
	require.NoError(t, err)
	_, err = c.PostText(context.Background(), "/artifactory/api/search/aql", "items.find({})", &dest, time.Second)
	require.NoError(t, err)
	_, err = c.Mutate(context.Background(), Op{Method: http.MethodDelete, Path: "/artifactory/x", Summary: "delete"})
	require.NoError(t, err)
	require.Equal(t, "admin", c.User())
	c.SetUser("jdoe")
	require.Equal(t, "jdoe", c.User())
	require.False(t, c.ReadOnly())
	require.Equal(t, srv.URL, c.Context().URL)
	require.NoError(t, c.ReloadCredentials())
}

func TestGetJSONAndResolveServiceURLs(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/system/version", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Jfrog-Request-Id", "rid")
		_, _ = w.Write([]byte(`{"version":"7.161.26"}`))
	})
	mux.HandleFunc("/api/v1/system/ping", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`"pong"`))
	})
	mux.HandleFunc("/api/v2/users", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"users":[]}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	c, err := New(config.Context{
		URL: srv.URL, Token: "tok", Transport: "http",
		ArtifactoryURL: srv.URL + "/",
		XrayURL:        srv.URL + "/",
		AccessURL:      srv.URL + "/",
	}, Options{})
	require.NoError(t, err)
	var ver map[string]string
	resp, err := c.GetJSON(context.Background(), "/artifactory/api/system/version", nil, &ver)
	require.NoError(t, err)
	require.Equal(t, "rid", resp.RequestID)
	require.Equal(t, "7.161.26", ver["version"])
	_, err = c.GetJSON(context.Background(), "/xray/api/v1/system/ping", nil, nil)
	require.NoError(t, err)
	var users map[string]any
	_, err = c.GetJSON(context.Background(), "/access/api/v2/users", nil, &users)
	require.NoError(t, err)
	_, err = c.GetJSON(context.Background(), "/artifactory/api/system/version", nil, &[]string{})
	require.Error(t, err)
}

func TestReloadCredentialsAndUserMessage(t *testing.T) {
	dir := t.TempDir()
	payload := base64.StdEncoding.EncodeToString([]byte(`{"url":"https://acme.jfrog.io","accessToken":"new","serverId":"acme"}`))
	script := filepath.Join(dir, "jf")
	require.NoError(t, os.WriteFile(script, []byte("#!/bin/sh\nif [ \"$1\" = config ]; then echo '"+payload+"'; else echo OK; fi\n"), 0o755))
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits == 1 {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()
	c, err := New(config.Context{ID: "acme", URL: srv.URL, Token: "old", Transport: "http", FromJF: true}, Options{})
	require.NoError(t, err)
	require.NoError(t, c.ReloadCredentials())
	require.Equal(t, "new", c.Context().Token)

	c2, err := New(config.Context{ID: "acme", URL: srv.URL, Token: "old", Transport: "http", FromJF: true}, Options{})
	require.NoError(t, err)
	_, err = c2.Get(context.Background(), "/x", nil)
	require.NoError(t, err)

	require.Equal(t, "boom", UserMessage(errors.New("boom"), ""))
	require.False(t, AsAPIError(errors.New("x"), new(*APIError)))
	require.False(t, IsStatus(errors.New("x"), 500))
	require.Equal(t, "abc", Truncate([]byte("abcdef"), 3))
	require.Contains(t, (&APIError{Method: "GET", Path: "/x", Status: 500}).Error(), "500")
	require.Contains(t, (&APIError{Method: "GET", Path: "/x", Status: 500, Message: "nope"}).Error(), "nope")
}

func TestUnauthorizedAndGone(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/gone" {
			w.WriteHeader(http.StatusGone)
			_, _ = w.Write([]byte(`{"message":"gone"}`))
			return
		}
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`plain`))
	}))
	defer srv.Close()
	c, err := New(config.Context{URL: srv.URL, Token: "tok", Transport: "http"}, Options{})
	require.NoError(t, err)
	_, err = c.Get(context.Background(), "/x", nil)
	require.Error(t, err)
	require.Contains(t, UserMessage(err, ""), "unauthorized")
	_, err = c.Get(context.Background(), "/gone", nil)
	require.Equal(t, "endpoint gone (deprecated API)", UserMessage(err, ""))
	require.Equal(t, "not found", UserMessage(&APIError{Status: 404}, ""))
	require.True(t, (&APIError{Status: 403}).Forbidden())
	require.True(t, (&APIError{Status: 401}).Unauthorized())
	require.True(t, (&APIError{Status: 404}).NotFound())
	require.Equal(t, "abcdef", Truncate([]byte("abcdef"), 10))
	require.Equal(t, "tok", RedactHeader("X-Other", "tok"))
	require.Nil(t, RedactJSON(nil))
}
