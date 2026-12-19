package access

import (
	"context"
	"net/url"
	"strconv"

	"github.com/rakeshavasarala/jf9s/internal/client"
	"github.com/rakeshavasarala/jf9s/internal/model"
)

type API struct {
	c *client.Client
}

func New(c *client.Client) *API { return &API{c: c} }

func (a *API) Users(ctx context.Context, limit int, cursor string) (model.UserList, error) {
	if limit <= 0 {
		limit = 1000
	}
	q := url.Values{}
	q.Set("limit", strconv.Itoa(limit))
	if cursor != "" {
		q.Set("cursor", cursor)
	}
	var list model.UserList
	_, err := a.c.GetJSON(ctx, "/access/api/v2/users", q, &list)
	return list, err
}

func (a *API) User(ctx context.Context, username string) (model.User, []byte, error) {
	resp, err := a.c.Get(ctx, "/access/api/v2/users/"+url.PathEscape(username), nil)
	if err != nil {
		return model.User{}, nil, err
	}
	var user model.User
	if err := jsonUnmarshal(resp.Body, &user); err != nil {
		return user, resp.Body, err
	}
	return user, resp.Body, nil
}

func (a *API) Groups(ctx context.Context, limit int, cursor string) (model.GroupList, error) {
	if limit <= 0 {
		limit = 1000
	}
	q := url.Values{}
	q.Set("limit", strconv.Itoa(limit))
	if cursor != "" {
		q.Set("cursor", cursor)
	}
	var list model.GroupList
	_, err := a.c.GetJSON(ctx, "/access/api/v2/groups", q, &list)
	return list, err
}

func (a *API) Permissions(ctx context.Context, limit int, cursor string) (model.PermissionList, error) {
	if limit <= 0 {
		limit = 1000
	}
	q := url.Values{}
	q.Set("limit", strconv.Itoa(limit))
	if cursor != "" {
		q.Set("cursor", cursor)
	}
	var list model.PermissionList
	_, err := a.c.GetJSON(ctx, "/access/api/v2/permissions", q, &list)
	return list, err
}

func (a *API) Permission(ctx context.Context, name string) (map[string]any, []byte, error) {
	resp, err := a.c.Get(ctx, "/access/api/v2/permissions/"+url.PathEscape(name), nil)
	if err != nil {
		return nil, nil, err
	}
	var raw map[string]any
	_ = jsonUnmarshal(resp.Body, &raw)
	return raw, resp.Body, nil
}

func (a *API) Tokens(ctx context.Context) (model.TokenList, error) {
	var list model.TokenList
	_, err := a.c.GetJSON(ctx, "/access/api/v1/tokens", nil, &list)
	return list, err
}

func (a *API) RevokeToken(ctx context.Context, id string) error {
	_, err := a.c.Mutate(ctx, client.Op{
		Method:     "DELETE",
		Path:       "/access/api/v1/tokens/" + url.PathEscape(id),
		Summary:    "revoke token " + id,
		Reversible: false,
	})
	return err
}

func (a *API) Projects(ctx context.Context) ([]model.Project, error) {
	resp, err := a.c.Get(ctx, "/access/api/v1/projects", nil)
	if err != nil {
		return nil, err
	}
	var projects []model.Project
	if err := jsonUnmarshal(resp.Body, &projects); err != nil {
		return nil, err
	}
	return projects, nil
}
