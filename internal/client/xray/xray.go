package xray

import (
	"context"
	"net/url"
	"sync"

	"github.com/rakeshavasarala/jf9s/internal/client"
	"github.com/rakeshavasarala/jf9s/internal/model"
)

type API struct {
	c      *client.Client
	mu     sync.Mutex
	v2     *bool
}

func New(c *client.Client) *API { return &API{c: c} }

type ViolationQuery struct {
	Severity string
	Type     string
	Watch    string
	Project  string
	Limit    int
	Offset   int
	Cursor   string
}

func (a *API) Violations(ctx context.Context, q ViolationQuery) (model.ViolationsResponse, string, error) {
	if a.useV2(ctx) {
		return a.violationsV2(ctx, q)
	}
	return a.violationsV1(ctx, q)
}

func (a *API) useV2(ctx context.Context) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.v2 != nil {
		return *a.v2
	}
	body := map[string]any{
		"filters": map[string]any{},
		"pagination": map[string]any{
			"limit": 1,
		},
	}
	_, err := a.c.PostJSON(ctx, "/xray/api/v2/violations", nil, body, nil)
	ok := err == nil
	if err != nil && !client.IsStatus(err, 404) {
		ok = false
	}
	a.v2 = &ok
	return ok
}

func (a *API) violationsV1(ctx context.Context, q ViolationQuery) (model.ViolationsResponse, string, error) {
	if q.Limit <= 0 {
		q.Limit = 100
	}
	filters := map[string]any{"include_details": true}
	if q.Severity != "" {
		filters["min_severity"] = q.Severity
	}
	if q.Type != "" {
		filters["violation_type"] = q.Type
	}
	if q.Watch != "" {
		filters["watch_name"] = q.Watch
	}
	payload := map[string]any{
		"filters": filters,
		"pagination": map[string]any{
			"order_by":  "created",
			"direction": "desc",
			"limit":     q.Limit,
			"offset":    q.Offset,
		},
	}
	query := url.Values{}
	if q.Project != "" {
		query.Set("projectKey", q.Project)
	}
	var resp model.ViolationsResponse
	_, err := a.c.PostJSON(ctx, "/xray/api/v1/violations", query, payload, &resp)
	next := ""
	if err == nil && q.Offset+len(resp.Violations) < resp.TotalViolations {
		next = itoa(q.Offset + len(resp.Violations))
	}
	return resp, next, err
}

func (a *API) violationsV2(ctx context.Context, q ViolationQuery) (model.ViolationsResponse, string, error) {
	if q.Limit <= 0 {
		q.Limit = 100
	}
	filters := map[string]any{}
	if q.Severity != "" {
		filters["min_severity"] = q.Severity
	}
	if q.Type != "" {
		filters["violation_type"] = q.Type
	}
	if q.Watch != "" {
		filters["watch_name"] = q.Watch
	}
	pagination := map[string]any{
		"limit":           q.Limit,
		"include_total":   true,
		"include_details": "summary",
	}
	if q.Cursor != "" {
		pagination["cursor"] = q.Cursor
	}
	payload := map[string]any{"filters": filters, "pagination": pagination}
	query := url.Values{}
	if q.Project != "" {
		query.Set("projectKey", q.Project)
	}
	var raw struct {
		TotalViolations int               `json:"total_violations"`
		Violations      []model.Violation `json:"violations"`
		PageInfo        struct {
			NextCursor string `json:"next_cursor"`
		} `json:"page_info"`
	}
	_, err := a.c.PostJSON(ctx, "/xray/api/v2/violations", query, payload, &raw)
	return model.ViolationsResponse{TotalViolations: raw.TotalViolations, Violations: raw.Violations}, raw.PageInfo.NextCursor, err
}

func (a *API) ArtifactSummary(ctx context.Context, path string) (map[string]any, []byte, error) {
	payload := map[string]any{"paths": []string{path}}
	resp, err := a.c.PostJSON(ctx, "/xray/api/v1/summary/artifact", nil, payload, nil)
	if err != nil {
		return nil, nil, err
	}
	var raw map[string]any
	_ = jsonUnmarshal(resp.Body, &raw)
	return raw, resp.Body, nil
}

func (a *API) ArtifactStatus(ctx context.Context, repo, path string) (map[string]any, error) {
	payload := map[string]any{"repo": repo, "path": path}
	var raw map[string]any
	_, err := a.c.PostJSON(ctx, "/xray/api/v1/artifact/status", nil, payload, &raw)
	return raw, err
}

func (a *API) ScanArtifact(ctx context.Context, repo, path string) error {
	payload := map[string]any{
		"componentID": repo + "/" + path,
	}
	body, _ := jsonMarshal(payload)
	_, err := a.c.Mutate(ctx, client.Op{
		Method:     "POST",
		Path:       "/xray/api/v1/scanArtifact",
		Body:       body,
		ContentType: "application/json",
		Summary:    "scan " + repo + "/" + path,
		Reversible: true,
	})
	return err
}

func (a *API) Watches(ctx context.Context) ([]map[string]any, error) {
	resp, err := a.c.Get(ctx, "/xray/api/v2/watches", nil)
	if err != nil {
		return nil, err
	}
	var list []map[string]any
	if err := jsonUnmarshal(resp.Body, &list); err == nil {
		return list, nil
	}
	var wrapped struct {
		Watches []map[string]any `json:"watches"`
	}
	if err := jsonUnmarshal(resp.Body, &wrapped); err != nil {
		return nil, err
	}
	return wrapped.Watches, nil
}

func (a *API) Policies(ctx context.Context) ([]map[string]any, error) {
	resp, err := a.c.Get(ctx, "/xray/api/v2/policies", nil)
	if err != nil {
		return nil, err
	}
	var list []map[string]any
	if err := jsonUnmarshal(resp.Body, &list); err == nil {
		return list, nil
	}
	var wrapped struct {
		Policies []map[string]any `json:"policies"`
	}
	if err := jsonUnmarshal(resp.Body, &wrapped); err != nil {
		return nil, err
	}
	return wrapped.Policies, nil
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
