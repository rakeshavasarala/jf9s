package app

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rakeshavasarala/jf9s/internal/client"
	"github.com/rakeshavasarala/jf9s/internal/config"
	"github.com/rakeshavasarala/jf9s/internal/model"
	"github.com/rakeshavasarala/jf9s/internal/plugins"
	"github.com/rakeshavasarala/jf9s/internal/resource"
	tuiapp "github.com/rakeshavasarala/tui9s/app"
	tuicfg "github.com/rakeshavasarala/tui9s/config"
	tuiplugin "github.com/rakeshavasarala/tui9s/plugin"
	tuires "github.com/rakeshavasarala/tui9s/resource"
	"github.com/rakeshavasarala/tui9s/safety"
	"github.com/rakeshavasarala/tui9s/ui"
	"github.com/rivo/tview"
)

type App struct {
	core     *tuiapp.App
	tv       *tview.Application
	cfg      config.Resolved
	client   *client.Client
	backend  *resource.Backend
	registry map[string]resource.Resource
	logger   interface{ Close() error }
	readOnly bool
	platform model.PlatformInfo
	project  string
}

type jfHost struct {
	app *App
	tuiapp.BaseHost
}

func New(cfg config.Resolved) (*App, error) {
	logger, closer, err := setupLogger(cfg.File.JF9s.LogFile, cfg.File.JF9s.LogLevel)
	if err != nil {
		return nil, err
	}
	_ = logger
	a := &App{
		cfg:      cfg,
		logger:   closer,
		project:  cfg.Current.Project,
		readOnly: cfg.Current.ReadOnly || cfg.File.JF9s.ReadOnly,
	}
	if err := a.connect(cfg.Current); err != nil && cfg.Current.ID != "" && cfg.Current.DisabledReason == "" {
		a.coreFlash(err.Error())
	}
	host := &jfHost{app: a}
	host.IsReady = a.backend != nil
	paths := tuicfg.NewPaths("jf9s")
	core, err := tuiapp.New(tuiapp.Options{
		Name:        "jf9s",
		Skin:        tuicfg.LoadSkin(paths, cfg.File.JF9s.Skin),
		Hotkeys:     tuicfg.LoadHotkeys(paths),
		ReadOnly:    a.readOnly,
		Refresh:     cfg.File.JF9s.RefreshRate.Duration,
		Headless:    cfg.File.JF9s.UI.Headless,
		Crumbsless:  cfg.File.JF9s.UI.Crumbsless,
		DefaultView: startView(cfg),
		StartScope:  resource.JFScope(map[string]string{"context": cfg.Current.ID, "project": a.project}),
		LogFile:     cfg.File.JF9s.LogFile,
		Host:        host,
	})
	if err != nil {
		return nil, err
	}
	a.core = core
	a.tv = core.Application()
	if a.backend == nil {
		if cfg.Current.ID == "" {
			core.SetFlash(cfg.Hint)
		}
	} else {
		go a.probePlatform()
	}
	return a, nil
}

func startView(cfg config.Resolved) string {
	if cfg.Current.ID == "" {
		return "ctx"
	}
	if cfg.File.JF9s.UI.DefaultView == "" {
		return "repos"
	}
	return cfg.File.JF9s.UI.DefaultView
}

func (a *App) coreFlash(msg string) {
	if a.core != nil {
		a.core.SetFlash(msg)
	}
}

