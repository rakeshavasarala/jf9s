package client

import (
	"context"
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"

	"github.com/rakeshavasarala/jf9s/internal/config"
	"github.com/stretchr/testify/require"
)

func TestBuildTransportOptions(t *testing.T) {
	_, err := New(config.Context{URL: "https://acme.jfrog.io", Token: "t", CAFile: "/no/such/ca.pem"}, Options{})
	require.Error(t, err)
	_, err = New(config.Context{URL: "https://acme.jfrog.io", Token: "t", CAData: "not-pem"}, Options{})
	require.Error(t, err)
	_, err = New(config.Context{URL: "https://acme.jfrog.io", Token: "t", ProxyURL: "://bad"}, Options{})
	require.Error(t, err)
	_, err = New(config.Context{URL: "https://acme.jfrog.io", Token: "t", ClientCert: "/no.crt", ClientKey: "/no.key"}, Options{})
	require.Error(t, err)

	pem := []byte("-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----\n")
	dir := t.TempDir()
	ca := filepath.Join(dir, "ca.pem")
	require.NoError(t, os.WriteFile(ca, pem, 0o600))
	_, err = New(config.Context{URL: "https://acme.jfrog.io", Token: "t", CAFile: ca, ProxyURL: "http://127.0.0.1:9", InsecureSkipTLSVerify: true, TLSServerName: "acme.jfrog.io"}, Options{})
	require.Error(t, err) // invalid PEM contents

	_, err = New(config.Context{URL: "https://acme.jfrog.io", Token: "t", CAData: base64.StdEncoding.EncodeToString(pem)}, Options{})
	require.Error(t, err)
}

func TestJFTransport(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "jf")
	require.NoError(t, os.WriteFile(script, []byte("#!/bin/sh\necho '{\"ok\":true}'\n"), 0o755))
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	c, err := New(config.Context{ID: "lab", URL: "https://acme.jfrog.io", Token: "t", Transport: "jf"}, Options{})
	require.NoError(t, err)
	resp, err := c.Get(context.Background(), "/artifactory/api/system/ping", nil)
	require.NoError(t, err)
	require.Contains(t, string(resp.Body), "ok")

	require.NoError(t, os.WriteFile(script, []byte("#!/bin/sh\necho '{\"status\":401}' >&2\nexit 1\n"), 0o755))
	_, err = c.Do(context.Background(), Request{Method: "POST", Path: "/x", Body: []byte("q"), ContentType: "text/plain"})
	require.Error(t, err)
	require.True(t, IsStatus(err, 401) || IsStatus(err, 500))
}
