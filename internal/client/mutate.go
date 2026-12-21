package client

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/rakeshavasarala/tui9s/safety"
)

// Op describes a mutating call that must go through Mutate.
type Op struct {
	Method      string
	Path        string
	Query       url.Values
	Body        []byte
	ContentType string
	Summary     string
	Reversible  bool
}

func (c *Client) Mutate(ctx context.Context, op Op) (*Response, error) {
	if err := (safety.Gate{ReadOnly: c.readOnly}).AllowWrite(op.Method); err != nil {
		if c.readOnly {
			return nil, fmt.Errorf("read-only mode: %s blocked", op.Summary)
		}
		return nil, err
	}
	resp, err := c.Do(ctx, Request{
		Method:      op.Method,
		Path:        op.Path,
		Query:       op.Query,
		Body:        op.Body,
		ContentType: op.ContentType,
	})
	status := 0
	if resp != nil {
		status = resp.Status
	}
	if c.onAudit != nil {
		c.onAudit(AuditEntry{
			Time:    time.Now(),
			Context: c.ctx.ID,
			User:    c.User(),
			Method:  op.Method,
			Path:    op.Path,
			Status:  status,
			Summary: op.Summary,
		})
	}
	return resp, err
}
