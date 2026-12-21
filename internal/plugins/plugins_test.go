package plugins

import (
	"testing"

	"github.com/rakeshavasarala/jf9s/internal/config"
	"github.com/rakeshavasarala/jf9s/internal/resource"
	"github.com/rakeshavasarala/tui9s/plugin"
	"github.com/stretchr/testify/require"
)

type varProvider struct {
	inner interface {
		VarNames() []string
		Vars(resource.Scope, *resource.Row) map[string]string
	}
	res resource.Resource
}

func (v varProvider) VarNames() []string { return v.inner.VarNames() }
func (v varProvider) Vars(s resource.Scope, r *resource.Row) map[string]string {
	return v.inner.Vars(s, r)
}
func (v varProvider) ScopeVarNames() []string {
	if s, ok := v.res.(interface{ ScopeVarNames() []string }); ok {
		return s.ScopeVarNames()
	}
	return nil
}

func TestDefaultPluginLoads(t *testing.T) {
	res := resource.NewBuildRuns(nil)
	prov := res.(interface {
		VarNames() []string
		Vars(resource.Scope, *resource.Row) map[string]string
	})
	views := []plugin.View{
		{Name: "buildruns", Columns: res.Columns(true), Provider: varProvider{prov, res}},
	}
	cat := plugin.Load(plugin.LoadOptions{Defaults: Defaults(), Views: views, AppVars: AppVarNames()})
	require.Len(t, cat.Plugins, 1)
	require.Equal(t, "xray-build-scan", cat.Plugins[0].Name)
	require.Equal(t, "alt-x", cat.Plugins[0].ShortCut)
}

func TestPluginEnvRequiresJFContext(t *testing.T) {
	_, err := Env(config.Context{ID: "local", FromJF: false})
	require.Error(t, err)
	require.Contains(t, err.Error(), "jf CLI")
	env, err := Env(config.Context{ID: "acme", FromJF: true})
	require.NoError(t, err)
	require.Equal(t, "acme", env["JFROG_CLI_SERVER_ID"])
}
