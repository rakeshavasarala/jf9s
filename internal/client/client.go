package client

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"fmt"
	"io"
	"log/slog"
	"math/rand"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/rakeshavasarala/jf9s/internal/config"
)

type Options struct {
	Timeout    time.Duration
	AQLTimeout time.Duration
	ReadOnly   bool
	Logger     *slog.Logger
	OnError    func(LogEntry)
	OnAudit    func(AuditEntry)
}

type LogEntry struct {
	Time      time.Time
	RequestID string
	Method    string
	Path      string
	Status    int
	Body      string
	Err       string
}

type AuditEntry struct {
	Time    time.Time
	Context string
	User    string
	Method  string
	Path    string
	Status  int
	Summary string
}

type Client struct {
	ctx        config.Context
	http       *http.Client
	timeout    time.Duration
	aqlTimeout time.Duration
	readOnly   bool
	logger     *slog.Logger
	onError    func(LogEntry)
	onAudit    func(AuditEntry)
	mu         sync.Mutex
	user       string
}

func New(ctxCfg config.Context, opts Options) (*Client, error) {
	if err := ctxCfg.ResolveToken(); err != nil {
		return nil, err
	}
	if opts.Timeout == 0 {
		opts.Timeout = 15 * time.Second
	}
	if opts.AQLTimeout == 0 {
		opts.AQLTimeout = 60 * time.Second
	}
	if opts.Logger == nil {
		opts.Logger = slog.Default()
	}
	transport, err := buildTransport(ctxCfg)
	if err != nil {
		return nil, err
	}
	c := &Client{
		ctx: ctxCfg,
		http: &http.Client{
			Timeout:   opts.Timeout,
			Transport: transport,
		},
		timeout:    opts.Timeout,
		aqlTimeout: opts.AQLTimeout,
		readOnly:   opts.ReadOnly || ctxCfg.ReadOnly,
		logger:     opts.Logger,
		onError:    opts.OnError,
		onAudit:    opts.OnAudit,
		user:       ctxCfg.User,
	}
	return c, nil
}

func (c *Client) Context() config.Context { return c.ctx }
func (c *Client) ReadOnly() bool          { return c.readOnly }
func (c *Client) User() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.user != "" {
		return c.user
	}
	return c.ctx.User
}

func (c *Client) SetUser(user string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.user = user
}

func (c *Client) ReloadCredentials() error {
	if !c.ctx.FromJF || c.ctx.ID == "" {
		return nil
	}
	exported, err := config.ExportJF(c.ctx.ID)
	if err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if exported.Token != "" {
		c.ctx.Token = exported.Token
	}
	if exported.Password != "" {
		c.ctx.Password = exported.Password
	}
	if exported.User != "" {
		c.ctx.User = exported.User
	}
	return nil
}

type Request struct {
	Method      string
	Path        string
	Query       url.Values
	Body        []byte
	ContentType string
	Timeout     time.Duration
	Idempotent  bool
}

type Response struct {
	Status    int
	Header    http.Header
	Body      []byte
	RequestID string
}

func (c *Client) Do(ctx context.Context, req Request) (*Response, error) {
	if req.Method == "" {
		req.Method = http.MethodGet
	}
	if req.Idempotent || req.Method == http.MethodGet {
		return c.doWithRetry(ctx, req)
	}
	return c.doOnce(ctx, req, false)
}

func (c *Client) doWithRetry(ctx context.Context, req Request) (*Response, error) {
	var last error
	for attempt := 0; attempt < 3; attempt++ {
		resp, err := c.doOnce(ctx, req, attempt == 0)
		if err == nil {
			return resp, nil
		}
		last = err
		var api *APIError
		if !AsAPIError(err, &api) {
			return nil, err
		}
		if api.Status != 429 && api.Status != 502 && api.Status != 503 && api.Status != 504 {
			return nil, err
		}
		wait := backoff(attempt, api)
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(wait):
		}
	}
	return nil, last
}

func backoff(attempt int, api *APIError) time.Duration {
	base := time.Duration(200*(1<<attempt)) * time.Millisecond
	jitter := time.Duration(rand.Intn(100)) * time.Millisecond
	return base + jitter
}

