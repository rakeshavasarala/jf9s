package resource

import (
	"context"
	"strings"

	"github.com/rakeshavasarala/jf9s/internal/model"
)

type buildsView struct{ b *Backend }

func NewBuilds(b *Backend) Resource { return &buildsView{b: b} }

func (v *buildsView) Meta() Meta {
	return Meta{Name: "builds", Aliases: []string{"b"}, Title: "Builds", Refresh: RefreshTimed, IntervalSec: 30}
}

func (v *buildsView) Columns(wide bool) []Column {
	return []Column{
		col("NAME", 28, "string"),
		col("LATEST", 16, "string"),
		col("LAST STARTED", 24, "time"),
		col("PROJECT", 12, "string"),
	}
}

func (v *buildsView) List(ctx context.Context, s Scope, cursor string) (Page, error) {
	all, err := v.b.RT.ListBuilds(ctx, s.Get("project"))
	if err != nil {
		return Page{}, err
	}
	rows := make([]Row, 0, len(all.Builds))
	for _, bld := range all.Builds {
		name := strings.TrimPrefix(bld.URI, "/")
		started := ParseTime(bld.LastStarted)
		rows = append(rows, Row{
			Key:    name,
			Cells:  []string{name, "", bld.LastStarted, s.Get("project")},
			Sort:   []any{name, "", started, s.Get("project")},
			Object: bld,
		})
	}
	return Page{Rows: rows, Total: len(rows)}, nil
}

func (v *buildsView) Describe(ctx context.Context, r Row) (Detail, error) {
	return Detail{Title: r.Key, Lines: r.Cells, Raw: prettyJSON(r.Object)}, nil
}
func (v *buildsView) Raw(ctx context.Context, r Row) ([]byte, error) {
	return prettyJSON(r.Object), nil
}
func (v *buildsView) Actions(r Row, caps Capabilities) []Action {
	return []Action{{Binding: "d", Name: "describe"}, {Binding: "y", Name: "yaml/json"}}
}
func (v *buildsView) Child(r Row) (string, Scope, bool) {
	return "buildruns", JFScope(map[string]string{"build": r.Key}), true
}

type buildRunsView struct{ b *Backend }

func NewBuildRuns(b *Backend) Resource { return &buildRunsView{b: b} }

func (v *buildRunsView) Meta() Meta {
	return Meta{Name: "buildruns", Title: "Build runs", Refresh: RefreshTimed, IntervalSec: 30}
}

func (v *buildRunsView) Columns(wide bool) []Column {
	return []Column{
		col("NUMBER", 12, "string"),
		col("STARTED", 24, "time"),
		col("AGENT", 14, "string"),
		col("VCS REVISION", 16, "string"),
		col("MODULES", 8, "int"),
		col("ARTIFACTS", 10, "int"),
		col("PROMOTION", 12, "string"),
	}
}

func (v *buildRunsView) List(ctx context.Context, s Scope, cursor string) (Page, error) {
	runs, err := v.b.RT.ListBuildRuns(ctx, s.Get("build"), s.Get("project"))
	if err != nil {
		return Page{}, err
	}
	rows := make([]Row, 0, len(runs.BuildsNumbers))
	for _, n := range runs.BuildsNumbers {
		num := strings.TrimPrefix(n.URI, "/")
		started := ParseTime(n.Started)
		rows = append(rows, Row{
			Key:    num,
			Cells:  []string{num, n.Started, "", "", "", "", ""},
			Sort:   []any{num, started, "", "", int64(0), int64(0), ""},
			Object: n,
		})
	}
	return Page{Rows: rows, Total: len(rows)}, nil
}

func (v *buildRunsView) Describe(ctx context.Context, r Row) (Detail, error) {
	return Detail{Title: r.Key, Lines: r.Cells, Raw: prettyJSON(r.Object)}, nil
}
func (v *buildRunsView) Raw(ctx context.Context, r Row) ([]byte, error) {
	return prettyJSON(r.Object), nil
}
func (v *buildRunsView) Actions(r Row, caps Capabilities) []Action {
	return []Action{{Binding: "d", Name: "describe"}, {Binding: "y", Name: "yaml/json"}, {Binding: "x", Name: "xray"}}
}
func (v *buildRunsView) Child(r Row) (string, Scope, bool) {
	return "buildartifacts", JFScope(map[string]string{"buildNo": r.Key}), true
}

type buildArtifactsView struct {
	b *Backend
}

func NewBuildArtifacts(b *Backend) Resource { return &buildArtifactsView{b: b} }

func (v *buildArtifactsView) Meta() Meta {
	return Meta{Name: "buildartifacts", Title: "Build artifacts", Refresh: RefreshOnDemand}
}

func (v *buildArtifactsView) Columns(wide bool) []Column {
	return []Column{
		col("MODULE", 24, "string"),
		col("NAME", 28, "string"),
		col("TYPE", 10, "string"),
		col("SHA1", 16, "string"),
		col("SCOPE", 12, "string"),
	}
}

func (v *buildArtifactsView) List(ctx context.Context, s Scope, cursor string) (Page, error) {
	info, _, err := v.b.RT.GetBuildInfo(ctx, s.Get("build"), s.Get("buildNo"), s.Get("project"))
	if err != nil {
		return Page{}, err
	}
	showDeps := s.Filter["deps"] == "1"
	var rows []Row
	for _, mod := range info.BuildInfo.Modules {
		if showDeps {
			for _, d := range mod.Dependencies {
				scope := strings.Join(d.Scopes, ",")
				rows = append(rows, Row{
					Key:    mod.ID + "/" + d.ID,
					Cells:  []string{mod.ID, d.ID, d.Type, ShortSHA(d.SHA1), scope},
					Sort:   []any{mod.ID, d.ID, d.Type, d.SHA1, scope},
					Object: d,
				})
			}
			continue
		}
		for _, a := range mod.Artifacts {
			rows = append(rows, Row{
				Key:    mod.ID + "/" + a.Name,
				Cells:  []string{mod.ID, a.Name, a.Type, ShortSHA(a.SHA1), ""},
				Sort:   []any{mod.ID, a.Name, a.Type, a.SHA1, ""},
				Object: a,
			})
		}
	}
	return Page{Rows: rows, Total: len(rows)}, nil
}

func (v *buildArtifactsView) Describe(ctx context.Context, r Row) (Detail, error) {
	return Detail{Title: r.Key, Lines: r.Cells, Raw: prettyJSON(r.Object)}, nil
}
func (v *buildArtifactsView) Raw(ctx context.Context, r Row) ([]byte, error) {
	return prettyJSON(r.Object), nil
}
func (v *buildArtifactsView) Actions(r Row, caps Capabilities) []Action {
	return []Action{{Binding: "tab", Name: "toggle deps"}, {Binding: "d", Name: "describe"}, {Binding: "y", Name: "yaml/json"}}
}
func (v *buildArtifactsView) Child(r Row) (string, Scope, bool) {
	if a, ok := r.Object.(model.BuildArtifact); ok && a.Name != "" {
		return "tree", JFScope(map[string]string{"path": a.Name}), true
	}
	return "", Scope{}, false
}
