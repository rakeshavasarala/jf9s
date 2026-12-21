package resource

import (
	"path"
	"strconv"

	"github.com/rakeshavasarala/jf9s/internal/config"
	"github.com/rakeshavasarala/jf9s/internal/model"
)

func projectVar(s Scope) string { return s.Get("project") }

func (v *reposView) VarNames() []string { return []string{"PROJECT", "REPO"} }
func (v *reposView) ScopeVarNames() []string {
	return []string{"PROJECT"}
}
func (v *reposView) Vars(s Scope, r *Row) map[string]string {
	out := map[string]string{"PROJECT": projectVar(s), "REPO": ""}
	if r != nil {
		out["REPO"] = r.Key
	}
	return out
}

func (v *treeView) VarNames() []string {
	return []string{"PROJECT", "REPO", "ITEM_PATH", "FILE", "ITEM_REF", "KIND", "SHA256", "SIZE"}
}
func (v *treeView) ScopeVarNames() []string { return []string{"PROJECT", "REPO"} }
func (v *treeView) Vars(s Scope, r *Row) map[string]string {
	out := map[string]string{
		"PROJECT": projectVar(s), "REPO": s.Get("repo"),
		"ITEM_PATH": "", "FILE": "", "ITEM_REF": "", "KIND": "", "SHA256": "", "SIZE": "",
	}
	if r == nil {
		return out
	}
	item, _ := r.Object.(model.TreeItem)
	itemPath := item.Path
	if itemPath == "" && len(r.Cells) > 0 {
		itemPath = r.Cells[0]
	}
	kind := "file"
	if item.Folder {
		kind = "folder"
	} else if len(r.Cells) > 1 && r.Cells[1] != "" {
		kind = r.Cells[1]
	}
	repo := item.Repo
	if repo == "" {
		repo = s.Get("repo")
	}
	out["REPO"] = repo
	out["ITEM_PATH"] = itemPath
	out["FILE"] = path.Base(itemPath)
	out["ITEM_REF"] = repo + "/" + itemPath
	out["KIND"] = kind
	if kind == "file" {
		out["SHA256"] = item.SHA256
		if item.Size > 0 {
			out["SIZE"] = strconv.FormatInt(item.Size, 10)
		}
	}
	return out
}

func (v *buildsView) VarNames() []string { return []string{"PROJECT", "BUILD"} }
func (v *buildsView) ScopeVarNames() []string {
	return []string{"PROJECT"}
}
func (v *buildsView) Vars(s Scope, r *Row) map[string]string {
	out := map[string]string{"PROJECT": projectVar(s), "BUILD": ""}
	if r != nil {
		out["BUILD"] = r.Key
	}
	return out
}

func (v *buildRunsView) VarNames() []string {
	return []string{"PROJECT", "BUILD", "BUILD_NUMBER"}
}
func (v *buildRunsView) ScopeVarNames() []string { return []string{"PROJECT", "BUILD"} }
func (v *buildRunsView) Vars(s Scope, r *Row) map[string]string {
	out := map[string]string{"PROJECT": projectVar(s), "BUILD": s.Get("build"), "BUILD_NUMBER": ""}
	if r != nil {
		out["BUILD_NUMBER"] = r.Key
	}
	return out
}

func (v *violationsView) VarNames() []string {
	return []string{"PROJECT", "ISSUE", "CVE", "WATCH"}
}
func (v *violationsView) ScopeVarNames() []string { return []string{"PROJECT"} }
func (v *violationsView) Vars(s Scope, r *Row) map[string]string {
	out := map[string]string{"PROJECT": projectVar(s), "ISSUE": "", "CVE": "", "WATCH": ""}
	if r == nil {
		return out
	}
	vio, _ := r.Object.(model.Violation)
	out["ISSUE"] = vio.IssueID
	out["CVE"] = vio.CVE
	out["WATCH"] = vio.WatchName
	if out["ISSUE"] == "" {
		out["ISSUE"] = r.Key
	}
	if out["CVE"] == "" && len(r.Cells) > 3 {
		out["CVE"] = r.Cells[3]
	}
	if out["WATCH"] == "" && len(r.Cells) > 6 {
		out["WATCH"] = r.Cells[6]
	}
	return out
}

func (v *usersView) VarNames() []string { return []string{"PROJECT", "USER"} }
func (v *usersView) ScopeVarNames() []string {
	return []string{"PROJECT"}
}
func (v *usersView) Vars(s Scope, r *Row) map[string]string {
	out := map[string]string{"PROJECT": projectVar(s), "USER": ""}
	if r != nil {
		out["USER"] = r.Key
	}
	return out
}

func (v *groupsView) VarNames() []string { return []string{"PROJECT", "GROUP"} }
func (v *groupsView) ScopeVarNames() []string {
	return []string{"PROJECT"}
}
func (v *groupsView) Vars(s Scope, r *Row) map[string]string {
	out := map[string]string{"PROJECT": projectVar(s), "GROUP": ""}
	if r != nil {
		out["GROUP"] = r.Key
	}
	return out
}

func (v *tokensView) VarNames() []string { return []string{"PROJECT", "TOKEN_ID"} }
func (v *tokensView) ScopeVarNames() []string {
	return []string{"PROJECT"}
}
func (v *tokensView) Vars(s Scope, r *Row) map[string]string {
	out := map[string]string{"PROJECT": projectVar(s), "TOKEN_ID": ""}
	if r != nil {
		out["TOKEN_ID"] = r.Key
	}
	return out
}

func (v *ctxView) VarNames() []string { return []string{"PROJECT", "NAME", "CTX_URL", "SOURCE"} }
func (v *ctxView) ScopeVarNames() []string {
	return []string{"PROJECT"}
}
func (v *ctxView) Vars(s Scope, r *Row) map[string]string {
	out := map[string]string{"PROJECT": projectVar(s), "NAME": "", "CTX_URL": "", "SOURCE": ""}
	if r == nil {
		return out
	}
	if c, ok := r.Object.(config.Context); ok {
		out["NAME"] = c.ID
		out["CTX_URL"] = c.URL
		out["SOURCE"] = c.Source
		return out
	}
	out["NAME"] = r.Key
	if len(r.Cells) > 1 {
		out["SOURCE"] = r.Cells[1]
	}
	if len(r.Cells) > 2 {
		out["CTX_URL"] = r.Cells[2]
	}
	return out
}