func (c *Client) doOnce(ctx context.Context, req Request, allowReauth bool) (*Response, error) {
	if c.ctx.Transport == "jf" {
		return c.doJF(ctx, req)
	}
	u, err := c.resolveURL(req.Path, req.Query)
	if err != nil {
		return nil, err
	}
	timeout := req.Timeout
	if timeout == 0 {
		timeout = c.timeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	var body io.Reader
	if len(req.Body) > 0 {
		body = bytes.NewReader(req.Body)
	}
	httpReq, err := http.NewRequestWithContext(ctx, req.Method, u, body)
	if err != nil {
		return nil, err
	}
	if req.ContentType != "" {
		httpReq.Header.Set("Content-Type", req.ContentType)
	}
	if httpReq.Header.Get("Accept") == "" {
		httpReq.Header.Set("Accept", "application/json, text/plain, */*")
	}
	c.applyAuth(httpReq)

	start := time.Now()
	httpResp, err := c.http.Do(httpReq)
	if err != nil {
		c.recordError(req, 0, "", nil, err)
		return nil, err
	}
	defer func() { _ = httpResp.Body.Close() }()
	respBody, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, err
	}
	requestID := firstHeader(httpResp.Header, "X-Request-Id", "X-Jfrog-Request-Id")
	if dep := httpResp.Header.Get("Deprecation"); dep != "" {
		c.logger.Warn("deprecated API", "path", req.Path, "deprecation", dep)
	}
	c.logger.Debug("http",
		"method", req.Method,
		"path", req.Path,
		"status", httpResp.StatusCode,
		"duration_ms", time.Since(start).Milliseconds(),
		"authorization", "[redacted]",
	)
	resp := &Response{
		Status:    httpResp.StatusCode,
		Header:    httpResp.Header,
		Body:      respBody,
		RequestID: requestID,
	}
	if httpResp.StatusCode == http.StatusUnauthorized && allowReauth && c.ctx.FromJF {
		_ = c.ReloadCredentials()
		if c.ctx.FromJF {
			_ = config.PingJF(c.ctx.ID)
			_ = c.ReloadCredentials()
		}
		return c.doOnce(ctx, req, false)
	}
	if httpResp.StatusCode >= 400 {
		apiErr := parseAPIError(req.Method, req.Path, requestID, httpResp.StatusCode, respBody)
		c.recordError(req, httpResp.StatusCode, requestID, respBody, apiErr)
		return resp, apiErr
	}
	return resp, nil
}

func (c *Client) Get(ctx context.Context, path string, query url.Values) (*Response, error) {
	return c.Do(ctx, Request{Method: http.MethodGet, Path: path, Query: query, Idempotent: true})
}

func (c *Client) GetJSON(ctx context.Context, path string, query url.Values, dest any) (*Response, error) {
	resp, err := c.Get(ctx, path, query)
	if err != nil {
		return resp, err
	}
	if dest == nil || len(resp.Body) == 0 {
		return resp, nil
	}
	if err := jsonUnmarshal(resp.Body, dest); err != nil {
		return resp, fmt.Errorf("decode %s: %w", path, err)
	}
	return resp, nil
}

func (c *Client) PostJSON(ctx context.Context, path string, query url.Values, payload any, dest any) (*Response, error) {
	var body []byte
	var err error
	if payload != nil {
		body, err = jsonMarshal(payload)
		if err != nil {
			return nil, err
		}
	}
	resp, err := c.Do(ctx, Request{
		Method:      http.MethodPost,
		Path:        path,
		Query:       query,
		Body:        body,
		ContentType: "application/json",
	})
	if err != nil {
		return resp, err
	}
	if dest != nil && len(resp.Body) > 0 {
		if err := jsonUnmarshal(resp.Body, dest); err != nil {
			return resp, err
		}
	}
	return resp, nil
}

