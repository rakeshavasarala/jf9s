package dao

import (
	"context"
	"testing"
	"time"

	"github.com/rakeshavasarala/jf9s/internal/resource"
	"github.com/stretchr/testify/require"
)

func TestCachedDropAndCursor(t *testing.T) {
	d := New()
	l := &fakeLister{page: resource.Page{Rows: []resource.Row{{Key: "a"}}, Total: 1, Next: "500"}}
	_, _, ok := d.Cached("repos", resource.Scope{})
	require.False(t, ok)
	page, _, err := d.Fetch(context.Background(), "repos", l, resource.Scope{Repo: "r"}, "", time.Minute, false)
	require.NoError(t, err)
	require.Equal(t, "a", page.Rows[0].Key)
	cached, at, ok := d.Cached("repos", resource.Scope{Repo: "r"})
	require.True(t, ok)
	require.False(t, at.IsZero())
	require.Equal(t, "a", cached.Rows[0].Key)
	_, _, err = d.Fetch(context.Background(), "repos", l, resource.Scope{Repo: "r"}, "500", time.Minute, false)
	require.NoError(t, err)
	require.Equal(t, 2, l.n)
	d.DropAll()
	_, _, ok = d.Cached("repos", resource.Scope{Repo: "r"})
	require.False(t, ok)
}

func TestFetchErrorWithoutCache(t *testing.T) {
	d := New()
	l := &fakeLister{err: context.Canceled}
	_, stale, err := d.Fetch(context.Background(), "repos", l, resource.Scope{}, "", time.Minute, false)
	require.Error(t, err)
	require.False(t, stale)
}
