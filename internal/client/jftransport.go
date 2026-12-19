package client

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

func (c *Client) doJF(ctx context.Context, req Request) (*Response, error) {
	args := []string{"api", req.Path, "-X", req.Method, "--server-id", c.ctx.ID}
	if req.ContentType != "" {
		args = append(args, "-H", "Content-Type: "+req.ContentType)
	}
	timeout := req.Timeout
	if timeout == 0 {
		timeout = c.timeout
	}
	args = append(args, "--timeout", fmt.Sprintf("%d", int(timeout.Seconds())))
	cmd := exec.CommandContext(ctx, "jf", args...)
	if len(req.Body) > 0 {
		cmd.Stdin = bytes.NewReader(req.Body)
		args = append(args[:len(args)-2], append([]string{"--input", "-"}, args[len(args)-2:]...)...)
		cmd = exec.CommandContext(ctx, "jf", args...)
		cmd.Stdin = bytes.NewReader(req.Body)
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	start := time.Now()
	err := cmd.Run()
	c.logger.Debug("jf api", "path", req.Path, "duration_ms", time.Since(start).Milliseconds())
	body := stdout.Bytes()
	status := 200
	if err != nil {
		status = 500
		if strings.Contains(stderr.String(), "401") || strings.Contains(string(body), `"status":401`) {
			status = 401
		} else if strings.Contains(stderr.String(), "403") || strings.Contains(string(body), `"status":403`) {
			status = 403
		} else if strings.Contains(stderr.String(), "404") || strings.Contains(string(body), `"status":404`) {
			status = 404
		}
		apiErr := parseAPIError(req.Method, req.Path, "", status, append(body, stderr.Bytes()...))
		c.recordError(req, status, "", body, apiErr)
		return &Response{Status: status, Body: body}, apiErr
	}
	return &Response{Status: status, Body: body, Header: map[string][]string{}}, nil
}
