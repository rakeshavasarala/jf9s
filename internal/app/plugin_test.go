package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rakeshavasarala/jf9s/internal/config"
	"github.com/rakeshavasarala/jf9s/internal/resource"
	"github.com/stretchr/testify/require"
)

func TestDefaultBuildScanUsesFakeJF(t *testing.T) {
	root := repoRoot(t)
	require.NoError(t, os.Chdir(root))
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	bin := t.TempDir()
	out := filepath.Join(bin, "args.txt")
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" > \"" + out + "\"\n"
	require.NoError(t, os.WriteFile(filepath.Join(bin, "jf"), []byte(script), 0o755))
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	application, screen, url, done := startPluginGolden(t, true, "")
	_ = done
	resetOnUI(application, "buildruns", resource.JFScope(map[string]string{"build": "my-build"}), "buildruns")
	waitDump(t, application, screen, url, "51")
	screen.InjectKey(tcell.KeyRune, 'x', tcell.ModAlt)
	deadline := time.Now().Add(4 * time.Second)
	var got string
	for time.Now().Before(deadline) {
		b, err := os.ReadFile(out)
		if err == nil {
			got = string(b)
			break
		}
		time.Sleep(30 * time.Millisecond)
	}
	require.Equal(t, "build-scan\nmy-build\n51\n--vuln\n", got)
}

func TestDefaultBuildScanAddsProject(t *testing.T) {
	root := repoRoot(t)
	require.NoError(t, os.Chdir(root))
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	bin := t.TempDir()
	out := filepath.Join(bin, "args.txt")
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" > \"" + out + "\"\n"
	require.NoError(t, os.WriteFile(filepath.Join(bin, "jf"), []byte(script), 0o755))
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	application, screen, url, _ := startPluginGolden(t, true, "acme")
	resetOnUI(application, "buildruns", resource.JFScope(map[string]string{"build": "my-build", "project": "acme"}), "buildruns")
	waitDump(t, application, screen, url, "51")
	screen.InjectKey(tcell.KeyRune, 'x', tcell.ModAlt)
	deadline := time.Now().Add(4 * time.Second)
	var got string
	for time.Now().Before(deadline) {
		b, err := os.ReadFile(out)
		if err == nil {
			got = string(b)
			break
		}
		time.Sleep(30 * time.Millisecond)
	}
	require.Equal(t, "build-scan\nmy-build\n51\n--vuln\n--project=acme\n", got)
}

func TestMissingJFReported(t *testing.T) {
	root := repoRoot(t)
	require.NoError(t, os.Chdir(root))
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	t.Setenv("PATH", t.TempDir())
	application, screen, url, _ := startPluginGolden(t, true, "")
	resetOnUI(application, "buildruns", resource.JFScope(map[string]string{"build": "my-build"}), "buildruns")
	waitDump(t, application, screen, url, "51")
	screen.InjectKey(tcell.KeyRune, 'x', tcell.ModAlt)
	waitDump(t, application, screen, url, "needs the jf CLI on PATH")
}

func startPluginGolden(t *testing.T, fromJF bool, project string) (*App, tcell.SimulationScreen, string, chan struct{}) {
	t.Helper()
	srv := fixtureServer(t)
	file := config.DefaultFile()
	file.JF9s.LogFile = filepath.Join(t.TempDir(), "jf9s.log")
	file.JF9s.UI.DefaultView = "repos"
	src := "jf9s"
	if fromJF {
		src = "jf CLI"
	}
	cfg := config.Resolved{
		File: file,
		Current: config.Context{
			ID: "lab", URL: srv.URL, User: "admin", Token: "tok", Transport: "http", Source: src, FromJF: fromJF, Project: project,
		},
		Contexts: []config.Context{{ID: "lab", URL: srv.URL, User: "admin", Source: src, FromJF: fromJF}},
	}
	application, err := New(cfg)
	require.NoError(t, err)
	application.project = project
	screen := tcell.NewSimulationScreen("UTF-8")
	application.tv.SetScreen(screen)
	screen.SetSize(160, 40)
	done := make(chan struct{})
	go func() { defer close(done); _ = application.Run() }()
	t.Cleanup(func() {
		application.tv.Stop()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
		}
		screen.Fini()
	})
	return application, screen, srv.URL, done
}

func resetOnUI(application *App, view string, scope resource.Scope, title string) {
	application.tv.QueueUpdateDraw(func() {
		application.core.Reset(view, scope, title)
	})
}

func waitDump(t *testing.T, application *App, screen tcell.SimulationScreen, url, needle string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	var last string
	for time.Now().Before(deadline) {
		application.tv.QueueUpdate(func() {
			cells, w, h := screen.GetContents()
			var b strings.Builder
			for y := 0; y < h; y++ {
				for x := 0; x < w; x++ {
					cell := cells[y*w+x]
					if len(cell.Runes) == 0 {
						b.WriteByte(' ')
						continue
					}
					b.WriteRune(cell.Runes[0])
				}
				b.WriteByte('\n')
			}
			last = strings.ReplaceAll(b.String(), url, "http://fixture.jfrog.test")
		})
		if strings.Contains(last, needle) {
			return
		}
		time.Sleep(30 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %q\n%s", needle, last)
}
