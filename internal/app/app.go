package app

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"sort"
	"strings"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rakeshavasarala/jf9s/internal/client"
	"github.com/rakeshavasarala/jf9s/internal/config"
	"github.com/rakeshavasarala/jf9s/internal/dao"
	"github.com/rakeshavasarala/jf9s/internal/model"
	"github.com/rakeshavasarala/jf9s/internal/resource"
	"github.com/rakeshavasarala/jf9s/internal/ui"
	"github.com/rivo/tview"
	"github.com/sahilm/fuzzy"
	"gopkg.in/yaml.v3"
)

type navFrame struct {
	view   string
	scope  resource.Scope
	title  string
	filter string
	sortCol int
	sortDesc bool
	cursor string
}

type App struct {
	tv       *tview.Application
	pages    *tview.Pages
	layout   *tview.Flex
	header   *tview.TextView
	hints    *tview.TextView
	table    *ui.Table
	footer   *tview.TextView
	cmd      *tview.InputField
	filter   *tview.InputField
	status   *tview.TextView
	skin     ui.Skin

	cfg      config.Resolved
	client   *client.Client
	backend  *resource.Backend
	registry map[string]resource.Resource
	dao      *dao.DAO
	logger   interface{ Close() error }

	stack     []navFrame
	rows      []resource.Row
	allRows   []resource.Row
	page      resource.Page
	wide      bool
	readOnly  bool
	flash     string
	flashUntil time.Time
	cancel    context.CancelFunc
	platform  model.PlatformInfo
	project   string
	mode      string // table, cmd, filter, detail, confirm, prompt
	pending   pendingAction
	hotkeys   map[string]string
}

type pendingAction struct {
	action resource.Action
	row    resource.Row
	rows   []resource.Row
	need   string
}

func New(cfg config.Resolved) (*App, error) {
	logger, closer, err := setupLogger(cfg.File.JF9s.LogFile, cfg.File.JF9s.LogLevel)
	if err != nil {
		return nil, err
	}
	_ = logger
	a := &App{
		tv:     tview.NewApplication(),
		pages:  tview.NewPages(),
		cfg:    cfg,
		dao:    dao.New(),
		skin:   ui.LoadSkin(cfg.File.JF9s.Skin),
		logger: closer,
		hotkeys: loadHotkeys(),
		project: cfg.Current.Project,
		readOnly: cfg.Current.ReadOnly || cfg.File.JF9s.ReadOnly,
	}
	if err := a.connect(cfg.Current); err != nil && cfg.Current.ID != "" && cfg.Current.DisabledReason == "" {
		// still start UI so :ctx works
		a.flash = err.Error()
	}
	a.buildUI()
	return a, nil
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
			appendAudit(e)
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
	go a.probePlatform()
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
	a.tv.QueueUpdateDraw(func() {
		a.platform.ArtifactoryVersion = art
		if xrayOK {
			a.platform.XrayVersion = xrayVer
			a.platform.XrayAvailable = true
			if a.backend != nil {
				a.backend.Caps.XrayAvailable = true
			}
		}
		a.platform.ProjectsAvailable = projects
		a.renderChrome()
	})
}

func (a *App) buildUI() {
	a.header = tview.NewTextView().SetDynamicColors(true)
	a.hints = tview.NewTextView().SetDynamicColors(true)
	a.table = ui.NewTable(a.skin)
	a.footer = tview.NewTextView().SetDynamicColors(true)
	a.cmd = tview.NewInputField().SetLabel(":").SetFieldWidth(0)
	a.filter = tview.NewInputField().SetLabel("/").SetFieldWidth(0)
	a.status = tview.NewTextView().SetDynamicColors(true)

	body := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(a.header, 1, 0, false).
		AddItem(a.hints, 1, 0, false).
		AddItem(a.table, 0, 1, true).
		AddItem(a.footer, 1, 0, false)

	a.layout = tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(body, 0, 1, true)

	a.pages.AddPage("main", a.layout, true, true)
	a.tv.SetRoot(a.pages, true).EnableMouse(false)
	a.tv.SetInputCapture(a.onKey)

	start := a.cfg.File.JF9s.UI.DefaultView
	if a.cfg.Current.ID == "" {
		start = "ctx"
		a.flash = a.cfg.Hint
	}
	a.push(start, resource.Scope{Context: a.cfg.Current.ID, Project: a.project}, start)
}

func (a *App) Run() error {
	defer func() {
		if rec := recover(); rec != nil {
			if a.logger != nil {
				_ = a.logger.Close()
			}
			fmt.Fprintf(os.Stderr, "jf9s crashed: %v\n%s\nlog: %s\n", rec, debug.Stack(), a.cfg.File.JF9s.LogFile)
		}
	}()
	return a.tv.Run()
}

