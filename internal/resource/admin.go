package resource

import (
	"context"
	"strings"
	"time"

	"github.com/rakeshavasarala/jf9s/internal/model"
)

type watchesView struct{ b *Backend }

func NewWatches(b *Backend) Resource { return &watchesView{b: b} }
func (v *watchesView) Meta() Meta {
	return Meta{Name: "watches", Title: "Watches", Refresh: RefreshTimed, IntervalSec: 30}
}
func (v *watchesView) Columns(wide bool) []Column {
	return []Column{col("NAME", 24, "string"), col("RESOURCES", 32, "string"), col("POLICIES", 24, "string")}
}
func (v *watchesView) List(ctx context.Context, s Scope, cursor string) (Page, error) {
	list, err := v.b.XR.Watches(ctx)
	if err != nil {
		return Page{}, err
	}
	rows := make([]Row, 0, len(list))
	for _, w := range list {
		name := AsString(w["name"])
		if name == "" {
			if g, ok := w["general_data"].(map[string]any); ok {
				name = AsString(g["name"])
			}
		}
		rows = append(rows, Row{Key: name, Cells: []string{name, AsString(w["resources"]), AsString(w["policies"])}, Sort: []any{name, "", ""}, Object: w})
	}
	return Page{Rows: rows, Total: len(rows)}, nil
}
func (v *watchesView) Describe(ctx context.Context, r Row) (Detail, error) {
	return Detail{Title: r.Key, Lines: r.Cells, Raw: prettyJSON(r.Object)}, nil
}
func (v *watchesView) Raw(ctx context.Context, r Row) ([]byte, error) {
	return prettyJSON(r.Object), nil
}
func (v *watchesView) Actions(r Row, caps Capabilities) []Action {
	return []Action{{Binding: "d", Name: "describe"}, {Binding: "y", Name: "yaml/json"}}
}
func (v *watchesView) Child(r Row) (string, Scope, bool) {
	return "policies", Scope{Filter: map[string]string{"watch": r.Key}}, true
}

type policiesView struct{ b *Backend }

func NewPolicies(b *Backend) Resource { return &policiesView{b: b} }
func (v *policiesView) Meta() Meta {
	return Meta{Name: "policies", Title: "Policies", Refresh: RefreshTimed, IntervalSec: 30}
}
func (v *policiesView) Columns(wide bool) []Column {
	return []Column{col("NAME", 24, "string"), col("TYPE", 14, "string"), col("RULES", 10, "int"), col("CREATED", 22, "time")}
}
func (v *policiesView) List(ctx context.Context, s Scope, cursor string) (Page, error) {
	list, err := v.b.XR.Policies(ctx)
	if err != nil {
		return Page{}, err
	}
	rows := make([]Row, 0, len(list))
	for _, p := range list {
		name := AsString(p["name"])
		rows = append(rows, Row{Key: name, Cells: []string{name, AsString(p["type"]), AsString(p["rules"]), AsString(p["created"])}, Sort: []any{name, AsString(p["type"]), int64(0), ParseTime(AsString(p["created"]))}, Object: p})
	}
	return Page{Rows: rows, Total: len(rows)}, nil
}
func (v *policiesView) Describe(ctx context.Context, r Row) (Detail, error) {
	return Detail{Title: r.Key, Lines: r.Cells, Raw: prettyJSON(r.Object)}, nil
}
func (v *policiesView) Raw(ctx context.Context, r Row) ([]byte, error) {
	return prettyJSON(r.Object), nil
}
func (v *policiesView) Actions(r Row, caps Capabilities) []Action {
	return []Action{{Binding: "d", Name: "describe"}, {Binding: "y", Name: "yaml/json"}}
}
func (v *policiesView) Child(r Row) (string, Scope, bool) {
	return "watches", Scope{Filter: map[string]string{"policy": r.Key}}, true
}

type usersView struct{ b *Backend }

func NewUsers(b *Backend) Resource { return &usersView{b: b} }
func (v *usersView) Meta() Meta {
	return Meta{Name: "users", Aliases: []string{"u"}, Title: "Users", AdminOnly: true, Refresh: RefreshTimed, IntervalSec: 30}
}
func (v *usersView) Columns(wide bool) []Column {
	return []Column{col("NAME", 18, "string"), col("REALM", 12, "string"), col("STATUS", 10, "string"), col("ADMIN", 8, "string"), col("GROUPS", 20, "string"), col("LAST LOGIN", 22, "time")}
}
func (v *usersView) List(ctx context.Context, s Scope, cursor string) (Page, error) {
	list, err := v.b.AC.Users(ctx, 1000, cursor)
	if err != nil {
		return Page{}, err
	}
	rows := make([]Row, 0, len(list.Users))
	for _, u := range list.Users {
		admin := "no"
		if u.Admin {
			admin = "yes"
		}
		rows = append(rows, Row{
			Key:    u.Username,
			Cells:  []string{u.Username, u.Realm, u.Status, admin, strings.Join(u.Groups, ","), u.LastLoggedIn},
			Sort:   []any{u.Username, u.Realm, u.Status, admin, strings.Join(u.Groups, ","), ParseTime(u.LastLoggedIn)},
			Object: u,
		})
	}
	return Page{Rows: rows, Next: list.Cursor, Total: len(rows)}, nil
}
func (v *usersView) Describe(ctx context.Context, r Row) (Detail, error) {
	user, raw, err := v.b.AC.User(ctx, r.Key)
	if err != nil {
		return Detail{Title: r.Key, Lines: r.Cells, Raw: prettyJSON(r.Object)}, nil
	}
	return Detail{Title: user.Username, Lines: r.Cells, Raw: raw}, nil
}
func (v *usersView) Raw(ctx context.Context, r Row) ([]byte, error) {
	_, raw, err := v.b.AC.User(ctx, r.Key)
	if err != nil {
		return prettyJSON(r.Object), nil
	}
	return raw, nil
}
func (v *usersView) Actions(r Row, caps Capabilities) []Action {
	return []Action{{Binding: "d", Name: "describe"}, {Binding: "y", Name: "yaml/json"}}
}
func (v *usersView) Child(r Row) (string, Scope, bool) {
	return "describe", JFScope(map[string]string{"query": r.Key}), true
}