func (a *App) connect(ctxCfg config.Context) error {
	if ctxCfg.ID == "" || ctxCfg.DisabledReason != "" {
		return nil
	}
	cli, err := client.New(ctxCfg, client.Options{
		ReadOnly: a.readOnly || ctxCfg.ReadOnly,
		OnError: func(e client.LogEntry) {
			if a.backend != nil {
				a.backend.Logs.Add(e)
			}
		},
		OnAudit: func(e client.AuditEntry) {
			_ = safety.AppendAudit(config.AuditLogFile(), safety.AuditEntry{
				Time: e.Time, Context: e.Context, User: e.User, Method: e.Method, Path: e.Path, Status: e.Status, Summary: e.Summary,
			})
		},
	})
	if err != nil {
		return err
	}
	a.client = cli
	a.backend = resource.NewBackend(cli, a.cfg.Contexts, ctxCfg)
	a.backend.SavedAQL = a.cfg.File.AQL
	a.backend.OnPing = func(id string) string {
		if id != ctxCfg.ID {
			return ""
		}
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if _, _, err := a.backend.SY.ArtifactoryPing(ctx); err != nil {
			return "fail"
		}
		return "ok"
	}
	a.backend.Caps.ReadOnly = a.readOnly
	a.backend.Caps.WritesEnabled = !a.readOnly
	if sub, admin, _ := decodeJWT(ctxCfg.Token); sub != "" {
		cli.SetUser(sub)
		a.backend.Caps.User = sub
		a.backend.Caps.Admin = admin
		a.platform.User = sub
		a.platform.Admin = admin
	} else if ctxCfg.User != "" {
		a.platform.User = ctxCfg.User
		a.backend.Caps.User = ctxCfg.User
	}
	a.registry = resource.Registry(a.backend)
	return nil
}

func (a *App) probePlatform() {
	if a.client == nil || a.backend == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	art := a.platform.ArtifactoryVersion
	if v, err := a.backend.SY.ArtifactoryVersion(ctx); err == nil {
		art = v.Version
	}
	xrayVer := ""
	xrayOK := false
	if v, err := a.backend.SY.XrayVersion(ctx); err == nil {
		xrayVer = v.XrayVersion
		xrayOK = true
	}
	projects := false
	if _, err := a.backend.AC.Projects(ctx); err == nil {
		projects = true
	}
	if a.core != nil {
		a.core.Queue(func() {
			a.platform.ArtifactoryVersion = art
			if xrayOK {
				a.platform.XrayVersion = xrayVer
				a.platform.XrayAvailable = true
				if a.backend != nil {
					a.backend.XrayAvailable = true
				}
			}
			a.platform.ProjectsAvailable = projects
			a.core.RenderChrome()
		})
	}
}

func (a *App) Run() error {
	return a.core.Run()
}

func (a *App) runCommand(text string) { a.core.RunCommand(text) }

func (h *jfHost) Header() ui.HeaderInfo {
	return h
}

func (h *jfHost) HeaderText(readOnly bool) string {
	a := h.app
	ro := ""
	if readOnly {
		ro = " [red]RO[-]"
	}
	tls := ""
	if a.cfg.Current.InsecureSkipTLSVerify {
		tls = " [yellow]TLS![-]"
	}
	user := a.platform.User
	if user == "" {
		user = a.cfg.Current.User
	}
	art := a.platform.ArtifactoryVersion
	if art == "" {
		art = "?"
	}
	xray := ""
	if a.platform.XrayAvailable {
		xray = " ─ Xray " + a.platform.XrayVersion
	}
	proj := ""
	if a.project != "" {
		proj = " ─ proj: " + a.project
	}
	return fmt.Sprintf("[aqua]jf9s[-] ─ ctx: %s (%s) ─ user: %s ─ Artifactory %s%s%s%s%s  <?>help",
		a.cfg.Current.ID, a.cfg.Current.URL, user, art, xray, proj, ro, tls)
}

func (h *jfHost) Views() map[string]tuires.Resource {
	out := map[string]tuires.Resource{}
	for k, v := range h.app.registry {
		out[k] = v
	}
	return out
}

func (h *jfHost) Caps() tuires.Capabilities {
	if h.app.backend == nil {
		return tuires.Capabilities{ReadOnly: h.app.readOnly, WritesEnabled: !h.app.readOnly}
	}
	return h.app.backend.Caps
}

func (h *jfHost) Aliases() map[string]string { return h.app.cfg.File.Aliases }
func (h *jfHost) Favourites() map[string]string {
	return h.app.cfg.File.Favourites
}
func (h *jfHost) Ready() bool { return h.app.backend != nil }
func (h *jfHost) Hint() string {
	if h.app.cfg.Hint != "" {
		return h.app.cfg.Hint
	}
	return "no context; use :ctx or --url"
}
func (h *jfHost) UserMessage(err error) string {
	return client.UserMessage(err, h.app.platform.User)
}
func (h *jfHost) ContextID() string { return h.app.cfg.Current.ID }

