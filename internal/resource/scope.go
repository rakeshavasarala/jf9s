package resource

// JFScope builds a jf9s scope from named levels.
func JFScope(levels map[string]string) Scope {
	return Scope{Levels: levels}
}

func ScopeRepo(repo string) Scope {
	return JFScope(map[string]string{"repo": repo})
}

func ScopeRepoPath(repo, path string) Scope {
	return JFScope(map[string]string{"repo": repo, "path": path})
}