type groupsView struct{ b *Backend }

func NewGroups(b *Backend) Resource { return &groupsView{b: b} }
func (v *groupsView) Meta() Meta {
	return Meta{Name: "groups", Title: "Groups", AdminOnly: true, Refresh: RefreshTimed, IntervalSec: 30}
}
func (v *groupsView) Columns(wide bool) []Column {
	return []Column{col("NAME", 24, "string"), col("REALM", 12, "string"), col("MEMBERS", 10, "int")}
}
func (v *groupsView) List(ctx context.Context, s Scope, cursor string) (Page, error) {
	list, err := v.b.AC.Groups(ctx, 1000, cursor)
	if err != nil {
		return Page{}, err
	}
	rows := make([]Row, 0, len(list.Groups))
	for _, g := range list.Groups {
		rows = append(rows, Row{Key: g.Name, Cells: []string{g.Name, "", ""}, Sort: []any{g.Name, "", int64(0)}, Object: g})
	}
	return Page{Rows: rows, Next: list.Cursor, Total: len(rows)}, nil
}
func (v *groupsView) Describe(ctx context.Context, r Row) (Detail, error) {
	return Detail{Title: r.Key, Lines: r.Cells, Raw: prettyJSON(r.Object)}, nil
}
func (v *groupsView) Raw(ctx context.Context, r Row) ([]byte, error) {
	return prettyJSON(r.Object), nil
}
func (v *groupsView) Actions(r Row, caps Capabilities) []Action {
	return []Action{{Binding: "d", Name: "describe"}, {Binding: "y", Name: "yaml/json"}}
}
func (v *groupsView) Child(r Row) (string, Scope, bool) { return "", Scope{}, false }

type permissionsView struct{ b *Backend }

func NewPermissions(b *Backend) Resource { return &permissionsView{b: b} }
func (v *permissionsView) Meta() Meta {
	return Meta{Name: "permissions", Title: "Permissions", AdminOnly: true, Refresh: RefreshTimed, IntervalSec: 30}
}
func (v *permissionsView) Columns(wide bool) []Column {
	return []Column{col("NAME", 28, "string"), col("REPOS", 24, "string"), col("BUILDS", 16, "string"), col("PRINCIPALS", 20, "string")}
}
func (v *permissionsView) List(ctx context.Context, s Scope, cursor string) (Page, error) {
	list, err := v.b.AC.Permissions(ctx, 1000, cursor)
	if err != nil {
		return Page{}, err
	}
	rows := make([]Row, 0, len(list.Permissions))
	for _, p := range list.Permissions {
		rows = append(rows, Row{Key: p.Name, Cells: []string{p.Name, "", "", ""}, Sort: []any{p.Name, "", "", ""}, Object: p})
	}
	return Page{Rows: rows, Next: list.Cursor, Total: len(rows)}, nil
}
func (v *permissionsView) Describe(ctx context.Context, r Row) (Detail, error) {
	_, raw, err := v.b.AC.Permission(ctx, r.Key)
	if err != nil {
		return Detail{Title: r.Key, Lines: r.Cells, Raw: prettyJSON(r.Object)}, nil
	}
	return Detail{Title: r.Key, Lines: r.Cells, Raw: raw}, nil
}
func (v *permissionsView) Raw(ctx context.Context, r Row) ([]byte, error) {
	_, raw, err := v.b.AC.Permission(ctx, r.Key)
	if err != nil {
		return prettyJSON(r.Object), nil
	}
	return raw, nil
}
func (v *permissionsView) Actions(r Row, caps Capabilities) []Action {
	return []Action{{Binding: "d", Name: "describe"}, {Binding: "y", Name: "yaml/json"}}
}
func (v *permissionsView) Child(r Row) (string, Scope, bool) { return "", Scope{}, false }

type tokensView struct{ b *Backend }

