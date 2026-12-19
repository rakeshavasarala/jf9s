package resource

import (
	"context"
	"fmt"
)

type ctxView struct{ b *Backend }

func NewCtx(b *Backend) Resource { return &ctxView{b: b} }

func (v *ctxView) Meta() Meta {
	return Meta{Name: "ctx", Title: "Contexts", Refresh: RefreshOnDemand}
}

func (v *ctxView) Columns(wide bool) []Column {
	return visibleCols([]Column{
		col("ID", 16, "string"),
		col("SOURCE", 10, "string"),
		col("URL", 36, "string"),
		col("AUTH", 12, "string"),
		col("READONLY", 10, "string"),
		col("PING", 10, "string"),
	}, wide)
}

func (v *ctxView) List(ctx context.Context, s Scope, cursor string) (Page, error) {
	rows := make([]Row, 0, len(v.b.Contexts))
	for _, c := range v.b.Contexts {
		ping := ""
		if v.b.OnPing != nil {
			ping = v.b.OnPing(c.ID)
		}
		ro := "no"
		if c.ReadOnly {
			ro = "yes"
		}
		auth := c.AuthType()
		if c.DisabledReason != "" {
			auth = "unavailable"
		}
		rows = append(rows, Row{
			Key:    c.ID,
			Cells:  []string{c.ID, c.Source, c.URL, auth, ro, ping},
			Sort:   []any{c.ID, c.Source, c.URL, auth, ro, ping},
			Object: c,
		})
	}
	return Page{Rows: rows, Total: len(rows)}, nil
}

func (v *ctxView) Describe(ctx context.Context, r Row) (Detail, error) {
	return Detail{Title: r.Key, Lines: r.Cells, Raw: prettyJSON(r.Object)}, nil
}

func (v *ctxView) Raw(ctx context.Context, r Row) ([]byte, error) {
	return prettyJSON(r.Object), nil
}

func (v *ctxView) Actions(r Row, caps Capabilities) []Action {
	return []Action{
		{Binding: "d", Name: "describe"},
		{Binding: "ctrl-r", Name: "re-ping"},
	}
}

func (v *ctxView) Child(r Row) (string, Scope, bool) {
	return "", Scope{}, false
}

func FormatCtxHint(id string) string {
	return fmt.Sprintf("switch to %s", id)
}
