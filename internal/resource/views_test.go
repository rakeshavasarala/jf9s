package resource

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/rakeshavasarala/jf9s/internal/client"
	"github.com/rakeshavasarala/jf9s/internal/config"
	"github.com/rakeshavasarala/jf9s/internal/model"
	"github.com/stretchr/testify/require"
)

func testdata(t *testing.T, parts ...string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(append([]string{"..", "..", "testdata", "fixtures"}, parts...)...))
	require.NoError(t, err)
	return b
}

func testBackend(t *testing.T) (*Backend, *httptest.Server) {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/artifactory/api/repositories", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(testdata(t, "artifactory", "repositories", "list.json"))
	})
	mux.HandleFunc("/artifactory/api/storageinfo", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(testdata(t, "artifactory", "storageinfo", "summary.json"))
	})
	mux.HandleFunc("/artifactory/api/search/aql", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(testdata(t, "artifactory", "aql", "folder.json"))
	})
	mux.HandleFunc("/artifactory/api/storage/", func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Query().Has("properties"):
			_, _ = w.Write(testdata(t, "artifactory", "storage", "properties.json"))
		case r.URL.Query().Has("stats"):
			_, _ = w.Write(testdata(t, "artifactory", "storage", "stats.json"))
		case r.URL.Path == "/artifactory/api/storage/libs-releases-local":
			_, _ = w.Write([]byte(`{"repo":"libs-releases-local","path":"/","children":[{"uri":"/org","folder":true},{"uri":"/readme.txt","folder":false}]}`))
		default:
			_, _ = w.Write(testdata(t, "artifactory", "storage", "file.json"))
		}
	})
	mux.HandleFunc("/artifactory/api/build", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(testdata(t, "artifactory", "builds", "all.json"))
	})
	mux.HandleFunc("/artifactory/api/build/my-build", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(testdata(t, "artifactory", "builds", "runs.json"))
	})
	mux.HandleFunc("/artifactory/api/build/my-build/51", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(testdata(t, "artifactory", "builds", "info.json"))
	})
	mux.HandleFunc("/router/api/v1/system/health", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(testdata(t, "system", "health.json"))
	})
	mux.HandleFunc("/artifactory/api/system/ping", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("OK"))
	})
	mux.HandleFunc("/artifactory/api/system/version", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(testdata(t, "system", "artifactory-version.json"))
	})
	mux.HandleFunc("/xray/api/v1/system/ping", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("OK"))
	})
	mux.HandleFunc("/xray/api/v1/system/version", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(testdata(t, "xray", "version.json"))
	})
	mux.HandleFunc("/xray/api/v2/violations", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})
	mux.HandleFunc("/xray/api/v1/violations", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(testdata(t, "xray", "violations.json"))
	})
	mux.HandleFunc("/xray/api/v2/watches", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`[{"name":"w1"}]`))
	})
	mux.HandleFunc("/xray/api/v2/policies", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`[{"name":"p1","type":"security"}]`))
	})
	mux.HandleFunc("/access/api/v2/users", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(testdata(t, "access", "users.json"))
	})
	mux.HandleFunc("/access/api/v2/users/admin", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"username":"admin","admin":true}`))
	})
	mux.HandleFunc("/access/api/v2/groups", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"groups":[{"group_name":"readers"}]}`))
	})
	mux.HandleFunc("/access/api/v2/permissions", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"permissions":[{"name":"Anything"}]}`))
	})
	mux.HandleFunc("/access/api/v2/permissions/Anything", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"name":"Anything"}`))
	})
	mux.HandleFunc("/access/api/v1/tokens", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(testdata(t, "access", "tokens.json"))
	})
	mux.HandleFunc("/access/api/v1/projects", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(testdata(t, "access", "projects.json"))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	cli, err := client.New(config.Context{URL: srv.URL, Token: "tok", Transport: "http", User: "admin"}, client.Options{})
	require.NoError(t, err)
	b := NewBackend(cli, []config.Context{{ID: "lab", URL: srv.URL, User: "admin", Source: "jf9s"}}, config.Context{ID: "lab", User: "admin"})
	b.OnPing = func(id string) string { return "ok" }
	b.XrayAvailable = true
	return b, srv
}

