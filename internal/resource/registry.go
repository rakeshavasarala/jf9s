package resource

func Registry(b *Backend) map[string]Resource {
	views := []Resource{
		NewCtx(b),
		NewRepos(b),
		NewTree(b),
		NewDescribe(b),
		NewProps(b),
		NewAQL(b),
		NewBuilds(b),
		NewBuildRuns(b),
		NewBuildArtifacts(b),
		NewViolations(b),
		NewWatches(b),
		NewPolicies(b),
		NewUsers(b),
		NewGroups(b),
		NewPermissions(b),
		NewTokens(b),
		NewProjects(b),
		NewPulse(b),
		NewLog(b),
	}
	m := make(map[string]Resource, len(views)*2)
	for _, v := range views {
		meta := v.Meta()
		m[meta.Name] = v
		for _, a := range meta.Aliases {
			m[a] = v
		}
	}
	return m
}

func Names(reg map[string]Resource) []string {
	seen := map[string]bool{}
	var names []string
	for name, r := range reg {
		canon := r.Meta().Name
		if seen[canon] {
			continue
		}
		seen[canon] = true
		names = append(names, canon)
		_ = name
	}
	return names
}
