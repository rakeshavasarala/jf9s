package artifactory

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/rakeshavasarala/jf9s/internal/client"
	"github.com/rakeshavasarala/jf9s/internal/config"
	"github.com/stretchr/testify/require"
)

func TestAQLRetriesWithoutSortOnOSS(t *testing.T) {
	var bodies []string
	mux := http.NewServeMux()
	mux.HandleFunc("/artifactory/api/search/aql", func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		bodies = append(bodies, string(b))
		if strings.Contains(string(b), ".sort(") {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"errors":[{"status":400,"message":"Sorting is not supported by AQL in the open source version\n"}]}`))
			return
		}
		_, _ = w.Write(fixture(t, "artifactory", "aql", "folder.json"))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	c, err := client.New(config.Context{URL: srv.URL, Token: "tok", Transport: "http"}, client.Options{})
	require.NoError(t, err)
	api := New(c)
	res, err := api.FolderAQL(context.Background(), "libs-releases-local", "", 0, 500)
	require.NoError(t, err)
	require.Equal(t, 2, res.Range.Total)
	require.Len(t, bodies, 2)
	require.NotContains(t, bodies[1], ".sort(")
}

func TestPropertiesMissingIsEmpty(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/artifactory/api/storage/libs-releases-local/readme.txt", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"errors":[{"status":404,"message":"No properties could be found."}]}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	c, err := client.New(config.Context{URL: srv.URL, Token: "tok", Transport: "http"}, client.Options{})
	require.NoError(t, err)
	props, _, err := New(c).StorageProperties(context.Background(), "libs-releases-local", "readme.txt")
	require.NoError(t, err)
	require.Empty(t, props.Properties)
}

func TestBuildsMissingIsEmpty(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/artifactory/api/build", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"errors":[{"status":404,"message":"No builds were found"}]}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	c, err := client.New(config.Context{URL: srv.URL, Token: "tok", Transport: "http"}, client.Options{})
	require.NoError(t, err)
	builds, err := New(c).ListBuilds(context.Background(), "")
	require.NoError(t, err)
	require.Empty(t, builds.Builds)
}

func TestStripAQLSort(t *testing.T) {
	in := `items.find({"repo":"r"}).include("name").sort({"$asc":["name"]}).offset(0).limit(500)`
	require.Equal(t, `items.find({"repo":"r"}).include("name").offset(0).limit(500)`, stripAQLSort(in))
}