func (h *jfHost) FillScope(s tuires.Scope) tuires.Scope {
	if s.Get("project") == "" && h.app.project != "" {
		s = s.With("project", h.app.project)
	}
	if h.app.cfg.Current.ID != "" {
		s = s.With("context", h.app.cfg.Current.ID)
	}
	return s
}

func (h *jfHost) InheritScope(parent, child tuires.Scope) tuires.Scope {
	out := child.Clone()
	for _, level := range []string{"repo", "build", "project"} {
		if out.Get(level) == "" && parent.Get(level) != "" {
			out = out.With(level, parent.Get(level))
		}
	}
	return out
}

func (h *jfHost) TitleScope(s tuires.Scope) string {
	if s.Get("project") != "" {
		return s.Get("project")
	}
	if s.Get("repo") != "" {
		return s.Get("repo")
	}
	return ""
}

func (h *jfHost) Crumbs(stack []tuiapp.Frame) string {
	if len(stack) == 0 {
		return ""
	}
	f := stack[len(stack)-1]
	p := "<" + f.View + ">"
	if f.Scope.Get("repo") != "" {
		p += " > " + f.Scope.Get("repo")
	}
	if f.Scope.Get("path") != "" {
		p += " > " + f.Scope.Get("path")
	}
	if f.Scope.Get("build") != "" {
		p += " > " + f.Scope.Get("build")
	}
	if f.Scope.Get("buildNo") != "" {
		p += " > " + f.Scope.Get("buildNo")
	}
	return p
}

func (h *jfHost) ConfirmNeed(view string, scope tuires.Scope, act tuires.Action, targets int) string {
	if view == "tokens" {
		return "yes"
	}
	return scope.Get("repo")
}

func (h *jfHost) Columns(view string, page tuires.Page, wide bool, res tuires.Resource) []tuires.Column {
	if view == "aql" {
		return resource.AQLColumns(page)
	}
	if res == nil {
		return nil
	}
	return res.Columns(wide)
}

func (h *jfHost) Completions() []string {
	return []string{"q", "quit", "ctx", "log", "aql", "proj", "repos", "tree", "builds", "violations", "pulse", "users", "tokens"}
}

func (h *jfHost) HandleCommand(core *tuiapp.App, cmd string, fields []string, raw string) bool {
	a := h.app
	switch cmd {
	case "proj":
		if len(fields) > 1 {
			a.project = fields[1]
			core.Flashf("project %s", a.project)
			core.Reload(true)
		} else {
			core.Push("projects", tuires.Scope{}, "projects")
		}
		return true
	case "ctx":
		if len(fields) > 1 {
			a.switchContext(fields[1])
			return true
		}
		core.Push("ctx", tuires.Scope{}, "ctx")
		return true
	case "aql":
		query := strings.TrimSpace(strings.TrimPrefix(raw, "aql"))
		core.Push("aql", resource.JFScope(map[string]string{"query": query, "project": a.project}), "aql")
		return true
	case "log":
		core.Push("log", tuires.Scope{}, "log")
		return true
	}
	res, ok := a.registry[cmd]
	if !ok {
		return false
	}
	if res.Meta().AdminOnly && a.cfg.Current.Token != "" && a.backend != nil && !a.backend.Caps.Admin {
		core.Flashf("not permitted for %s", a.platform.User)
		return true
	}
	scope := resource.JFScope(map[string]string{"project": a.project})
	if len(fields) > 1 && res.Meta().Name == "repos" {
		core.Reset("tree", resource.JFScope(map[string]string{"repo": fields[1], "project": a.project}), fields[1])
		return true
	}
	if len(fields) > 1 && res.Meta().Name == "tree" {
		scope = scope.With("repo", fields[1])
		if len(fields) > 2 {
			scope = scope.With("path", fields[2])
		}
	}
	core.Reset(res.Meta().Name, scope, res.Meta().Name)
	return true
}

