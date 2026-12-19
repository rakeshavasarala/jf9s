package artifactory

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/rakeshavasarala/jf9s/internal/client"
	"github.com/rakeshavasarala/jf9s/internal/model"
)

type API struct {
	c *client.Client
}

func New(c *client.Client) *API { return &API{c: c} }

type RepoList struct {
	Repos      []model.Repository
	Total      int
	Paginated  bool
	NextOffset int
}

func (a *API) ListRepositories(ctx context.Context, repoType, packageType, project string, limit, offset int) (RepoList, error) {
	q := url.Values{}
	if repoType != "" {
		q.Set("type", repoType)
	}
	if packageType != "" {
		q.Set("packageType", packageType)
	}
	if project != "" {
		q.Set("project", project)
	}
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
		q.Set("offset", strconv.Itoa(offset))
	}
	resp, err := a.c.Get(ctx, "/artifactory/api/repositories", q)
	if err != nil {
		return RepoList{}, err
	}
	var repos []model.Repository
	if err := jsonUnmarshal(resp.Body, &repos); err != nil {
		return RepoList{}, err
	}
	out := RepoList{Repos: repos, Total: len(repos)}
	if total := resp.Header.Get("X-Total-Count"); total != "" {
		out.Paginated = true
		if n, err := strconv.Atoi(total); err == nil {
			out.Total = n
		}
		out.NextOffset = offset + len(repos)
		if out.NextOffset >= out.Total {
			out.NextOffset = -1
		}
	}
	return out, nil
}

func (a *API) GetRepository(ctx context.Context, key string) (map[string]any, []byte, error) {
	resp, err := a.c.Get(ctx, "/artifactory/api/repositories/"+url.PathEscape(key), nil)
	if err != nil {
		return nil, nil, err
	}
	var raw map[string]any
	if err := jsonUnmarshal(resp.Body, &raw); err != nil {
		return nil, resp.Body, err
	}
	return raw, resp.Body, nil
}

func (a *API) StorageInfo(ctx context.Context) (model.StorageInfo, error) {
	var info model.StorageInfo
	_, err := a.c.GetJSON(ctx, "/artifactory/api/storageinfo", nil, &info)
	return info, err
}

func (a *API) AQL(ctx context.Context, query string) (model.AQLResult, error) {
	var result model.AQLResult
	_, err := a.c.PostText(ctx, "/artifactory/api/search/aql", query, &result, 60_000_000_000)
	if err != nil && strings.Contains(strings.ToLower(err.Error()), "sorting is not supported") {
		_, err = a.c.PostText(ctx, "/artifactory/api/search/aql", stripAQLSort(query), &result, 60_000_000_000)
	}
	return result, err
}

func stripAQLSort(query string) string {
	i := strings.Index(query, ".sort(")
	if i < 0 {
		return query
	}
	depth := 0
	for j := i + len(".sort(") - 1; j < len(query); j++ {
		switch query[j] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return query[:i] + query[j+1:]
			}
		}
	}
	return query[:i]
}

func (a *API) FolderAQL(ctx context.Context, repo, path string, offset, limit int) (model.AQLResult, error) {
	path = strings.Trim(path, "/")
	var b strings.Builder
	b.WriteString(`items.find({"repo":"`)
	b.WriteString(escapeAQL(repo))
	b.WriteString(`","path":"`)
	if path == "" {
		b.WriteString(".")
	} else {
		b.WriteString(escapeAQL(path))
	}
	b.WriteString(`","type":"any"})`)
	b.WriteString(`.include("repo","path","name","type","size","modified","modified_by","created","sha256","stat.downloads")`)
	b.WriteString(`.sort({"$asc":["name"]})`)
	fmt.Fprintf(&b, `.offset(%d).limit(%d)`, offset, limit)
	return a.AQL(ctx, b.String())
}

func (a *API) StorageItem(ctx context.Context, repo, path string) (model.FileInfo, []byte, error) {
	var info model.FileInfo
	resp, err := a.c.GetJSON(ctx, storagePath(repo, path), nil, &info)
	if err != nil {
		return info, nil, err
	}
	return info, resp.Body, nil
}

func (a *API) StorageProperties(ctx context.Context, repo, path string) (model.ItemProperties, []byte, error) {
	q := url.Values{}
	q.Set("properties", "")
	var props model.ItemProperties
	resp, err := a.c.Get(ctx, storagePath(repo, path), q)
	if err != nil {
		// Artifactory returns 404 when an item has no properties.
		if client.IsStatus(err, http.StatusNotFound) {
			return props, nil, nil
		}
		return props, nil, err
	}
	if err := jsonUnmarshal(resp.Body, &props); err != nil {
		return props, resp.Body, err
	}
	return props, resp.Body, nil
}

func (a *API) StorageStats(ctx context.Context, repo, path string) (model.FileStats, error) {
	q := url.Values{}
	q.Set("stats", "")
	var stats model.FileStats
	_, err := a.c.GetJSON(ctx, storagePath(repo, path), q, &stats)
	return stats, err
}