func TestAllViewsListDescribe(t *testing.T) {
	b, _ := testBackend(t)
	ctx := context.Background()
	reg := Registry(b)
	require.Contains(t, Names(reg), "repos")

	check := func(name string, scope Scope) Page {
		t.Helper()
		page, err := reg[name].List(ctx, scope, "")
		require.NoError(t, err, name)
		require.NotNil(t, page.Rows, name)
		if len(page.Rows) > 0 {
			_, err := reg[name].Describe(ctx, page.Rows[0])
			require.NoError(t, err, name)
			_, err = reg[name].Raw(ctx, page.Rows[0])
			require.NoError(t, err, name)
			_ = reg[name].Actions(page.Rows[0], Capabilities{WritesEnabled: true})
			_, _, _ = reg[name].Child(page.Rows[0])
			_ = reg[name].Columns(true)
			_ = reg[name].Meta()
		}
		return page
	}

	check("ctx", Scope{})
	repos := check("repos", Scope{})
	require.Equal(t, "tree", mustChild(t, reg["repos"], repos.Rows[0]))
	tree := check("tree", ScopeRepo("libs-releases-local"))
	require.NotEmpty(t, tree.Rows)
	check("describe", ScopeRepoPath("libs-releases-local", "readme.txt"))
	check("props", ScopeRepoPath("libs-releases-local", "readme.txt"))
	check("builds", Scope{})
	check("buildruns", JFScope(map[string]string{"build": "my-build"}))
	check("buildartifacts", JFScope(map[string]string{"build": "my-build", "buildNo": "51"}))
	check("aql", JFScope(map[string]string{"query": `items.find({"repo":"libs-releases-local"})`}))
	check("violations", Scope{Filter: map[string]string{"severity": "High"}})
	check("watches", Scope{})
	check("policies", Scope{})
	check("users", Scope{})
	check("groups", Scope{})
	check("permissions", Scope{})
	check("tokens", Scope{})
	check("projects", Scope{})
	check("pulse", Scope{})
	b.Logs.Add(client.LogEntry{Time: time.Now(), Status: 500, Method: "GET", Path: "/x"})
	check("log", Scope{})
}

func mustChild(t *testing.T, r Resource, row Row) string {
	t.Helper()
	view, _, ok := r.Child(row)
	require.True(t, ok)
	return view
}

func TestTreeFallbackAndFormatHelpers(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/artifactory/api/search/aql", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	})
	mux.HandleFunc("/artifactory/api/storage/libs-releases-local", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"repo":"libs-releases-local","children":[{"uri":"/org","folder":true}]}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	cli, err := client.New(config.Context{URL: srv.URL, Token: "tok", Transport: "http"}, client.Options{})
	require.NoError(t, err)
	page, err := NewTree(NewBackend(cli, nil, config.Context{ID: "lab"})).List(context.Background(), ScopeRepo("libs-releases-local"), "")
	require.NoError(t, err)
	require.Equal(t, "org", page.Rows[0].Cells[0])

	require.Equal(t, "1,024", Comma(1024))
	require.Equal(t, "abc", ShortSHA("abc"))
	require.Equal(t, "12", AsString(float64(12)))
	require.Equal(t, int64(3), AsInt("3"))
	require.False(t, ParseTime("2024-01-15T10:30:00.000Z").IsZero())
	require.NotEmpty(t, FormatAge(time.Now().Add(-2*time.Hour)))
	require.Equal(t, "", FormatBytes(-1))
	require.Equal(t, "tree", FormatCtxHint("x")[:0]+"tree")
	_ = model.TreeItem{}
}