func NewTokens(b *Backend) Resource { return &tokensView{b: b} }
func (v *tokensView) Meta() Meta {
	return Meta{Name: "tokens", Aliases: []string{"tok"}, Title: "Tokens", Refresh: RefreshTimed, IntervalSec: 30}
}
func (v *tokensView) Columns(wide bool) []Column {
	return []Column{
		col("ID", 12, "string"), col("SUBJECT", 24, "string"), col("DESCRIPTION", 18, "string"),
		col("SCOPE", 18, "string"), col("ISSUED", 20, "time"), col("EXPIRES", 20, "time"),
		col("LAST USED", 20, "time"), col("REFRESHABLE", 12, "string"),
	}
}
func (v *tokensView) List(ctx context.Context, s Scope, cursor string) (Page, error) {
	list, err := v.b.AC.Tokens(ctx)
	if err != nil {
		return Page{}, err
	}
	rows := make([]Row, 0, len(list.Tokens))
	now := time.Now()
	for _, t := range list.Tokens {
		issued := time.Unix(t.IssuedAt, 0)
		expires := ""
		var expT time.Time
		if t.Expiry != nil && *t.Expiry > 0 {
			expT = time.Unix(*t.Expiry, 0)
			expires = expT.Format(time.RFC3339)
			if expT.Before(now) {
				expires = "EXPIRED " + expires
			} else if expT.Before(now.Add(7 * 24 * time.Hour)) {
				expires = "SOON " + expires
			}
		} else {
			expires = "never"
		}
		last := ""
		var lastT time.Time
		if t.LastUsed != nil {
			lastT = time.Unix(*t.LastUsed, 0)
			last = lastT.Format(time.RFC3339)
		}
		ref := "no"
		if t.Refreshable {
			ref = "yes"
		}
		rows = append(rows, Row{
			Key:    t.TokenID,
			Cells:  []string{t.TokenID, t.Subject, t.Description, t.Scope, issued.Format(time.RFC3339), expires, last, ref},
			Sort:   []any{t.TokenID, t.Subject, t.Description, t.Scope, issued, expT, lastT, ref},
			Object: t,
		})
	}
	return Page{Rows: rows, Total: len(rows)}, nil
}
func (v *tokensView) Describe(ctx context.Context, r Row) (Detail, error) {
	return Detail{Title: r.Key, Lines: r.Cells, Raw: prettyJSON(r.Object)}, nil
}
func (v *tokensView) Raw(ctx context.Context, r Row) ([]byte, error) {
	return prettyJSON(r.Object), nil
}
func (v *tokensView) Actions(r Row, caps Capabilities) []Action {
	return FilterActions([]Action{
		{Binding: "d", Name: "describe"},
		{Binding: "y", Name: "yaml/json"},
		{Binding: "ctrl-k", Name: "revoke", Mutates: true, Confirm: ConfirmType, Run: func(ctx context.Context, r Row) (Result, error) {
			if err := v.b.AC.RevokeToken(ctx, r.Key); err != nil {
				return Result{}, err
			}
			return Result{Message: "revoked " + r.Key, Refresh: true}, nil
		}},
	}, caps)
}
func (v *tokensView) Child(r Row) (string, Scope, bool) { return "", Scope{}, false }

type projectsView struct{ b *Backend }

func NewProjects(b *Backend) Resource { return &projectsView{b: b} }
func (v *projectsView) Meta() Meta {
	return Meta{Name: "projects", Aliases: []string{"proj"}, Title: "Projects", Refresh: RefreshTimed, IntervalSec: 30}
}
func (v *projectsView) Columns(wide bool) []Column {
	return []Column{col("KEY", 16, "string"), col("NAME", 24, "string"), col("STORAGE QUOTA", 14, "size"), col("REPOS", 8, "int"), col("MEMBERS", 8, "int")}
}
func (v *projectsView) List(ctx context.Context, s Scope, cursor string) (Page, error) {
	list, err := v.b.AC.Projects(ctx)
	if err != nil {
		return Page{}, err
	}
	rows := make([]Row, 0, len(list))
	for _, p := range list {
		rows = append(rows, Row{
			Key:    p.ProjectKey,
			Cells:  []string{p.ProjectKey, p.DisplayName, FormatBytes(p.StorageQuotaBytes), "", ""},
			Sort:   []any{p.ProjectKey, p.DisplayName, p.StorageQuotaBytes, int64(0), int64(0)},
			Object: p,
		})
	}
	return Page{Rows: rows, Total: len(rows)}, nil
}
func (v *projectsView) Describe(ctx context.Context, r Row) (Detail, error) {
	p, _ := r.Object.(model.Project)
	return Detail{Title: p.ProjectKey, Lines: r.Cells, Raw: prettyJSON(p)}, nil
}
func (v *projectsView) Raw(ctx context.Context, r Row) ([]byte, error) {
	return prettyJSON(r.Object), nil
}
func (v *projectsView) Actions(r Row, caps Capabilities) []Action {
	return []Action{{Binding: "d", Name: "describe"}, {Binding: "y", Name: "yaml/json"}}
}
func (v *projectsView) Child(r Row) (string, Scope, bool) {
	return "repos", JFScope(map[string]string{"project": r.Key}), true
}