func (c *Client) PostText(ctx context.Context, path string, text string, dest any, timeout time.Duration) (*Response, error) {
	resp, err := c.Do(ctx, Request{
		Method:      http.MethodPost,
		Path:        path,
		Body:        []byte(text),
		ContentType: "text/plain",
		Timeout:     timeout,
	})
	if err != nil {
		return resp, err
	}
	if dest != nil && len(resp.Body) > 0 {
		if err := jsonUnmarshal(resp.Body, dest); err != nil {
			return resp, err
		}
	}
	return resp, nil
}

func (c *Client) applyAuth(req *http.Request) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.ctx.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.ctx.Token)
		return
	}
	if c.ctx.User != "" {
		raw := c.ctx.User + ":" + c.ctx.Password
		req.Header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(raw)))
	}
}

func (c *Client) resolveURL(path string, query url.Values) (string, error) {
	base := strings.TrimRight(c.ctx.URL, "/")
	switch {
	case strings.HasPrefix(path, "/artifactory") && c.ctx.ArtifactoryURL != "":
		base = strings.TrimRight(c.ctx.ArtifactoryURL, "/")
		path = strings.TrimPrefix(path, "/artifactory")
	case strings.HasPrefix(path, "/xray") && c.ctx.XrayURL != "":
		base = strings.TrimRight(c.ctx.XrayURL, "/")
		path = strings.TrimPrefix(path, "/xray")
	case strings.HasPrefix(path, "/access") && c.ctx.AccessURL != "":
		base = strings.TrimRight(c.ctx.AccessURL, "/")
		path = strings.TrimPrefix(path, "/access")
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	u, err := url.Parse(base + path)
	if err != nil {
		return "", err
	}
	if len(query) > 0 {
		u.RawQuery = query.Encode()
	}
	return u.String(), nil
}

func (c *Client) recordError(req Request, status int, requestID string, body []byte, err error) {
	entry := LogEntry{
		Time:      time.Now(),
		RequestID: requestID,
		Method:    req.Method,
		Path:      req.Path,
		Status:    status,
		Body:      Truncate(RedactJSON(body), 2048),
	}
	if err != nil {
		entry.Err = err.Error()
	}
	if c.onError != nil {
		c.onError(entry)
	}
}

func buildTransport(ctxCfg config.Context) (*http.Transport, error) {
	tlsCfg := &tls.Config{
		MinVersion:         tls.VersionTLS12,
		InsecureSkipVerify: ctxCfg.InsecureSkipTLSVerify, //nolint:gosec
		ServerName:         ctxCfg.TLSServerName,
	}
	pool, err := x509.SystemCertPool()
	if err != nil || pool == nil {
		pool = x509.NewCertPool()
	}
	if ctxCfg.CAFile != "" {
		pem, err := os.ReadFile(ctxCfg.CAFile)
		if err != nil {
			return nil, err
		}
		if !pool.AppendCertsFromPEM(pem) {
			return nil, fmt.Errorf("no certificates in %s", ctxCfg.CAFile)
		}
	}
	if ctxCfg.CAData != "" {
		pem, err := base64.StdEncoding.DecodeString(ctxCfg.CAData)
		if err != nil {
			pem = []byte(ctxCfg.CAData)
		}
		if !pool.AppendCertsFromPEM(pem) {
			return nil, fmt.Errorf("invalid caData")
		}
	}
	tlsCfg.RootCAs = pool
	if ctxCfg.ClientCert != "" && ctxCfg.ClientKey != "" {
		cert, err := tls.LoadX509KeyPair(ctxCfg.ClientCert, ctxCfg.ClientKey)
		if err != nil {
			return nil, err
		}
		tlsCfg.Certificates = []tls.Certificate{cert}
	}
	proxy := http.ProxyFromEnvironment
	if ctxCfg.ProxyURL != "" {
		proxyURL, err := url.Parse(ctxCfg.ProxyURL)
		if err != nil {
			return nil, err
		}
		proxy = http.ProxyURL(proxyURL)
	}
	return &http.Transport{
		Proxy: proxy,
		DialContext: (&net.Dialer{
			Timeout:   10 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		TLSClientConfig:       tlsCfg,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          32,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}, nil
}

func firstHeader(h http.Header, keys ...string) string {
	for _, k := range keys {
		if v := h.Get(k); v != "" {
			return v
		}
	}
	return ""
}
