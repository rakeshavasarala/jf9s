package resource

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/rakeshavasarala/jf9s/internal/model"
)

type describeView struct{ b *Backend }

func NewDescribe(b *Backend) Resource { return &describeView{b: b} }

func (v *describeView) Meta() Meta {
	return Meta{Name: "describe", Aliases: []string{"item"}, Title: "Describe", Refresh: RefreshOnDemand}
}

func (v *describeView) Columns(wide bool) []Column {
	return []Column{col("KEY", 20, "string"), col("VALUE", 60, "string")}
}

func (v *describeView) List(ctx context.Context, s Scope, cursor string) (Page, error) {
	var (
		info             model.FileInfo
		props            model.ItemProperties
		stats            model.FileStats
		raw              []byte
		err1, err2, err3 error
		wg               sync.WaitGroup
	)
	wg.Add(3)
	go func() { defer wg.Done(); info, raw, err1 = v.b.RT.StorageItem(ctx, s.Get("repo"), s.Get("path")) }()
	go func() { defer wg.Done(); props, _, err2 = v.b.RT.StorageProperties(ctx, s.Get("repo"), s.Get("path")) }()
	go func() { defer wg.Done(); stats, err3 = v.b.RT.StorageStats(ctx, s.Get("repo"), s.Get("path")) }()
	wg.Wait()
	if err1 != nil {
		return Page{}, err1
	}
	_ = err2
	_ = err3
	pairs := [][2]string{
		{"repo", info.Repo},
		{"path", info.Path},
		{"size", info.Size},
		{"created", info.Created},
		{"createdBy", info.CreatedBy},
		{"modified", info.LastModified},
		{"modifiedBy", info.ModifiedBy},
		{"mimeType", info.MimeType},
		{"downloadUri", info.DownloadURI},
		{"downloads", fmt.Sprintf("%d", stats.DownloadCount)},
	}
	for k, val := range info.Checksums {
		pairs = append(pairs, [2]string{"checksum." + k, val})
	}
	for k, vals := range props.Properties {
		pairs = append(pairs, [2]string{"prop." + k, fmt.Sprint(vals)})
	}
	if v.b.XrayAvailable {
		pairs = append(pairs, [2]string{"xray", "available"})
	}
	rows := make([]Row, 0, len(pairs))
	for _, p := range pairs {
		rows = append(rows, Row{Key: p[0], Cells: []string{p[0], p[1]}, Sort: []any{p[0], p[1]}, Object: p})
	}
	_ = raw
	return Page{Rows: rows, Total: len(rows)}, nil
}

func (v *describeView) Describe(ctx context.Context, r Row) (Detail, error) {
	return Detail{Title: r.Key, Lines: r.Cells, Raw: prettyJSON(r.Object)}, nil
}

func (v *describeView) Raw(ctx context.Context, r Row) ([]byte, error) {
	return json.MarshalIndent(r.Object, "", "  ")
}

func (v *describeView) Actions(r Row, caps Capabilities) []Action {
	return []Action{
		{Binding: "y", Name: "raw JSON"},
		{Binding: "p", Name: "props"},
	}
}

func (v *describeView) Child(r Row) (string, Scope, bool) { return "", Scope{}, false }
