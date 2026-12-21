package app

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/gdamore/tcell/v2"
	"github.com/rakeshavasarala/jf9s/internal/config"
	"github.com/stretchr/testify/require"
)

func TestGoldenSnapshots(t *testing.T) {
	h := startGoldenApp(t)
	h.waitContains(t, "libs-releases-local")
	h.waitContains(t, "Artifactory 7.161.26")
	h.waitContains(t, "Xray 3.140.0")
	h.waitContains(t, "<?>help")
	h.snapshot(t, "repos")

	h.injectRune('?')
	h.waitContains(t, "help")
	h.snapshot(t, "help")
	h.injectKey(tcell.KeyEscape)
	h.waitGone(t, "Global: : command")

	h.injectRune(':')
	h.waitContains(t, ":")
	h.snapshot(t, "command")
	h.injectKey(tcell.KeyEscape)
	h.waitContains(t, "Repositories")

	h.injectRune('/')
	h.waitContains(t, "/")
	h.snapshot(t, "filter")
	h.injectKey(tcell.KeyEscape)
	h.waitContains(t, "libs-releases-local")

	h.injectRune('d')
	h.waitContains(t, "Description:")
	h.snapshot(t, "describe")
	h.injectKey(tcell.KeyEscape)
	h.waitContains(t, "Repositories")

	h.injectRune('y')
	h.waitContains(t, "raw")
	h.snapshot(t, "json")
	h.injectKey(tcell.KeyEscape)
	h.waitContains(t, "Repositories")

	h.injectRune('j')
	h.waitContains(t, "<d> describe  <y> yaml/json  <x> xray")
	h.injectKey(tcell.KeyEnter)
	h.waitContains(t, "readme.txt")
	h.injectRune('j')
	h.injectKey(tcell.KeyCtrlD)
	h.waitContains(t, "confirm")
	h.snapshot(t, "confirm")
}

func TestBuildRunsGolden(t *testing.T) {
	h := startGoldenApp(t)
	h.waitContains(t, "libs-releases-local")
	h.app.runCommand("builds")
	h.waitContains(t, "my-build")
	h.injectKey(tcell.KeyEnter)
	h.waitContains(t, "51")
	h.waitContains(t, "Alt-x")
	h.snapshot(t, "buildruns")
	h.injectRune('?')
	h.waitContains(t, "Alt-x")
	h.snapshot(t, "buildruns-help")
}

type goldenApp struct {
	app    *App
	screen tcell.SimulationScreen
	url    string
	done   chan struct{}
}

func startGoldenApp(t *testing.T) *goldenApp {
	t.Helper()
	root := repoRoot(t)
	require.NoError(t, os.Chdir(root))
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	t.Setenv("NO_COLOR", "")

	srv := fixtureServer(t)
	file := config.DefaultFile()
	file.JF9s.LogFile = filepath.Join(t.TempDir(), "jf9s.log")
	file.JF9s.Skin = "default"
	file.JF9s.UI.DefaultView = "repos"
	cfg := config.Resolved{
		File: file,
		Current: config.Context{
			ID:        "lab",
			URL:       srv.URL,
			User:      "admin",
			Token:     "tok",
			Transport: "http",
			Source:    "jf9s",
		},
		Contexts: []config.Context{{ID: "lab", URL: srv.URL, User: "admin", Source: "jf9s"}},
	}
	application, err := New(cfg)
	require.NoError(t, err)

	screen := tcell.NewSimulationScreen("UTF-8")
	application.tv.SetScreen(screen)
	screen.SetSize(160, 40)

	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = application.Run()
	}()
	t.Cleanup(func() {
		application.tv.Stop()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
		}
		screen.Fini()
	})
	return &goldenApp{app: application, screen: screen, url: srv.URL, done: done}
}

func (h *goldenApp) injectRune(r rune) {
	h.screen.InjectKey(tcell.KeyRune, r, tcell.ModNone)
	time.Sleep(50 * time.Millisecond)
}

func (h *goldenApp) injectKey(key tcell.Key) {
	h.screen.InjectKey(key, 0, tcell.ModNone)
	time.Sleep(50 * time.Millisecond)
}

