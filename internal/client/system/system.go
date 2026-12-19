package system

import (
	"context"
	"time"

	"github.com/rakeshavasarala/jf9s/internal/client"
	"github.com/rakeshavasarala/jf9s/internal/model"
)

type API struct {
	c *client.Client
}

func New(c *client.Client) *API { return &API{c: c} }

func (a *API) Health(ctx context.Context) (model.Health, time.Duration, error) {
	start := time.Now()
	var h model.Health
	_, err := a.c.GetJSON(ctx, "/router/api/v1/system/health", nil, &h)
	return h, time.Since(start), err
}

func (a *API) ArtifactoryPing(ctx context.Context) (string, time.Duration, error) {
	start := time.Now()
	resp, err := a.c.Get(ctx, "/artifactory/api/system/ping", nil)
	if err != nil {
		return "", time.Since(start), err
	}
	return string(resp.Body), time.Since(start), nil
}

func (a *API) ArtifactoryVersion(ctx context.Context) (model.Version, error) {
	var v model.Version
	_, err := a.c.GetJSON(ctx, "/artifactory/api/system/version", nil, &v)
	return v, err
}

func (a *API) XrayPing(ctx context.Context) (string, time.Duration, error) {
	start := time.Now()
	resp, err := a.c.Get(ctx, "/xray/api/v1/system/ping", nil)
	if err != nil {
		return "", time.Since(start), err
	}
	return string(resp.Body), time.Since(start), nil
}

func (a *API) XrayVersion(ctx context.Context) (model.XrayVersion, error) {
	var v model.XrayVersion
	_, err := a.c.GetJSON(ctx, "/xray/api/v1/system/version", nil, &v)
	return v, err
}