func (a *App) current() navFrame {
	if len(a.stack) == 0 {
		return navFrame{view: "repos"}
	}
	return a.stack[len(a.stack)-1]
}

func (a *App) setCurrent(f navFrame) {
	if len(a.stack) == 0 {
		a.stack = append(a.stack, f)
		return
	}
	a.stack[len(a.stack)-1] = f
}

func (a *App) push(view string, scope resource.Scope, title string) {
	if scope.Project == "" {
		scope.Project = a.project
	}
	scope.Context = a.cfg.Current.ID
	a.stack = append(a.stack, navFrame{view: view, scope: scope, title: title, sortCol: 0})
	a.reload(false)
}

func (a *App) pop() {
	if len(a.stack) <= 1 {
		return
	}
	a.stack = a.stack[:len(a.stack)-1]
	a.reload(false)
}

func (a *App) reload(force bool) {
	if a.cancel != nil {
		a.cancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.cancel = cancel
	frame := a.current()
	res, ok := a.registry[frame.view]
	if !ok {
		a.flashf("unknown view %s", frame.view)
		return
	}
	if a.backend == nil {
		if frame.view == "ctx" {
			a.showContextsOffline()
			return
		}
		a.flash = a.cfg.Hint
		if a.flash == "" {
			a.flash = "no context; use :ctx or --url"
		}
		a.renderChrome()
		return
	}
	interval := a.cfg.File.JF9s.RefreshRate.Duration
	if res.Meta().IntervalSec > 0 {
		interval = time.Duration(res.Meta().IntervalSec) * time.Second
	}
	onDemand := res.Meta().Refresh == resource.RefreshOnDemand
	go func() {
		ch := a.dao.Watch(ctx, frame.view, res, frame.scope, interval, onDemand || force)
		for upd := range ch {
			upd := upd
			a.tv.QueueUpdateDraw(func() {
				a.applyUpdate(res, upd)
			})
			if force {
				return
			}
		}
	}()
}

func (a *App) showContextsOffline() {
	rows := make([]resource.Row, 0, len(a.cfg.Contexts))
	for _, c := range a.cfg.Contexts {
		rows = append(rows, resource.Row{
			Key:   c.ID,
			Cells: []string{c.ID, c.Source, c.URL, c.AuthType(), "no", ""},
			Sort:  []any{c.ID, c.Source, c.URL, c.AuthType(), "no", ""},
		})
	}
	a.allRows = rows
	a.rows = rows
	a.table.SetData([]resource.Column{
		{Name: "ID"}, {Name: "SOURCE"}, {Name: "URL"}, {Name: "AUTH"}, {Name: "READONLY"}, {Name: "PING"},
	}, rows, "")
	a.renderChrome()
}

func (a *App) applyUpdate(res resource.Resource, upd dao.Update) {
	frame := a.current()
	if upd.Err != nil && len(upd.Page.Rows) == 0 {
		msg := client.UserMessage(upd.Err, a.platform.User)
		a.allRows = []resource.Row{{Key: "error", Cells: []string{msg}, Sort: []any{msg}}}
		a.rows = a.allRows
		a.table.SetData([]resource.Column{resource.Column{Name: "ERROR", Width: 80}}, a.rows, "")
		a.flash = msg
		a.renderChrome()
		return
	}
	if upd.Err != nil {
		a.flash = "refresh failed: " + client.UserMessage(upd.Err, a.platform.User)
	}
	a.page = upd.Page
	a.allRows = upd.Page.Rows
	a.applyFilterSort()
	cols := res.Columns(a.wide)
	if frame.view == "aql" {
		cols = resource.AQLColumns(upd.Page)
	}
	keep := frame.cursor
	a.table.SetData(cols, a.rows, keep)
	a.renderChrome()
	go a.loadMore(res, frame)
}

func (a *App) loadMore(res resource.Resource, frame navFrame) {
	next := a.page.Next
	loaded := len(a.allRows)
	for next != "" && loaded < 50000 {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		page, err := res.List(ctx, frame.scope, next)
		cancel()
		if err != nil {
			return
		}
		a.tv.QueueUpdateDraw(func() {
			if a.current().view != frame.view {
				return
			}
			a.allRows = append(a.allRows, page.Rows...)
			a.page.Next = page.Next
			a.page.Total = page.Total
			a.applyFilterSort()
			cols := res.Columns(a.wide)
			if frame.view == "aql" {
				cols = resource.AQLColumns(a.page)
			}
			a.table.SetData(cols, a.rows, a.table.SelectedKey())
			a.renderChrome()
		})
		next = page.Next
		loaded += len(page.Rows)
		if len(page.Rows) == 0 {
			break
		}
	}
}

func (a *App) applyFilterSort() {
	frame := a.current()
	rows := a.allRows
	if frame.filter != "" {
		rows = filterRows(rows, frame.filter)
	}
	if frame.sortCol >= 0 {
		sortRows(rows, frame.sortCol, frame.sortDesc)
	}
	a.rows = rows
}

func filterRows(rows []resource.Row, filter string) []resource.Row {
	negate := false
	prop := ""
	term := filter
	if strings.HasPrefix(filter, "!") {
		negate = true
		term = strings.TrimPrefix(filter, "!")
	} else if strings.HasPrefix(filter, "-l ") {
		prop = strings.TrimPrefix(filter, "-l ")
		term = prop
	}
	term = strings.ToLower(term)
	var out []resource.Row
	for _, row := range rows {
		hay := strings.ToLower(strings.Join(row.Cells, " "))
		if prop != "" {
			hay = strings.ToLower(row.Key + " " + strings.Join(row.Cells, " "))
		}
		match := strings.Contains(hay, strings.ToLower(strings.TrimPrefix(term, prop)))
		if prop != "" {
			match = strings.Contains(hay, strings.ToLower(prop))
		}
		if negate {
			match = !match
		}
		if match {
			out = append(out, row)
		}
	}
	return out
}

func sortRows(rows []resource.Row, col int, desc bool) {
	sort.SliceStable(rows, func(i, j int) bool {
		var a, b any
		if col < len(rows[i].Sort) {
			a = rows[i].Sort[col]
		}
		if col < len(rows[j].Sort) {
			b = rows[j].Sort[col]
		}
		cmp := compareAny(a, b)
		if desc {
			return cmp > 0
		}
		return cmp < 0
	})
}

func compareAny(a, b any) int {
	switch av := a.(type) {
	case int64:
		bv, _ := b.(int64)
		if av < bv {
			return -1
		}
		if av > bv {
			return 1
		}
		return 0
	case int:
		bv, _ := b.(int)
		if av < bv {
			return -1
		}
		if av > bv {
			return 1
		}
		return 0
	case time.Time:
		bv, _ := b.(time.Time)
		if av.Before(bv) {
			return -1
		}
		if av.After(bv) {
			return 1
		}
		return 0
	default:
		as := strings.ToLower(fmt.Sprint(a))
		bs := strings.ToLower(fmt.Sprint(b))
		return strings.Compare(as, bs)
	}
}

func (a *App) renderChrome() {
	frame := a.current()
	res := a.registry[frame.view]
	title := frame.view
	if res != nil {
		title = res.Meta().Title
	}
	count := fmt.Sprintf("%d", len(a.rows))
	if a.page.Next != "" {
		count = fmt.Sprintf("%d+", len(a.allRows))
	} else if a.page.Total > 0 {
		count = fmt.Sprintf("%d", a.page.Total)
	}
	scope := "all"
	if frame.scope.Repo != "" {
		scope = frame.scope.Repo
	}
	if frame.scope.Project != "" {
		scope = frame.scope.Project
	}
	filter := ""
	if frame.filter != "" {
		filter = " /" + frame.filter
	}

	ro := ""
	if a.readOnly {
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
	if !a.cfg.File.JF9s.UI.Headless {
		a.header.SetText(fmt.Sprintf("[aqua]jf9s[-] ─ ctx: %s (%s) ─ user: %s ─ Artifactory %s%s%s%s%s  <?>help",
			a.cfg.Current.ID, a.cfg.Current.URL, user, art, xray, proj, ro, tls))
	} else {
		a.header.SetText("")
	}

	hints := ""
	if res != nil {
		row, _ := a.table.SelectedRow()
		for _, act := range res.Actions(row, a.backendCaps()) {
			hints += fmt.Sprintf("<%s> %s  ", act.Binding, act.Name)
		}
	}
	a.hints.SetText("[yellow]" + hints + "[-]")

	flash := ""
	if a.flash != "" && time.Now().Before(a.flashUntil) || a.flash != "" && a.flashUntil.IsZero() {
		flash = "  [red]" + a.flash + "[-]"
	}
	crumbs := a.breadcrumbs()
	if a.cfg.File.JF9s.UI.Crumbsless {
		crumbs = ""
	}
	a.footer.SetText(fmt.Sprintf("%s   %s(%s)[%s]%s   ↻ %s%s",
		crumbs, title, scope, count, filter, a.cfg.File.JF9s.RefreshRate.Duration, flash))
}

func (a *App) backendCaps() resource.Capabilities {
	if a.backend == nil {
		return resource.Capabilities{ReadOnly: a.readOnly, WritesEnabled: !a.readOnly}
	}
	return a.backend.Caps
}

func (a *App) breadcrumbs() string {
	var parts []string
	for _, f := range a.stack {
		p := "<" + f.view + ">"
		if f.scope.Repo != "" {
			p += " > " + f.scope.Repo
		}
		if f.scope.Path != "" {
			p += " > " + f.scope.Path
		}
		if f.scope.Build != "" {
			p += " > " + f.scope.Build
		}
		if f.scope.BuildNo != "" {
			p += " > " + f.scope.BuildNo
		}
		parts = append(parts, p)
	}
	if len(parts) == 0 {
		return ""
	}
	return parts[len(parts)-1]
}

func (a *App) flashf(format string, args ...any) {
	a.flash = fmt.Sprintf(format, args...)
	a.flashUntil = time.Now().Add(5 * time.Second)
	a.renderChrome()
}

func (a *App) onKey(ev *tcell.EventKey) *tcell.EventKey {
	if a.mode == "cmd" || a.mode == "filter" || a.mode == "prompt" || a.mode == "confirm" {
		if ev.Key() == tcell.KeyEscape {
			a.closeModal()
			return nil
		}
		return ev
	}
	if a.mode == "detail" {
		if ev.Key() == tcell.KeyEscape || ev.Rune() == 'q' {
			a.closeModal()
			return nil
		}
		return ev
	}

	switch ev.Key() {
	case tcell.KeyEnter:
		a.drill()
		return nil
	case tcell.KeyEscape:
		if a.current().filter != "" {
			f := a.current()
			f.filter = ""
			a.setCurrent(f)
			a.applyFilterSort()
			res := a.registry[a.current().view]
			a.table.SetData(res.Columns(a.wide), a.rows, a.table.SelectedKey())
			a.renderChrome()
			return nil
		}
		a.pop()
		return nil
	case tcell.KeyCtrlR:
		a.dao.DropAll()
		a.reload(true)
		return nil
	case tcell.KeyCtrlA:
		a.showAliases()
		return nil
	case tcell.KeyCtrlW:
		a.wide = !a.wide
		a.reload(false)
		return nil
	case tcell.KeyCtrlQ:
		a.tv.Stop()
		return nil
	case tcell.KeyCtrlD:
		a.runBinding("ctrl-d")
		return nil
	case tcell.KeyCtrlK:
		a.runBinding("ctrl-k")
		return nil
	case tcell.KeyCtrlF:
		return tcell.NewEventKey(tcell.KeyPgDn, 0, tcell.ModNone)
	case tcell.KeyCtrlB:
		return tcell.NewEventKey(tcell.KeyPgUp, 0, tcell.ModNone)
	}

	r := ev.Rune()
	if mapped, ok := a.hotkeys[string(r)]; ok && mapped != "" {
		r = []rune(mapped)[0]
	}
	if r == ':' {
		a.openCommand()
		return nil
	}
	if r == '/' {
		a.openFilter()
		return nil
	}
	if r == '?' {
		a.showHelp()
		return nil
	}
	if r == 'j' {
		return tcell.NewEventKey(tcell.KeyDown, 0, tcell.ModNone)
	}
	if r == 'k' {
		return tcell.NewEventKey(tcell.KeyUp, 0, tcell.ModNone)
	}
	if r == 'g' {
		a.table.Select(1, 0)
		return nil
	}
	if r == 'G' {
		a.table.Select(a.table.GetRowCount()-1, 0)
		return nil
	}
	if r >= '0' && r <= '9' {
		a.favourite(string(r))
		return nil
	}
	if r == ' ' {
		a.table.ToggleMark()
		row, _ := a.table.SelectedRow()
		a.table.SetData(a.registry[a.current().view].Columns(a.wide), a.rows, row.Key)
		return nil
	}
	if r >= 'A' && r <= 'Z' {
		a.sortByLetter(byte(r))
		return nil
	}
	if r == 'd' || r == 'y' || r == 'e' || r == 'p' || r == 'x' || r == 'u' || r == 'o' || r == 'c' || r == 'm' || r == 'z' || r == 'a' || r == 's' {
		a.runBinding(string(r))
		return nil
	}
	if ev.Key() == tcell.KeyTab && a.current().view == "buildartifacts" {
		f := a.current()
		if f.scope.Filter == nil {
			f.scope.Filter = map[string]string{}
		}
		if f.scope.Filter["deps"] == "1" {
			f.scope.Filter["deps"] = "0"
		} else {
			f.scope.Filter["deps"] = "1"
		}
		a.setCurrent(f)
		a.reload(true)
		return nil
	}
	if a.current().view == "ctx" && (r == 'U') {
		row, ok := a.table.SelectedRow()
		if ok && config.JFAvailable() {
			if err := config.UseJF(row.Key); err != nil {
				a.flashf("%v", err)
			} else {
				a.flashf("jf config use %s", row.Key)
			}
		}
		return nil
	}
	return ev
}

func (a *App) drill() {
	frame := a.current()
	row, ok := a.table.SelectedRow()
	if !ok {
		return
	}
	frame.cursor = row.Key
	a.setCurrent(frame)
	if frame.view == "ctx" {
		a.switchContext(row.Key)
		return
	}
	res := a.registry[frame.view]
	view, scope, ok := res.Child(row)
	if !ok {
		return
	}
	if scope.Repo == "" {
		scope.Repo = frame.scope.Repo
	}
	if scope.Build == "" {
		scope.Build = frame.scope.Build
	}
	if scope.Project == "" {
		scope.Project = frame.scope.Project
	}
	a.push(view, scope, view)
}

func (a *App) switchContext(id string) {
	ctx, ok := config.FindContext(a.cfg.Contexts, id)
	if !ok {
		a.flashf("unknown context %s", id)
		return
	}
	if ctx.DisabledReason != "" {
		a.flashf("%s", ctx.DisabledReason)
		return
	}
	a.cfg.Current = ctx
	a.project = ctx.Project
	a.readOnly = ctx.ReadOnly || a.cfg.File.JF9s.ReadOnly
	a.dao.DropAll()
	if err := a.connect(ctx); err != nil {
		a.flashf("%v", err)
		return
	}
	a.stack = nil
	start := a.cfg.File.JF9s.UI.DefaultView
	a.push(start, resource.Scope{Context: id, Project: a.project}, start)
}

func (a *App) openCommand() {
	a.mode = "cmd"
	a.cmd.SetText("")
	a.cmd.SetDoneFunc(func(key tcell.Key) {
		if key == tcell.KeyEnter {
			text := strings.TrimSpace(a.cmd.GetText())
			a.closeModal()
			a.runCommand(text)
			return
		}
		if key == tcell.KeyEscape {
			a.closeModal()
		}
	})
	a.cmd.SetAutocompleteFunc(func(current string) []string {
		return a.complete(current)
	})
	flex := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(nil, 0, 1, false).
		AddItem(a.cmd, 1, 0, true)
	a.pages.AddPage("cmd", flex, true, true)
	a.tv.SetFocus(a.cmd)
}

func (a *App) complete(current string) []string {
	names := []string{"q", "quit", "ctx", "log", "aql", "proj", "repos", "tree", "builds", "violations", "pulse", "users", "tokens"}
	for alias := range a.cfg.File.Aliases {
		names = append(names, alias)
	}
	if a.registry != nil {
		for name := range a.registry {
			names = append(names, name)
		}
	}
	matches := fuzzy.Find(current, names)
	var out []string
	seen := map[string]bool{}
	for _, m := range matches {
		if !seen[m.Str] {
			seen[m.Str] = true
			out = append(out, m.Str)
		}
	}
	return out
}

func (a *App) openFilter() {
	a.mode = "filter"
	a.filter.SetText(a.current().filter)
	a.filter.SetDoneFunc(func(key tcell.Key) {
		if key == tcell.KeyEnter {
			f := a.current()
			f.filter = a.filter.GetText()
			a.setCurrent(f)
			a.closeModal()
			a.applyFilterSort()
			res := a.registry[a.current().view]
			cols := res.Columns(a.wide)
			a.table.SetData(cols, a.rows, "")
			a.renderChrome()
			return
		}
		if key == tcell.KeyEscape {
			a.closeModal()
		}
	})
	flex := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(nil, 0, 1, false).
		AddItem(a.filter, 1, 0, true)
	a.pages.AddPage("filter", flex, true, true)
	a.tv.SetFocus(a.filter)
}

func (a *App) closeModal() {
	a.pages.RemovePage("cmd")
	a.pages.RemovePage("filter")
	a.pages.RemovePage("detail")
	a.pages.RemovePage("help")
	a.pages.RemovePage("confirm")
	a.pages.RemovePage("prompt")
	a.mode = "table"
	a.tv.SetFocus(a.table)
}

func (a *App) runCommand(text string) {
	if text == "" {
		return
	}
	if alias, ok := a.cfg.File.Aliases[text]; ok {
		text = alias
	}
	fields := strings.Fields(text)
	cmd := fields[0]
	if cmd == "q" || cmd == "quit" {
		a.tv.Stop()
		return
	}
	if cmd == "proj" {
		if len(fields) > 1 {
			a.project = fields[1]
			a.flashf("project %s", a.project)
			a.reload(true)
		} else {
			a.push("projects", resource.Scope{}, "projects")
		}
		return
	}
	if cmd == "ctx" {
		if len(fields) > 1 {
			a.switchContext(fields[1])
			return
		}
		a.push("ctx", resource.Scope{}, "ctx")
		return
	}
	if cmd == "aql" {
		query := strings.TrimSpace(strings.TrimPrefix(text, "aql"))
		a.push("aql", resource.Scope{Query: query, Project: a.project}, "aql")
		return
	}
	if cmd == "log" {
		a.push("log", resource.Scope{}, "log")
		return
	}
	res, ok := a.registry[cmd]
	if !ok {
		a.flashf("unknown command %s", cmd)
		return
	}
	if res.Meta().AdminOnly && a.cfg.Current.Token != "" && a.backend != nil && !a.backend.Caps.Admin {
		a.flashf("not permitted for %s", a.platform.User)
		return
	}
	scope := resource.Scope{Project: a.project}
	if len(fields) > 1 && res.Meta().Name == "repos" {
		a.push("tree", resource.Scope{Repo: fields[1], Project: a.project}, fields[1])
		return
	}
	if len(fields) > 1 && res.Meta().Name == "tree" {
		scope.Repo = fields[1]
		if len(fields) > 2 {
			scope.Path = fields[2]
		}
	}
	a.stack = nil
	a.push(res.Meta().Name, scope, res.Meta().Name)
}

func (a *App) showHelp() {
	res := a.registry[a.current().view]
	var b strings.Builder
	b.WriteString("Global: : command  / filter  Enter drill  Esc back  ? help  Ctrl-R refresh  Ctrl-W wide  Ctrl-Q quit\n\n")
	if res != nil {
		row, _ := a.table.SelectedRow()
		for _, act := range res.Actions(row, a.backendCaps()) {
			fmt.Fprintf(&b, "  %-8s %s\n", act.Binding, act.Name)
		}
	}
	tv := tview.NewTextView().SetText(b.String()).SetScrollable(true)
	tv.SetBorder(true).SetTitle(" help ")
	a.mode = "detail"
	a.pages.AddPage("help", centered(tv, 80, 20), true, true)
}

func (a *App) showAliases() {
	var names []string
	for n := range a.registry {
		names = append(names, n)
	}
	sort.Strings(names)
	tv := tview.NewTextView().SetText(strings.Join(names, "\n")).SetScrollable(true)
	tv.SetBorder(true).SetTitle(" views and aliases ")
	a.mode = "detail"
	a.pages.AddPage("help", centered(tv, 40, 24), true, true)
}

func (a *App) runBinding(binding string) {
	res := a.registry[a.current().view]
	if res == nil {
		return
	}
	row, _ := a.table.SelectedRow()
	for _, act := range res.Actions(row, a.backendCaps()) {
		if act.Binding != binding {
			continue
		}
		if act.Mutates && a.readOnly {
			a.flashf("read-only mode")
			return
		}
		switch binding {
		case "d":
			a.showDetail(false)
			return
		case "y":
			a.showDetail(true)
			return
		case "e":
			if a.current().view == "props" {
				a.promptProperty(false)
				return
			}
			a.openEditor()
			return
		case "p":
			f := a.current()
			scope := f.scope
			if item, ok := row.Object.(model.TreeItem); ok {
				scope.Repo = item.Repo
				scope.Path = item.Path
			}
			a.push("props", scope, "props")
			return
		case "x":
			a.showXray()
			return
		case "u":
			a.copyURL(row)
			return
		case "o":
			a.openBrowser(row)
			return
		case "c", "m":
			a.promptCopyMove(binding, row)
			return
		case "a":
			a.promptProperty(true)
			return
		case "s":
			a.saveAQL()
			return
		}
		if act.Confirm != resource.ConfirmNone {
			a.confirm(act, row)
			return
		}
		if act.Run != nil {
			a.execAction(act, row)
		}
		return
	}
	if binding == "d" {
		a.showDetail(false)
	}
	if binding == "y" {
		a.showDetail(true)
	}
	if binding == "e" {
		a.openEditor()
	}
}

func (a *App) showDetail(raw bool) {
	res := a.registry[a.current().view]
	row, ok := a.table.SelectedRow()
	if !ok {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		var text string
		if raw {
			b, err := res.Raw(ctx, row)
			if err != nil {
				text = err.Error()
			} else {
				text = string(b)
			}
		} else {
			d, err := res.Describe(ctx, row)
			if err != nil {
				text = err.Error()
			} else {
				text = strings.Join(d.Lines, "\n")
			}
		}
		a.tv.QueueUpdateDraw(func() {
			tv := tview.NewTextView().SetText(text).SetScrollable(true).SetWrap(true)
			tv.SetBorder(true).SetTitle(" describe ")
			if raw {
				tv.SetTitle(" raw ")
			}
			a.mode = "detail"
			a.pages.AddPage("detail", centered(tv, 90, 28), true, true)
		})
	}()
}

func (a *App) openEditor() {
	res := a.registry[a.current().view]
	row, ok := a.table.SelectedRow()
	if !ok {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		b, err := res.Raw(ctx, row)
		if err != nil {
			a.tv.QueueUpdateDraw(func() { a.flashf("%v", err) })
			return
		}
		f, err := os.CreateTemp("", "jf9s-*.json")
		if err != nil {
			return
		}
		_, _ = f.Write(b)
		_ = f.Close()
		_ = os.Chmod(f.Name(), 0o400)
		editor := os.Getenv("EDITOR")
		if editor == "" {
			editor = "vi"
		}
		a.tv.Suspend(func() {
			cmd := exec.Command(editor, f.Name())
			cmd.Stdin = os.Stdin
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			_ = cmd.Run()
		})
		_ = os.Remove(f.Name())
	}()
}

func (a *App) showXray() {
	if a.backend == nil || !a.backend.Caps.XrayAvailable {
		a.flashf("Xray not available")
		return
	}
	f := a.current()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		path := f.scope.Repo + "/" + f.scope.Path
		if row, ok := a.table.SelectedRow(); ok {
			if f.view == "tree" {
				path = f.scope.Repo + "/" + strings.TrimPrefix(row.Key[strings.Index(row.Key, "/")+1:], "/")
			}
		}
		_, raw, err := a.backend.XR.ArtifactSummary(ctx, path)
		text := string(raw)
		if err != nil {
			text = err.Error()
		}
		a.tv.QueueUpdateDraw(func() {
			tv := tview.NewTextView().SetText(text).SetScrollable(true)
			tv.SetBorder(true).SetTitle(" xray ")
			a.mode = "detail"
			a.pages.AddPage("detail", centered(tv, 90, 28), true, true)
		})
	}()
}

func (a *App) copyURL(row resource.Row) {
	url := strings.TrimRight(a.cfg.Current.ArtifactoryURL, "/") + "/" + strings.TrimPrefix(row.Key, "/")
	_, _ = fmt.Fprintf(os.Stdout, "\033]52;c;%s\007", base64Encode(url))
	a.flashf("copied URL")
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

func (a *App) confirm(act resource.Action, row resource.Row) {
	marked := a.table.Marked()
	targets := []resource.Row{row}
	if len(marked) > 0 {
		targets = marked
	}
	need := ""
	if act.Confirm == resource.ConfirmType || len(targets) > 1 {
		need = a.current().scope.Repo
		if a.current().view == "tokens" {
			need = "yes"
		}
	}
	msg := fmt.Sprintf("ctx: %s\naction: %s\ncount: %d\n", a.cfg.Current.ID, act.Name, len(targets))
	for _, t := range targets {
		msg += t.Key + "\n"
	}
	if need != "" {
		msg += "\ntype " + need + " to confirm"
	} else {
		msg += "\npress y to confirm, n to cancel"
	}
	a.pending = pendingAction{action: act, row: row, rows: targets, need: need}
	input := tview.NewInputField().SetLabel("> ")
	tv := tview.NewTextView().SetText(msg)
	form := tview.NewFlex().SetDirection(tview.FlexRow).AddItem(tv, 0, 1, false).AddItem(input, 1, 0, true)
	form.SetBorder(true).SetTitle(" confirm ")
	input.SetDoneFunc(func(key tcell.Key) {
		if key != tcell.KeyEnter {
			a.closeModal()
			return
		}
		val := strings.TrimSpace(input.GetText())
		a.closeModal()
		if need != "" {
			if val != need {
				a.flashf("confirmation did not match")
				return
			}
		} else if val != "y" && val != "Y" {
			return
		}
		for _, t := range targets {
			a.execAction(act, t)
		}
		a.table.ClearMarks()
	})
	a.mode = "confirm"
	a.pages.AddPage("confirm", centered(form, 70, 16), true, true)
	a.tv.SetFocus(input)
}

func (a *App) execAction(act resource.Action, row resource.Row) {
	if act.Run == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		res, err := act.Run(ctx, row)
		a.tv.QueueUpdateDraw(func() {
			if err != nil {
				a.flashf("%v", err)
				return
			}
			if res.Message != "" {
				a.flashf("%s", res.Message)
			}
			if res.Refresh {
				a.reload(true)
			}
		})
	}()
}

func (a *App) promptCopyMove(kind string, row resource.Row) {
	input := tview.NewInputField().SetLabel("target repo/path: ")
	input.SetDoneFunc(func(key tcell.Key) {
		if key != tcell.KeyEnter {
			a.closeModal()
			return
		}
		dst := strings.TrimSpace(input.GetText())
		a.closeModal()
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
			a.tv.QueueUpdateDraw(func() {
				if err != nil {
					a.flashf("%v", err)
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
				a.flash = string(dry)
				a.confirm(act, row)
			})
		}()
	})
	a.mode = "prompt"
	box := tview.NewFlex().SetDirection(tview.FlexRow).AddItem(input, 1, 0, true)
	box.SetBorder(true).SetTitle(" " + kind + " ")
	a.pages.AddPage("prompt", centered(box, 60, 5), true, true)
	a.tv.SetFocus(input)
}

func (a *App) promptProperty(add bool) {
	f := a.current()
	label := "key=value: "
	input := tview.NewInputField().SetLabel(label)
	input.SetDoneFunc(func(key tcell.Key) {
		if key != tcell.KeyEnter {
			a.closeModal()
			return
		}
		val := strings.TrimSpace(input.GetText())
		a.closeModal()
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			err := a.backend.RT.SetProperties(ctx, f.scope.Repo, f.scope.Path, val, false)
			a.tv.QueueUpdateDraw(func() {
				if err != nil {
					a.flashf("%v", err)
					return
				}
				a.reload(true)
			})
		}()
	})
	a.mode = "prompt"
	box := tview.NewFlex().AddItem(input, 0, 1, true)
	box.SetBorder(true).SetTitle(" property ")
	a.pages.AddPage("prompt", centered(box, 60, 3), true, true)
	a.tv.SetFocus(input)
	_ = add
}

