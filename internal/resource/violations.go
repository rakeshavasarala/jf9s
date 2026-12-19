package resource

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/rakeshavasarala/jf9s/internal/client/xray"
	"github.com/rakeshavasarala/jf9s/internal/model"
)

type violationsView struct{ b *Backend }

func NewViolations(b *Backend) Resource { return &violationsView{b: b} }

func (v *violationsView) Meta() Meta {
	return Meta{Name: "violations", Aliases: []string{"v", "vio"}, Title: "Violations", Refresh: RefreshTimed, IntervalSec: 30}
}

func (v *violationsView) Columns(wide bool) []Column {
	return []Column{
		col("SEVERITY", 10, "string"),
		col("TYPE", 14, "string"),
		col("ISSUE", 18, "string"),
		col("CVE", 16, "string"),
		col("SUMMARY", 32, "string"),
		col("IMPACTED", 24, "string"),
		col("WATCH", 14, "string"),
		col("POLICY", 14, "string"),
		col("CREATED", 22, "time"),
	}
}

func (v *violationsView) List(ctx context.Context, s Scope, cursor string) (Page, error) {
	q := xray.ViolationQuery{Project: s.Get("project"), Limit: 100, Cursor: cursor}
	if s.Filter != nil {
		q.Severity = s.Filter["severity"]
		q.Type = s.Filter["type"]
		q.Watch = s.Filter["watch"]
	}
	if cursor != "" && !strings.Contains(cursor, ".") {
		q.Offset, _ = strconv.Atoi(cursor)
		if q.Offset > 0 {
			q.Cursor = ""
		}
	}
	resp, next, err := v.b.XR.Violations(ctx, q)
	if err != nil {
		return Page{}, err
	}
	rows := make([]Row, 0, len(resp.Violations))
	for i, vio := range resp.Violations {
		impacted := ""
		if len(vio.ImpactedArtifacts) > 0 {
			impacted = vio.ImpactedArtifacts[0]
		}
		created := ParseTime(vio.Created)
		key := vio.IssueID
		if key == "" {
			key = fmt.Sprintf("%d", i)
		}
		rows = append(rows, Row{
			Key:    key,
			Cells:  []string{vio.Severity, vio.Type, vio.IssueID, vio.CVE, vio.Description, impacted, vio.WatchName, "", vio.Created},
			Sort:   []any{vio.Severity, vio.Type, vio.IssueID, vio.CVE, vio.Description, impacted, vio.WatchName, "", created},
			Object: vio,
		})
	}
	return Page{Rows: rows, Next: next, Total: resp.TotalViolations}, nil
}

func (v *violationsView) Describe(ctx context.Context, r Row) (Detail, error) {
	vio, _ := r.Object.(model.Violation)
	lines := []string{
		"Severity: " + vio.Severity,
		"Type: " + vio.Type,
		"Issue: " + vio.IssueID,
		"Watch: " + vio.WatchName,
		"Summary: " + vio.Description,
		"Impacted: " + strings.Join(vio.ImpactedArtifacts, ", "),
	}
	return Detail{Title: vio.IssueID, Lines: lines, Raw: prettyJSON(vio)}, nil
}
func (v *violationsView) Raw(ctx context.Context, r Row) ([]byte, error) {
	return prettyJSON(r.Object), nil
}
func (v *violationsView) Actions(r Row, caps Capabilities) []Action {
	return []Action{{Binding: "d", Name: "describe"}, {Binding: "y", Name: "yaml/json"}}
}
func (v *violationsView) Child(r Row) (string, Scope, bool) {
	vio, _ := r.Object.(model.Violation)
	if len(vio.ImpactedArtifacts) == 0 {
		return "describe", Scope{}, true
	}
	p := vio.ImpactedArtifacts[0]
	parts := strings.SplitN(p, "/", 2)
	if len(parts) == 2 {
		repo := parts[0]
		path := parts[1]
		if repo == "default" {
			rest := strings.SplitN(path, "/", 2)
			if len(rest) == 2 {
				repo, path = rest[0], rest[1]
			}
		}
		return "describe", ScopeRepoPath(repo, path), true
	}
	return "describe", Scope{}, true
}
