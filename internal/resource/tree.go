package resource

import (
	"context"
	"fmt"
	"path"
	"strconv"
	"strings"

	"github.com/rakeshavasarala/jf9s/internal/client"
	"github.com/rakeshavasarala/jf9s/internal/model"
)

type treeView struct{ b *Backend }

func NewTree(b *Backend) Resource { return &treeView{b: b} }

func (v *treeView) Meta() Meta {
	return Meta{Name: "tree", Aliases: []string{"ls"}, Title: "Tree", Refresh: RefreshTimed, IntervalSec: 30}
}

func (v *treeView) Columns(wide bool) []Column {
	return visibleCols([]Column{
		col("NAME", 32, "string"),
		col("KIND", 8, "string"),
		col("SIZE", 12, "size"),
		col("MODIFIED", 20, "time"),
		col("MODIFIED BY", 14, "string"),
		col("SHA256", 14, "string"),
		col("DOWNLOADS", 10, "int"),
	}, wide)
}

func (v *treeView) List(ctx context.Context, s Scope, cursor string) (Page, error) {
	offset := 0
	if cursor != "" {
		offset, _ = strconv.Atoi(cursor)
	}
	limit := 500
	result, err := v.b.RT.FolderAQL(ctx, s.Get("repo"), s.Get("path"), offset, limit)
	if err != nil {
		if client.IsStatus(err, 403) || client.IsStatus(err, 400) || client.IsStatus(err, 404) {
			return v.fallback(ctx, s)
		}
		return Page{}, err
	}
	rows := make([]Row, 0, len(result.Results))
	for _, item := range result.Results {
		name := AsString(item["name"])
		if name == "." {
			continue
		}
		kind := "file"
		if strings.EqualFold(AsString(item["type"]), "folder") {
			kind = "folder"
		}
		sizeN := AsInt(item["size"])
		modified := ParseTime(AsString(item["modified"]))
		downloads := int64(0)
		if stats, ok := item["stats"].([]any); ok && len(stats) > 0 {
			if m, ok := stats[0].(map[string]any); ok {
				downloads = AsInt(m["downloads"])
			}
		}
		p := AsString(item["path"])
		key := path.Join(s.Get("repo"), p, name)
		ti := model.TreeItem{
			Repo: s.Get("repo"), Path: strings.Trim(path.Join(p, name), "/"), Name: name,
			Folder: kind == "folder", Size: sizeN, Modified: modified,
			ModifiedBy: AsString(item["modified_by"]), SHA256: AsString(item["sha256"]), Downloads: downloads,
		}
		if p == "." {
			ti.Path = name
		}
		rows = append(rows, Row{
			Key: key,
			Cells: []string{
				name, kind, FormatBytes(sizeN), AsString(item["modified"]), ti.ModifiedBy, ShortSHA(ti.SHA256), Comma(downloads),
			},
			Sort:   []any{name, kind, sizeN, modified, ti.ModifiedBy, ti.SHA256, downloads},
			Object: ti,
		})
	}
	next := ""
	total := result.Range.Total
	if offset+len(rows) < total && len(rows) == limit {
		next = fmt.Sprintf("%d", offset+len(rows))
	}
	if total == 0 {
		total = len(rows)
	}
	return Page{Rows: rows, Next: next, Total: total}, nil
}

func (v *treeView) fallback(ctx context.Context, s Scope) (Page, error) {
	info, _, err := v.b.RT.StorageItem(ctx, s.Get("repo"), s.Get("path"))
	if err != nil {
		return Page{}, err
	}
	rows := make([]Row, 0, len(info.Children))
	for _, ch := range info.Children {
		name := strings.TrimPrefix(ch.URI, "/")
		kind := "file"
		if ch.Folder {
			kind = "folder"
		}
		itemPath := strings.Trim(path.Join(s.Get("path"), name), "/")
		ti := model.TreeItem{Repo: s.Get("repo"), Path: itemPath, Name: name, Folder: ch.Folder}
		rows = append(rows, Row{
			Key:    s.Get("repo") + "/" + itemPath,
			Cells:  []string{name, kind, "", "", "", "", ""},
			Sort:   []any{name, kind, int64(0), ti.Modified, "", "", int64(0)},
			Object: ti,
		})
	}
	return Page{Rows: rows, Total: len(rows)}, nil
}

func (v *treeView) Describe(ctx context.Context, r Row) (Detail, error) {
	item, _ := r.Object.(model.TreeItem)
	info, raw, err := v.b.RT.StorageItem(ctx, item.Repo, item.Path)
	if err != nil {
		return Detail{}, err
	}
	lines := []string{
		"Repo: " + info.Repo,
		"Path: " + info.Path,
		"Size: " + info.Size,
		"Modified: " + info.LastModified,
		"Modified by: " + info.ModifiedBy,
	}
	return Detail{Title: item.Name, Lines: lines, Raw: raw}, nil
}

func (v *treeView) Raw(ctx context.Context, r Row) ([]byte, error) {
	item, _ := r.Object.(model.TreeItem)
	_, raw, err := v.b.RT.StorageItem(ctx, item.Repo, item.Path)
	return raw, err
}

func (v *treeView) Actions(r Row, caps Capabilities) []Action {
	item, _ := r.Object.(model.TreeItem)
	actions := []Action{
		{Binding: "d", Name: "describe"},
		{Binding: "y", Name: "yaml/json"},
		{Binding: "p", Name: "props"},
		{Binding: "x", Name: "xray"},
		{Binding: "u", Name: "copy URL"},
		{Binding: "o", Name: "open"},
		{Binding: "c", Name: "copy", Mutates: true, Confirm: ConfirmYesNo},
		{Binding: "m", Name: "move", Mutates: true, Confirm: ConfirmYesNo},
		{Binding: "ctrl-d", Name: "delete", Mutates: true, Confirm: ConfirmYesNo, Run: func(ctx context.Context, r Row) (Result, error) {
			it, _ := r.Object.(model.TreeItem)
			if err := v.b.RT.DeleteItem(ctx, it.Repo, it.Path); err != nil {
				return Result{}, err
			}
			return Result{Message: "deleted " + it.Repo + "/" + it.Path, Refresh: true}, nil
		}},
	}
	_ = item
	return FilterActions(actions, caps)
}

func (v *treeView) Child(r Row) (string, Scope, bool) {
	item, ok := r.Object.(model.TreeItem)
	if !ok {
		return "", Scope{}, false
	}
	if item.Folder {
		return "tree", ScopeRepoPath(item.Repo, item.Path), true
	}
	return "describe", ScopeRepoPath(item.Repo, item.Path), true
}