func (a *App) saveAQL() {
	q := a.current().scope.Query
	if q == "" {
		return
	}
	if a.cfg.File.AQL == nil {
		a.cfg.File.AQL = map[string]string{}
	}
	name := fmt.Sprintf("q%d", len(a.cfg.File.AQL)+1)
	a.cfg.File.AQL[name] = q
	_ = config.SaveFile(config.ConfigFile(), a.cfg.File)
	a.flashf("saved %s", name)
}

func (a *App) sortByLetter(letter byte) {
	res := a.registry[a.current().view]
	cols := res.Columns(a.wide)
	if a.current().view == "aql" {
		cols = resource.AQLColumns(a.page)
	}
	for i, c := range cols {
		if len(c.Name) > 0 && c.Name[0] == letter {
			f := a.current()
			if f.sortCol == i {
				f.sortDesc = !f.sortDesc
			} else {
				f.sortCol = i
				f.sortDesc = false
			}
			a.setCurrent(f)
			a.applyFilterSort()
			a.table.SetData(cols, a.rows, a.table.SelectedKey())
			a.renderChrome()
			return
		}
	}
}

func (a *App) favourite(n string) {
	if q, ok := a.cfg.File.Favourites[n]; ok {
		a.runCommand(q)
		return
	}
	if q, ok := a.cfg.File.AQL[n]; ok {
		a.runCommand("aql " + q)
	}
}

func centered(p tview.Primitive, w, h int) tview.Primitive {
	return tview.NewFlex().
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexRow).
			AddItem(nil, 0, 1, false).
			AddItem(p, h, 0, true).
			AddItem(nil, 0, 1, false), w, 0, true).
		AddItem(nil, 0, 1, false)
}

func loadHotkeys() map[string]string {
	out := map[string]string{}
	data, err := os.ReadFile(config.HotkeysFile())
	if err != nil {
		data, err = os.ReadFile("hotkeys.yaml")
	}
	if err != nil {
		return out
	}
	_ = yaml.Unmarshal(data, &out)
	return out
}

func appendAudit(e client.AuditEntry) {
	path := config.AuditLogFile()
	_ = os.MkdirAll(filepath.Dir(path), 0o700)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer func() { _ = f.Close() }()
	_, _ = fmt.Fprintf(f, "%s context=%s user=%s method=%s path=%s status=%d summary=%s\n",
		e.Time.Format(time.RFC3339), e.Context, e.User, e.Method, e.Path, e.Status, e.Summary)
}

func base64Encode(s string) string {
	return encodeB64(s)
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}