func (a *API) ListBuilds(ctx context.Context, project string) (model.AllBuilds, error) {
	q := url.Values{}
	if project != "" {
		q.Set("projectKey", project)
	}
	var builds model.AllBuilds
	_, err := a.c.GetJSON(ctx, "/artifactory/api/build", q, &builds)
	if client.IsStatus(err, http.StatusNotFound) {
		return model.AllBuilds{}, nil
	}
	return builds, err
}

func (a *API) ListBuildRuns(ctx context.Context, name, project string) (model.BuildRuns, error) {
	q := url.Values{}
	if project != "" {
		q.Set("projectKey", project)
	}
	var runs model.BuildRuns
	_, err := a.c.GetJSON(ctx, "/artifactory/api/build/"+url.PathEscape(name), q, &runs)
	return runs, err
}

func (a *API) GetBuildInfo(ctx context.Context, name, number, project string) (model.BuildInfoResponse, []byte, error) {
	q := url.Values{}
	if project != "" {
		q.Set("project", project)
	}
	resp, err := a.c.Get(ctx, "/artifactory/api/build/"+url.PathEscape(name)+"/"+url.PathEscape(number), q)
	if err != nil {
		return model.BuildInfoResponse{}, nil, err
	}
	var info model.BuildInfoResponse
	if err := jsonUnmarshal(resp.Body, &info); err != nil {
		return info, resp.Body, err
	}
	return info, resp.Body, nil
}

func (a *API) SetProperties(ctx context.Context, repo, path, props string, recursive bool) error {
	q := url.Values{}
	q.Set("properties", props)
	if !recursive {
		q.Set("recursive", "0")
	}
	_, err := a.c.Mutate(ctx, client.Op{
		Method:     http.MethodPut,
		Path:       storagePath(repo, path),
		Query:      q,
		Summary:    "set properties on " + repo + "/" + path,
		Reversible: true,
	})
	return err
}

func (a *API) DeleteProperties(ctx context.Context, repo, path, keys string, recursive bool) error {
	q := url.Values{}
	q.Set("properties", keys)
	if !recursive {
		q.Set("recursive", "0")
	}
	_, err := a.c.Mutate(ctx, client.Op{
		Method:     http.MethodDelete,
		Path:       storagePath(repo, path),
		Query:      q,
		Summary:    "delete properties on " + repo + "/" + path,
		Reversible: false,
	})
	return err
}

func (a *API) DeleteItem(ctx context.Context, repo, path string) error {
	_, err := a.c.Mutate(ctx, client.Op{
		Method:     http.MethodDelete,
		Path:       "/artifactory/" + escapePath(repo+"/"+strings.TrimPrefix(path, "/")),
		Summary:    "delete " + repo + "/" + path,
		Reversible: false,
	})
	return err
}

func (a *API) Copy(ctx context.Context, src, dst string, dry bool) ([]byte, error) {
	q := url.Values{}
	q.Set("to", "/"+strings.TrimPrefix(dst, "/"))
	if dry {
		q.Set("dry", "1")
	}
	op := client.Op{
		Method:     http.MethodPost,
		Path:       "/artifactory/api/copy/" + escapePath(src),
		Query:      q,
		Summary:    "copy " + src + " to " + dst,
		Reversible: true,
	}
	if dry {
		resp, err := a.c.Do(ctx, client.Request{Method: http.MethodPost, Path: op.Path, Query: q})
		if err != nil {
			return nil, err
		}
		return resp.Body, nil
	}
	resp, err := a.c.Mutate(ctx, op)
	if err != nil {
		return nil, err
	}
	return resp.Body, nil
}

func (a *API) Move(ctx context.Context, src, dst string, dry bool) ([]byte, error) {
	q := url.Values{}
	q.Set("to", "/"+strings.TrimPrefix(dst, "/"))
	if dry {
		q.Set("dry", "1")
	}
	op := client.Op{
		Method:     http.MethodPost,
		Path:       "/artifactory/api/move/" + escapePath(src),
		Query:      q,
		Summary:    "move " + src + " to " + dst,
		Reversible: false,
	}
	if dry {
		resp, err := a.c.Do(ctx, client.Request{Method: http.MethodPost, Path: op.Path, Query: q})
		if err != nil {
			return nil, err
		}
		return resp.Body, nil
	}
	resp, err := a.c.Mutate(ctx, op)
	if err != nil {
		return nil, err
	}
	return resp.Body, nil
}

func (a *API) Zap(ctx context.Context, repoPath string) error {
	_, err := a.c.Mutate(ctx, client.Op{
		Method:     http.MethodPost,
		Path:       "/artifactory/api/zap/" + escapePath(repoPath),
		Summary:    "zap cache " + repoPath,
		Reversible: true,
	})
	return err
}

func storagePath(repo, path string) string {
	path = strings.TrimPrefix(path, "/")
	if path == "" {
		return "/artifactory/api/storage/" + url.PathEscape(repo)
	}
	return "/artifactory/api/storage/" + url.PathEscape(repo) + "/" + escapePath(path)
}

func escapePath(p string) string {
	parts := strings.Split(strings.TrimPrefix(p, "/"), "/")
	for i, part := range parts {
		parts[i] = url.PathEscape(part)
	}
	return strings.Join(parts, "/")
}

func escapeAQL(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	return s
}

func jsonUnmarshal(data []byte, dest any) error {
	return unmarshal(data, dest)
}
