package artifactory

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rakeshavasarala/jf9s/internal/client"
	"github.com/rakeshavasarala/jf9s/internal/config"
	"github.com/stretchr/testify/require"
)

func testAPI(t *testing.T, mux *http.ServeMux, readOnly bool) *API {
	t.Helper()
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	c, err := client.New(config.Context{URL: srv.URL, Token: "tok", Transport: "http"}, client.Options{ReadOnly: readOnly})
	require.NoError(t, err)
	return New(c)
}

func TestStorageDescribeAndRepoGet(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/artifactory/api/repositories/libs-releases-local", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"key":"libs-releases-local","rclass":"local"}`))
	})
	mux.HandleFunc("/artifactory/api/storage/libs-releases-local/readme.txt", func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.RawQuery {
		case "properties=":
			_, _ = w.Write(fixture(t, "artifactory", "storage", "properties.json"))
		case "stats=":
			_, _ = w.Write(fixture(t, "artifactory", "storage", "stats.json"))
		default:
			_, _ = w.Write(fixture(t, "artifactory", "storage", "file.json"))
		}
	})
	api := testAPI(t, mux, false)
	raw, body, err := api.GetRepository(context.Background(), "libs-releases-local")
	require.NoError(t, err)
	require.Equal(t, "libs-releases-local", raw["key"])
	require.NotEmpty(t, body)
	info, _, err := api.StorageItem(context.Background(), "libs-releases-local", "readme.txt")
	require.NoError(t, err)
	require.Equal(t, "12", info.Size)
	props, _, err := api.StorageProperties(context.Background(), "libs-releases-local", "readme.txt")
	require.NoError(t, err)
	require.Equal(t, []string{"api"}, props.Properties["build.name"])
	stats, err := api.StorageStats(context.Background(), "libs-releases-local", "readme.txt")
	require.NoError(t, err)
	require.Equal(t, int64(7), stats.DownloadCount)
}

func TestBuildsAndMutations(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/artifactory/api/build", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(fixture(t, "artifactory", "builds", "all.json"))
	})
	mux.HandleFunc("/artifactory/api/build/my-build", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(fixture(t, "artifactory", "builds", "runs.json"))
	})
	mux.HandleFunc("/artifactory/api/build/my-build/51", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(fixture(t, "artifactory", "builds", "info.json"))
	})
	mux.HandleFunc("/artifactory/api/copy/libs-releases-local/readme.txt", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"messages":[{"level":"INFO","message":"dry"}]}`))
	})
	mux.HandleFunc("/artifactory/api/move/libs-releases-local/readme.txt", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"messages":[{"level":"INFO","message":"moved"}]}`))
	})
	mux.HandleFunc("/artifactory/libs-releases-local/readme.txt", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("/artifactory/api/zap/docker-remote", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("/artifactory/api/storage/libs-releases-local/readme.txt", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	api := testAPI(t, mux, false)
	builds, err := api.ListBuilds(context.Background(), "")
	require.NoError(t, err)
	require.Equal(t, "/my-build", builds.Builds[0].URI)
	runs, err := api.ListBuildRuns(context.Background(), "my-build", "")
	require.NoError(t, err)
	require.NotEmpty(t, runs.BuildsNumbers)
	info, _, err := api.GetBuildInfo(context.Background(), "my-build", "51", "")
	require.NoError(t, err)
	require.Equal(t, "my-build", info.BuildInfo.Name)
	dry, err := api.Copy(context.Background(), "libs-releases-local/readme.txt", "libs-releases-local/copy.txt", true)
	require.NoError(t, err)
	require.Contains(t, string(dry), "dry")
	_, err = api.Copy(context.Background(), "libs-releases-local/readme.txt", "libs-releases-local/copy.txt", false)
	require.NoError(t, err)
	_, err = api.Move(context.Background(), "libs-releases-local/readme.txt", "libs-releases-local/moved.txt", true)
	require.NoError(t, err)
	_, err = api.Move(context.Background(), "libs-releases-local/readme.txt", "libs-releases-local/moved.txt", false)
	require.NoError(t, err)
	require.NoError(t, api.DeleteItem(context.Background(), "libs-releases-local", "readme.txt"))
	require.NoError(t, api.SetProperties(context.Background(), "libs-releases-local", "readme.txt", "k=v", false))
	require.NoError(t, api.DeleteProperties(context.Background(), "libs-releases-local", "readme.txt", "k", false))
	require.NoError(t, api.Zap(context.Background(), "docker-remote"))

	ro := testAPI(t, mux, true)
	err = ro.DeleteItem(context.Background(), "libs-releases-local", "readme.txt")
	require.Error(t, err)
}
