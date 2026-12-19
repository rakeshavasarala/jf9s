package resource

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

type aqlView struct{ b *Backend }

func NewAQL(b *Backend) Resource { return &aqlView{b: b} }

func (v *aqlView) Meta() Meta {
	return Meta{Name: "aql", Title: "AQL", Refresh: RefreshOnDemand}
}

func (v *aqlView) Columns(wide bool) []Column {
	return []Column{col("RESULT", 80, "string")}
}

func (v *aqlView) List(ctx context.Context, s Scope, cursor string) (Page, error) {
	query := strings.TrimSpace(s.Get("query"))
	if query == "" {
		return Page{Total: 0}, nil
	}
	offset := 0
	if cursor != "" {
		offset, _ = strconv.Atoi(cursor)
	}
	if !strings.Contains(query, ".offset(") {
		query = fmt.Sprintf("%s.offset(%d).limit(500)", query, offset)
	}
	result, err := v.b.RT.AQL(ctx, query)
	if err != nil {
		return Page{}, err
	}
	keys := includeKeys(result.Results)
	rows := make([]Row, 0, len(result.Results))
	for i, item := range result.Results {
		cells := make([]string, len(keys))
		sortv := make([]any, len(keys))
		for j, k := range keys {
			cells[j] = AsString(item[k])
			sortv[j] = item[k]
		}
		key := AsString(item["repo"]) + "/" + AsString(item["path"]) + "/" + AsString(item["name"])
		if key == "//" {
			key = fmt.Sprintf("%d", i)
		}
		rows = append(rows, Row{Key: key, Cells: cells, Sort: sortv, Object: item})
	}
	next := ""
	if result.Range.Total > offset+len(rows) {
		next = fmt.Sprintf("%d", offset+len(rows))
	}
	return Page{Rows: rows, Next: next, Total: result.Range.Total}, nil
}

func includeKeys(results []map[string]any) []string {
	seen := map[string]bool{}
	var keys []string
	preferred := []string{"repo", "path", "name", "type", "size", "modified", "created"}
	for _, k := range preferred {
		for _, item := range results {
			if _, ok := item[k]; ok {
				keys = append(keys, k)
				seen[k] = true
				break
			}
		}
	}
	var extra []string
	for _, item := range results {
		for k := range item {
			if !seen[k] {
				seen[k] = true
				extra = append(extra, k)
			}
		}
	}
	sort.Strings(extra)
	return append(keys, extra...)
}

func (v *aqlView) Describe(ctx context.Context, r Row) (Detail, error) {
	return Detail{Title: r.Key, Lines: r.Cells, Raw: prettyJSON(r.Object)}, nil
}
func (v *aqlView) Raw(ctx context.Context, r Row) ([]byte, error) { return prettyJSON(r.Object), nil }
func (v *aqlView) Actions(r Row, caps Capabilities) []Action {
	return []Action{{Binding: "d", Name: "describe"}, {Binding: "y", Name: "yaml/json"}, {Binding: "s", Name: "save query"}}
}
func (v *aqlView) Child(r Row) (string, Scope, bool) {
	item, _ := r.Object.(map[string]any)
	repo := AsString(item["repo"])
	p := strings.Trim(AsString(item["path"])+"/"+AsString(item["name"]), "/")
	if repo == "" {
		return "", Scope{}, false
	}
	return "describe", ScopeRepoPath(repo, p), true
}

func AQLColumns(page Page) []Column {
	if len(page.Rows) == 0 {
		return []Column{col("RESULT", 80, "string")}
	}
	item, _ := page.Rows[0].Object.(map[string]any)
	keys := includeKeys([]map[string]any{item})
	cols := make([]Column, len(keys))
	for i, k := range keys {
		cols[i] = col(strings.ToUpper(k), 16, "string")
	}
	return cols
}
