package artifactory

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/rakeshavasarala/jf9s/internal/client"
	"github.com/rakeshavasarala/jf9s/internal/client/system"
	"github.com/rakeshavasarala/jf9s/internal/config"
	"github.com/stretchr/testify/require"
)

func TestLiveDockerBrowse(t *testing.T) {
	url := os.Getenv("JF9S_LIVE_URL")
	if url == "" {
		t.Skip("JF9S_LIVE_URL not set")
	}
	user := os.Getenv("JF9S_USER")
	pass := os.Getenv("JF9S_PASSWORD")
	if user == "" {
		user, pass = "admin", "password"
	}
	c, err := client.New(config.Context{
		URL:            url,
		ArtifactoryURL: url + "/artifactory/",
		User:           user,
		Password:       pass,
		Transport:      "http",
	}, client.Options{})
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	start := time.Now()
	_, _, err = system.New(c).ArtifactoryPing(ctx)
	require.NoError(t, err)
	ping := time.Since(start)

	api := New(c)
	start = time.Now()
	list, err := api.ListRepositories(ctx, "", "", "", 500, 0)
	require.NoError(t, err)
	require.NotEmpty(t, list.Repos)
	listDur := time.Since(start)

	start = time.Now()
	info, err := api.StorageInfo(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, info.RepositoriesSummaryList)
	infoDur := time.Since(start)

	repo := os.Getenv("JF9S_SEED_REPO")
	if repo == "" {
		repo = "example-repo-local"
	}
	start = time.Now()
	aql, err := api.FolderAQL(ctx, repo, "", 0, 500)
	require.NoError(t, err)
	require.NotEmpty(t, aql.Results)
	aqlDur := time.Since(start)

	item, _, err := api.StorageItem(ctx, repo, "readme.txt")
	require.NoError(t, err)
	require.Equal(t, repo, item.Repo)

	_, _, err = api.StorageProperties(ctx, repo, "readme.txt")
	require.NoError(t, err)
	_, err = api.StorageStats(ctx, repo, "readme.txt")
	require.NoError(t, err)

	t.Logf("live budgets: ping=%s repos=%s storageinfo=%s aql=%s", ping, listDur, infoDur, aqlDur)
	require.Less(t, ping, 15*time.Second)
	require.Less(t, listDur, 15*time.Second)
	require.Less(t, aqlDur, 60*time.Second)
}
