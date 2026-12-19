package resource

import (
	"context"
	"fmt"
)

type logView struct{ b *Backend }

func NewLog(b *Backend) Resource { return &logView{b: b} }

func (v *logView) Meta() Meta {
	return Meta{Name: "log", Title: "Log", Refresh: RefreshOnDemand}
}

func (v *logView) Columns(wide bool) []Column {
	return []Column{
		col("TIME", 20, "time"),
		col("STATUS", 8, "int"),
		col("METHOD", 8, "string"),
		col("PATH", 40, "string"),
		col("REQUEST ID", 16, "string"),
	}
}

func (v *logView) List(ctx context.Context, s Scope, cursor string) (Page, error) {
	entries := v.b.Logs.Entries()
	rows := make([]Row, 0, len(entries))
	for i, e := range entries {
		rows = append(rows, Row{
			Key:    fmt.Sprintf("%d", i),
			Cells:  []string{e.Time.Format("15:04:05"), fmt.Sprintf("%d", e.Status), e.Method, e.Path, e.RequestID},
			Sort:   []any{e.Time, e.Status, e.Method, e.Path, e.RequestID},
			Object: e,
		})
	}
	return Page{Rows: rows, Total: len(rows)}, nil
}

func (v *logView) Describe(ctx context.Context, r Row) (Detail, error) {
	return Detail{Title: "log", Lines: []string{fmt.Sprint(r.Object)}, Raw: prettyJSON(r.Object)}, nil
}
func (v *logView) Raw(ctx context.Context, r Row) ([]byte, error) { return prettyJSON(r.Object), nil }
func (v *logView) Actions(r Row, caps Capabilities) []Action {
	return []Action{{Binding: "d", Name: "describe"}, {Binding: "y", Name: "yaml/json"}}
}
func (v *logView) Child(r Row) (string, Scope, bool) { return "", Scope{}, false }
