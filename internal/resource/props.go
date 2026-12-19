package resource

import (
	"context"
	"fmt"
	"strings"
)

type propsView struct {
	b    *Backend
	repo string
	path string
}

func NewProps(b *Backend) Resource { return &propsView{b: b} }

func (v *propsView) Meta() Meta {
	return Meta{Name: "props", Title: "Properties", Refresh: RefreshOnDemand}
}

func (v *propsView) Columns(wide bool) []Column {
	return []Column{col("KEY", 24, "string"), col("VALUE", 48, "string")}
}

func (v *propsView) List(ctx context.Context, s Scope, cursor string) (Page, error) {
	v.repo, v.path = s.Get("repo"), s.Get("path")
	props, _, err := v.b.RT.StorageProperties(ctx, s.Get("repo"), s.Get("path"))
	if err != nil {
		return Page{}, err
	}
	rows := make([]Row, 0, len(props.Properties))
	for k, vals := range props.Properties {
		val := strings.Join(vals, ", ")
		rows = append(rows, Row{Key: k, Cells: []string{k, val}, Sort: []any{k, val}, Object: vals})
	}
	return Page{Rows: rows, Total: len(rows)}, nil
}

func (v *propsView) Describe(ctx context.Context, r Row) (Detail, error) {
	return Detail{Title: r.Key, Lines: r.Cells, Raw: prettyJSON(r.Object)}, nil
}

func (v *propsView) Raw(ctx context.Context, r Row) ([]byte, error) {
	return prettyJSON(r.Object), nil
}

func (v *propsView) Actions(r Row, caps Capabilities) []Action {
	return FilterActions([]Action{
		{Binding: "a", Name: "add", Mutates: true, Confirm: ConfirmYesNo},
		{Binding: "e", Name: "edit", Mutates: true, Confirm: ConfirmYesNo},
		{Binding: "ctrl-d", Name: "delete", Mutates: true, Confirm: ConfirmYesNo, Run: func(ctx context.Context, row Row) (Result, error) {
			if err := v.b.RT.DeleteProperties(ctx, v.repo, v.path, row.Key, false); err != nil {
				return Result{}, err
			}
			return Result{Message: fmt.Sprintf("deleted property %s", row.Key), Refresh: true}, nil
		}},
	}, caps)
}

func (v *propsView) Child(r Row) (string, Scope, bool) { return "", Scope{}, false }
