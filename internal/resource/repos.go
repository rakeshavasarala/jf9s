package resource

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/rakeshavasarala/jf9s/internal/model"
)

type reposView struct{ b *Backend }

func NewRepos(b *Backend) Resource { return &reposView{b: b} }

func (v *reposView) Meta() Meta {
	return Meta{Name: "repos", Aliases: []string{"r", "repo"}, Title: "Repositories", Refresh: RefreshTimed, IntervalSec: 30}
}

func (v *reposView) Columns(wide bool) []Column {
	return visibleCols([]Column{
		col("KEY", 28, "string"),
		col("TYPE", 10, "string"),
		col("PKG", 10, "string"),
		col("PROJECT", 12, "string"),
		col("FILES", 10, "int"),
		col("SIZE", 12, "size"),
		col("% OF TOTAL", 10, "string"),
		col("REMOTE URL", 28, "string"),
		wideCol("LAST DEPLOYED", 14, "time"),
		wideCol("XRAY", 8, "string"),
	}, wide)
}

func (v *reposView) List(ctx context.Context, s Scope, cursor string) (Page, error) {
	offset := 0
	if cursor != "" {
		offset, _ = strconv.Atoi(cursor)
	}
	list, err := v.b.RT.ListRepositories(ctx, "", "", s.Get("project"), 500, offset)
	if err != nil {
		return Page{}, err
	}
	sizes := map[string]model.RepoSummary{}
	if info, err := v.b.RT.StorageInfo(ctx); err == nil {
		for _, r := range info.RepositoriesSummaryList {
			sizes[r.RepoKey] = r
		}
	} else {
		_ = err // sizes stay blank when storageinfo is unavailable
	}
	wide := true
	cols := v.Columns(wide)
	rows := make([]Row, 0, len(list.Repos))
	for _, repo := range list.Repos {
		sum := sizes[repo.Key]
		files := ""
		size := ""
		pct := ""
		var filesN int64
		var sizeN int64
		if sum.RepoKey != "" {
			filesN = sum.FilesCount
			files = Comma(sum.FilesCount)
			size = sum.UsedSpace
			sizeN = ParseSize(sum.UsedSpace)
			pct = sum.Percentage
		}
		project := repo.Project
		if project == "" {
			project = s.Get("project")
		}
		cells := []string{repo.Key, repo.Type, repo.PackageType, project, files, size, pct, repo.URL, "", ""}
		if len(cells) > len(cols) {
			cells = cells[:len(cols)]
		}
		rows = append(rows, Row{
			Key:    repo.Key,
			Cells:  cells,
			Sort:   []any{repo.Key, repo.Type, repo.PackageType, project, filesN, sizeN, pct, repo.URL, "", ""},
			Object: repo,
		})
	}
	next := ""
	if list.Paginated && list.NextOffset >= 0 {
		next = fmt.Sprintf("%d", list.NextOffset)
	}
	total := list.Total
	if total == 0 {
		total = len(rows)
	}
	return Page{Rows: rows, Next: next, Total: total}, nil
}

func (v *reposView) Describe(ctx context.Context, r Row) (Detail, error) {
	raw, err := v.Raw(ctx, r)
	if err != nil {
		return Detail{}, err
	}
	repo, _ := r.Object.(model.Repository)
	lines := []string{
		"Key: " + repo.Key,
		"Type: " + repo.Type,
		"Package: " + repo.PackageType,
		"URL: " + repo.URL,
		"Description: " + repo.Description,
	}
	return Detail{Title: repo.Key, Lines: lines, Raw: raw}, nil
}

func (v *reposView) Raw(ctx context.Context, r Row) ([]byte, error) {
	_, raw, err := v.b.RT.GetRepository(ctx, r.Key)
	if err != nil {
		return prettyJSON(r.Object), nil
	}
	return raw, nil
}

func (v *reposView) Actions(r Row, caps Capabilities) []Action {
	actions := []Action{
		{Binding: "d", Name: "describe"},
		{Binding: "y", Name: "yaml/json"},
		{Binding: "x", Name: "xray"},
	}
	repo, _ := r.Object.(model.Repository)
	if strings.EqualFold(repo.Type, "REMOTE") || strings.EqualFold(repo.Type, "remote") {
		actions = append(actions, Action{
			Binding: "z", Name: "zap cache", Mutates: true, Confirm: ConfirmYesNo,
			Run: func(ctx context.Context, r Row) (Result, error) {
				if err := v.b.RT.Zap(ctx, r.Key); err != nil {
					return Result{}, err
				}
				return Result{Message: "zapped " + r.Key, Refresh: true}, nil
			},
		})
	}
	return FilterActions(actions, caps)
}

func (v *reposView) Child(r Row) (string, Scope, bool) {
	return "tree", ScopeRepo(r.Key), true
}