func (h *jfHost) HandleKey(core *tuiapp.App, ev *tcell.EventKey) bool {
	a := h.app
	if core.Current().View == "buildartifacts" && ev.Key() == tcell.KeyTab {
		f := core.Current()
		if f.Scope.FilterValue("deps") == "1" {
			f.Scope = f.Scope.WithFilter("deps", "0")
		} else {
			f.Scope = f.Scope.WithFilter("deps", "1")
		}
		core.SetCurrent(f)
		core.Reload(true)
		return true
	}
	if core.Current().View == "ctx" && ev.Rune() == 'U' {
		row, ok := core.Table().SelectedRow()
		if ok && config.JFAvailable() {
			if err := config.UseJF(row.Key); err != nil {
				core.Flashf("%v", err)
			} else {
				core.Flashf("jf config use %s", row.Key)
			}
		}
		return true
	}
	_ = a
	return false
}

func (h *jfHost) HandleBinding(core *tuiapp.App, binding string, row tuires.Row) bool {
	a := h.app
	switch binding {
	case "e":
		if core.Current().View == "props" {
			a.promptProperty(false)
			return true
		}
		return false
	case "p":
		f := core.Current()
		scope := f.Scope
		if item, ok := row.Object.(model.TreeItem); ok {
			scope = resource.ScopeRepoPath(item.Repo, item.Path)
		}
		core.Push("props", scope, "props")
		return true
	case "x":
		a.showXray()
		return true
	case "u":
		a.copyURL(row)
		return true
	case "o":
		a.openBrowser(row)
		return true
	case "c", "m":
		a.promptCopyMove(binding, row)
		return true
	case "a":
		a.promptProperty(true)
		return true
	case "s":
		a.saveAQL()
		return true
	}
	return false
}

func (h *jfHost) HandleDrill(core *tuiapp.App, frame tuiapp.Frame, row tuires.Row) bool {
	if frame.View == "ctx" {
		h.app.switchContext(row.Key)
		return true
	}
	return false
}

func (h *jfHost) HandleFavourite(core *tuiapp.App, n string) bool {
	a := h.app
	if q, ok := a.cfg.File.Favourites[n]; ok {
		core.RunCommand(q)
		return true
	}
	if q, ok := a.cfg.File.AQL[n]; ok {
		core.RunCommand("aql " + q)
		return true
	}
	return false
}

func (h *jfHost) Offline(core *tuiapp.App, view string) bool {
	a := h.app
	if a.backend != nil {
		return false
	}
	if view == "ctx" {
		rows := make([]resource.Row, 0, len(a.cfg.Contexts))
		for _, c := range a.cfg.Contexts {
			rows = append(rows, resource.Row{
				Key:   c.ID,
				Cells: []string{c.ID, c.Source, c.URL, c.AuthType(), "no", ""},
				Sort:  []any{c.ID, c.Source, c.URL, c.AuthType(), "no", ""},
			})
		}
		core.Table().SetData([]resource.Column{
			{Name: "ID"}, {Name: "SOURCE"}, {Name: "URL"}, {Name: "AUTH"}, {Name: "READONLY"}, {Name: "PING"},
		}, rows, "")
		core.RenderChrome()
		return true
	}
	return false
}

func (h *jfHost) PluginDefaults() []byte { return plugins.Defaults() }
func (h *jfHost) PluginEnv() (map[string]string, error) {
	return plugins.Env(h.app.cfg.Current)
}
func (h *jfHost) ReservedChords() []string { return nil }
func (h *jfHost) AuditPlugin(e tuiplugin.PluginAuditEntry) {
	plugins.Audit(e)
}
func (h *jfHost) AppVarNames() []string { return plugins.AppVarNames() }
func (h *jfHost) AppVars() map[string]string {
	return plugins.AppVars(h.app.cfg.Current)
}

func (h *jfHost) CellStyle(text string) tcell.Color {
	if strings.Contains(text, "EXPIRED") {
		return tcell.ColorRed
	}
	if strings.Contains(text, "SOON") {
		return tcell.ColorYellow
	}
	return tcell.ColorDefault
}

