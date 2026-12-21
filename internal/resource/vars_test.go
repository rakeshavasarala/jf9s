package resource

import (
	"testing"

	"github.com/rakeshavasarala/jf9s/internal/config"
	"github.com/rakeshavasarala/jf9s/internal/model"
	"github.com/stretchr/testify/require"
)

func TestVarsNeverLeakCredentials(t *testing.T) {
	secret := "super-secret-token"
	ctx := config.Context{ID: "lab", URL: "https://example", Source: "jf9s", Password: "pw", Token: secret, FromJF: false}
	view := NewCtx(&Backend{Contexts: []config.Context{ctx}})
	row := Row{Key: "lab", Cells: []string{"lab", "jf9s", "https://example", "token", "no", ""}, Object: ctx}
	vars := view.(interface {
		Vars(Scope, *Row) map[string]string
	}).Vars(Scope{}, &row)
	for _, v := range vars {
		require.NotEqual(t, secret, v)
		require.NotEqual(t, "pw", v)
	}
	require.Equal(t, "lab", vars["NAME"])
	require.Equal(t, "https://example", vars["CTX_URL"])
	require.Equal(t, "jf9s", vars["SOURCE"])
}

func TestTreeVars(t *testing.T) {
	view := NewTree(nil)
	row := Row{Key: "libs/a.txt", Object: model.TreeItem{Repo: "libs", Path: "a.txt", Name: "a.txt", SHA256: "abc", Size: 12}}
	vars := view.(interface {
		Vars(Scope, *Row) map[string]string
	}).Vars(JFScope(map[string]string{"repo": "libs", "project": "p1"}), &row)
	require.Equal(t, "libs/a.txt", vars["ITEM_REF"])
	require.Equal(t, "a.txt", vars["FILE"])
	require.Equal(t, "file", vars["KIND"])
	require.Equal(t, "p1", vars["PROJECT"])
}

func TestBuildRunsVars(t *testing.T) {
	view := NewBuildRuns(nil)
	row := Row{Key: "418"}
	vars := view.(interface {
		Vars(Scope, *Row) map[string]string
	}).Vars(JFScope(map[string]string{"build": "web-app", "project": "acme"}), &row)
	require.Equal(t, "web-app", vars["BUILD"])
	require.Equal(t, "418", vars["BUILD_NUMBER"])
	require.Equal(t, "acme", vars["PROJECT"])
}