func (h *goldenApp) dump() string {
	var out string
	// SimulationScreen.GetContents returns the live front buffer, so read it on
	// the tview event loop to stay race-free with Show/drawCell.
	h.app.tv.QueueUpdate(func() {
		cells, w, hgt := h.screen.GetContents()
		var b strings.Builder
		for y := 0; y < hgt; y++ {
			var line strings.Builder
			for x := 0; x < w; x++ {
				cell := cells[y*w+x]
				if len(cell.Runes) == 0 {
					line.WriteByte(' ')
					continue
				}
				line.WriteRune(cell.Runes[0])
			}
			b.WriteString(strings.TrimRight(line.String(), " "))
			b.WriteByte('\n')
		}
		out = strings.ReplaceAll(b.String(), h.url, "http://fixture.jfrog.test")
	})
	return out
}

func (h *goldenApp) waitContains(t *testing.T, needle string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	var last string
	for time.Now().Before(deadline) {
		last = h.dump()
		if strings.Contains(last, needle) {
			time.Sleep(120 * time.Millisecond)
			if strings.Contains(h.dump(), needle) {
				return
			}
		}
		time.Sleep(30 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %q\n%s", needle, last)
}

func (h *goldenApp) waitGone(t *testing.T, needle string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	var last string
	for time.Now().Before(deadline) {
		last = h.dump()
		if !strings.Contains(last, needle) {
			time.Sleep(80 * time.Millisecond)
			return
		}
		time.Sleep(30 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %q to disappear\n%s", needle, last)
}

func (h *goldenApp) snapshot(t *testing.T, name string) {
	t.Helper()
	got := h.dump()
	path := filepath.Join(repoRoot(t), "testdata", "golden", name+".golden")
	if os.Getenv("JF9S_UPDATE_GOLDEN") == "1" {
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte(got), 0o644))
	}
	want, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, string(want), got, name)
}

func repoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	require.NoError(t, err)
	dir := wd
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found")
		}
		dir = parent
	}
}

func fixtureServer(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	write := func(parts ...string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write(readFixture(t, parts...))
		}
	}
	mux.HandleFunc("/artifactory/api/repositories", write("artifactory", "repositories", "list.json"))
	mux.HandleFunc("/artifactory/api/repositories/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(readFixture(t, "artifactory", "repositories", "list.json"))
	})
	mux.HandleFunc("/artifactory/api/storageinfo", write("artifactory", "storageinfo", "summary.json"))
	mux.HandleFunc("/artifactory/api/search/aql", write("artifactory", "aql", "folder.json"))
	mux.HandleFunc("/artifactory/api/storage/", func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Query().Has("properties"):
			_, _ = w.Write(readFixture(t, "artifactory", "storage", "properties.json"))
		case r.URL.Query().Has("stats"):
			_, _ = w.Write(readFixture(t, "artifactory", "storage", "stats.json"))
		default:
			_, _ = w.Write(readFixture(t, "artifactory", "storage", "file.json"))
		}
	})
	mux.HandleFunc("/router/api/v1/system/health", write("system", "health.json"))
	mux.HandleFunc("/artifactory/api/system/ping", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("OK"))
	})
	mux.HandleFunc("/artifactory/api/system/version", write("system", "artifactory-version.json"))
	mux.HandleFunc("/xray/api/v1/system/ping", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("OK"))
	})
	mux.HandleFunc("/xray/api/v1/system/version", write("xray", "version.json"))
	mux.HandleFunc("/access/api/v1/projects", write("access", "projects.json"))
	mux.HandleFunc("/artifactory/api/build", write("artifactory", "builds", "all.json"))
	mux.HandleFunc("/artifactory/api/build/", func(w http.ResponseWriter, r *http.Request) {
		if strings.Count(strings.TrimPrefix(r.URL.Path, "/artifactory/api/build/"), "/") == 0 {
			_, _ = w.Write(readFixture(t, "artifactory", "builds", "runs.json"))
			return
		}
		_, _ = w.Write(readFixture(t, "artifactory", "builds", "info.json"))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func readFixture(t *testing.T, parts ...string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(append([]string{repoRoot(t), "testdata", "fixtures"}, parts...)...))
	require.NoError(t, err)
	_ = utf8.Valid(b)
	return b
}