func (a *App) switchContext(id string) {
	ctx, ok := config.FindContext(a.cfg.Contexts, id)
	if !ok {
		a.core.Flashf("unknown context %s", id)
		return
	}
	if ctx.DisabledReason != "" {
		a.core.Flashf("%s", ctx.DisabledReason)
		return
	}
	a.cfg.Current = ctx
	a.project = ctx.Project
	a.readOnly = ctx.ReadOnly || a.cfg.File.JF9s.ReadOnly
	a.core.SetReadOnly(a.readOnly)
	a.core.DAO().DropAll()
	if err := a.connect(ctx); err != nil {
		a.core.Flashf("%v", err)
		return
	}
	go a.probePlatform()
	start := a.cfg.File.JF9s.UI.DefaultView
	a.core.Reset(start, resource.JFScope(map[string]string{"context": id, "project": a.project}), start)
}

func (a *App) showXray() {
	if a.backend == nil || !a.backend.XrayAvailable {
		a.core.Flashf("Xray not available")
		return
	}
	f := a.core.Current()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		path := f.Scope.Get("repo") + "/" + f.Scope.Get("path")
		if row, ok := a.core.Table().SelectedRow(); ok {
			if f.View == "tree" {
				path = f.Scope.Get("repo") + "/" + strings.TrimPrefix(row.Key[strings.Index(row.Key, "/")+1:], "/")
			}
		}
		_, raw, err := a.backend.XR.ArtifactSummary(ctx, path)
		text := string(raw)
		if err != nil {
			text = err.Error()
		}
		a.core.Queue(func() { a.core.ShowText("xray", text) })
	}()
}

func (a *App) copyURL(row resource.Row) {
	url := strings.TrimRight(a.cfg.Current.ArtifactoryURL, "/") + "/" + strings.TrimPrefix(row.Key, "/")
	_, _ = fmt.Fprintf(os.Stdout, "\033]52;c;%s\007", base64Encode(url))
	a.core.Flashf("copied URL")
}

func (a *App) openBrowser(row resource.Row) {
	url := strings.TrimRight(a.cfg.Current.URL, "/") + "/ui/repos/tree/General/" + row.Key
	var cmd *exec.Cmd
	switch {
	case fileExists("/usr/bin/open"):
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	_ = cmd.Start()
}

func (a *App) promptCopyMove(kind string, row resource.Row) {
	a.core.Prompt(kind, "target repo/path: ", func(dst string) {
		src := row.Key
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			var dry []byte
			var err error
			if kind == "c" {
				dry, err = a.backend.RT.Copy(ctx, src, dst, true)
			} else {
				dry, err = a.backend.RT.Move(ctx, src, dst, true)
			}
			a.core.Queue(func() {
				if err != nil {
					a.core.Flashf("%v", err)
					return
				}
				act := resource.Action{
					Binding: kind, Name: kind, Mutates: true, Confirm: resource.ConfirmYesNo,
					Run: func(ctx context.Context, r resource.Row) (resource.Result, error) {
						if kind == "c" {
							_, err := a.backend.RT.Copy(ctx, src, dst, false)
							return resource.Result{Message: "copied", Refresh: true}, err
						}
						_, err := a.backend.RT.Move(ctx, src, dst, false)
						return resource.Result{Message: "moved", Refresh: true}, err
					},
				}
				a.core.SetFlash(string(dry))
				a.core.Confirm(act, row)
			})
		}()
	})
}

func (a *App) promptProperty(add bool) {
	f := a.core.Current()
	a.core.Prompt("property", "key=value: ", func(val string) {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			err := a.backend.RT.SetProperties(ctx, f.Scope.Get("repo"), f.Scope.Get("path"), val, false)
			a.core.Queue(func() {
				if err != nil {
					a.core.Flashf("%v", err)
					return
				}
				a.core.Reload(true)
			})
		}()
	})
	_ = add
}

func (a *App) saveAQL() {
	q := a.core.Current().Scope.Get("query")
	if q == "" {
		return
	}
	if a.cfg.File.AQL == nil {
		a.cfg.File.AQL = map[string]string{}
	}
	name := fmt.Sprintf("q%d", len(a.cfg.File.AQL)+1)
	a.cfg.File.AQL[name] = q
	_ = config.SaveFile(config.ConfigFile(), a.cfg.File)
	a.core.Flashf("saved %s", name)
}

func base64Encode(s string) string { return encodeB64(s) }

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}
