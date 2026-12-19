# jf9s: a k9s-style terminal UI for JFrog

Dec 18, 2026 · @Rakesh A

jf9s is a keyboard-driven terminal UI for the JFrog Platform. It brings the k9s way of working to Artifactory and Xray: browse, filter, drill down and act without opening the web UI or writing curl calls. This document is the build spec for the agent that implements it, from an empty repo to v1.0.

## Summary and goals

**Problem.** Working with JFrog today means switching between the web UI, `jf` CLI commands and hand-written REST/AQL calls. Questions like “what are the biggest repos?”, “which builds produced this artifact?”, “why is this image blocked by Xray?” or “who owns this token?” each take several clicks or a custom script.

**Goals for v1.0**

1. One binary, `jf9s`, that starts in under 1 second and connects to any JFrog Platform instance (SaaS or self-hosted).
2. Uses the same server contexts as the `jf` CLI, so you need no new configuration.
3. k9s-style navigation: a `:` command bar to switch resource views, `/` to filter, `Enter` to drill down, `Esc` to go back, `?` for help, and a breadcrumb trail.
4. Read coverage for the resources an SRE touches daily: repositories, artifacts (tree browse), builds, packages, Xray violations, users/groups/permissions, access tokens, system health.
5. Safe write actions behind confirmations: delete artifact, copy/move, set properties, revoke token, trigger Xray scan, clear repo cache. A `--readonly` mode turns them all off.
6. Built to be extended: adding a new resource view means writing one Go file that implements one interface.

**Non-goals for v1.0**

- Replacing the `jf` CLI for uploads, downloads or build-info publishing. jf9s can shell out to `jf` for those later.
- Creating or editing repository configuration (layouts, replication, remote settings). These stay read-only in v1.
- JFrog Pipelines, Distribution, Mission Control and Curation views. They are candidates for after v1.
- A plugin system. The view interface is internal only in v1.

**Prior art**

- [k9s](https://k9scli.io): the UX model to copy. Its source (Go, tview) is the best reference for layout, keymaps, skins and the command bar.
- [arty-mc](https://pypi.org/project/arty-mc/): a Python/Textual dual-pane file manager for Artifactory, in the style of Midnight Commander. It only covers browsing, copy and delete. jf9s is broader and resource-oriented rather than a file manager.
- `jf` CLI and [jfrog-client-go](https://github.com/jfrog/jfrog-client-go): the official CLI and its Go SDK. jf9s should reuse the SDK where it covers an API cleanly.

## UX model

jf9s copies the k9s mental model on purpose: every view is a sortable table of one resource type, and every action is one or two keys away.

**Screen layout (top to bottom)**

```text
┌ jf9s ─ ctx: acme-prod (https://acme.jfrog.io) ─ user: jdoe ─ Artifactory 7.x ─ Xray 3.x ───── <?>help ┐
│ <d> describe  <y> yaml/json  <p> props  <x> xray  <ctrl-d> delete  <c> copy  <m> move  ...           │  ← context key hints
├─ Repositories(all)[412] ────────────────────────────────────────────── /docker ─────────────────────┤
│ KEY ↑                 TYPE     PKG     FILES     SIZE      LAST DEPLOYED   XRAY                       │
│ docker-local          LOCAL    docker  182,331   4.2 TiB   2m              ✔                          │
│ docker-remote         REMOTE   docker  12,004    880 GiB   14s             ✔                          │
│ ...                                                                                                     │
├──────────────────────────────────────────────────────────────────────────────────────────────────────┤
│ <repos> > docker-local > myteam/api                                     ↻ 30s   ⚠ 1 error (see :log) │  ← breadcrumbs + status
└──────────────────────────────────────────────────────────────────────────────────────────────────────┘
```

- **Header:** active context, platform URL, current user, product versions, help hint. One extra line lists the actions valid in the current view (the keys are generated from the view’s action list, never hand-written).
- **Body:** one table per view, title as `Kind(scope)[count]`, with the active filter shown on the right of the title bar.
- **Footer:** breadcrumb trail, refresh interval and age, and a short flash area for errors and confirmations.

**Interaction rules**

1. `:` opens the command bar with fuzzy completion over view names and aliases (`:repos`, `:r`, `:builds`, `:xray`, `:ctx`). `:repos docker-local` jumps straight into a repo.
2. `/` filters the visible rows (substring, case-insensitive); `/!term` negates; `/-l key=value` filters on a property or label column where the view supports it. Filters are kept per view while navigating back.
3. `Enter` drills down to the natural child view (repo → tree, build → build runs → artifacts, violation → affected artifact). `Esc` pops the stack.
4. `d` describes (pretty, human-oriented), `y` shows the raw JSON from the API, `e` opens the raw JSON in `$EDITOR` read-only. Both views can be scrolled, searched and copied.
5. Column sorting is `Shift+<letter of column>` as in k9s (for example `Shift-S` sorts by size). Sort state is kept per view.
6. Destructive keys use `Ctrl` (`Ctrl-D` delete, `Ctrl-K` revoke). They always open a confirm dialog that repeats the full target path.
7. Every view refreshes on a timer (default 30 s, per-view override). `Ctrl-R` forces a refresh. Views backed by expensive calls (storage summary, AQL) refresh only on demand.
8. Skins: a YAML colour scheme like k9s skins. Default dark theme, respect `NO_COLOR`.

## Tech stack and repo layout

Use Go and tview, the same base as k9s, so the agent can lift proven patterns for tables, key actions and the command bar instead of reinventing them.

| Concern | Choice | Why |
| --- | --- | --- |
| Language | Go, latest stable release | Single static binary, same language as `jf` and k9s |
| TUI framework | `github.com/rivo/tview` + `github.com/gdamore/tcell/v2` | k9s uses it; virtualised tables handle 100k+ rows; mature focus/page model |
| HTTP | Own thin client on `net/http` | Full control over pagination, cancellation, retries and request logging |
| JFrog SDK | `jfrog-client-go` only where it saves real work (AQL helpers, build info types) | It covers Artifactory well, but versions move fast and it pulls many deps; keep it behind the `client` interface |
| CLI flags | `github.com/spf13/cobra` | `jf9s`, `jf9s version`, `jf9s info`, `jf9s --context x` |
| Config | `gopkg.in/yaml.v3` | jf9s’s own config, skins, aliases, hotkeys |
| Fuzzy matching | `github.com/sahilm/fuzzy` | Command bar completion |
| Logging | `log/slog` to a file | Never log to the terminal while the TUI runs |
| Tests | `testing`, `httptest`, `github.com/stretchr/testify` | Recorded API fixtures, no live server needed in CI |
| Release | GoReleaser + GitHub Actions | GitHub Releases for Linux/macOS/Windows, amd64/arm64, plus a Homebrew tap |

Bubble Tea is the main alternative. It is pleasant for small apps, but large, constantly refreshing tables and nested pages are where tview is stronger. Record this as ADR-0001 in the repo.

**Repo layout**

```text
jf9s/
├── cmd/jf9s/main.go              # cobra root, flags, starts app
├── internal/
│   ├── config/                   # jf9s config, jf CLI context loader, skins, aliases
│   ├── client/                   # transport, auth, retries, pagination helpers
│   │   ├── artifactory/          # repos, storage, AQL, builds, props, packages
│   │   ├── xray/                 # violations, watches, policies, scans, summaries
│   │   ├── access/               # users, groups, permissions, tokens, projects
│   │   └── system/               # ping, version, health, license
│   ├── model/                    # plain structs used by views (no tview imports)
│   ├── resource/                 # one file per resource: columns, fetch, actions, children
│   ├── dao/                      # cache + refresh scheduler between resource and client
│   ├── ui/                       # tview widgets: table, header, crumbs, prompt, dialogs, details
│   └── app/                      # app state, nav stack, command registry, key dispatch
├── testdata/fixtures/            # recorded JSON responses per endpoint
├── docs/adr/                     # ADR-0001 tview, ADR-0002 auth, ...
├── skins/                        # default.yaml, light.yaml
└── .goreleaser.yaml
```

Rule for the agent: `resource/` and `model/` must never import `tview`. Only `ui/` and `app/` touch the terminal. This keeps the data layer testable without a screen.

## Configuration, contexts and authentication

A “context” in jf9s means one JFrog Platform server plus credentials, the same thing a k9s context is for a cluster. By default jf9s reads its contexts from the `jf` CLI, so anyone who has run `jf config add` or `jf login` can start it with no setup.

**Where contexts come from, in order of precedence**

1. Flags: `--url` plus a token from `JF9S_ACCESS_TOKEN`. Never accept a token as a flag value, because it ends up in shell history.
2. `--context <id>`, or the `currentContext` saved in jf9s’s own config.
3. The `jf` CLI config: `$JFROG_CLI_HOME_DIR/jfrog-cli.conf.v6`, default `~/.jfrog/jfrog-cli.conf.v6`. It is JSON with a `servers` array, each entry with a `serverId`, URLs, credentials and an `isDefault` flag ([JFrog docs](https://docs.jfrog.com/integrations/docs/enterprise-configuration-reference)). The default server becomes the initial context.
4. jf9s’s own contexts in `~/.config/jf9s/config.yaml`, for servers you don’t want in the `jf` config.

**Handling the jf CLI config**

- Read the file only. jf9s never writes to it itself.
- Every server entry becomes a context. The starting context is the CLI’s active server (set with `jf config use`), unless `--context` or `JFROG_CLI_SERVER_ID` says otherwise, so jf9s opens on the same server as the user’s shell.
- Service URLs: use `artifactoryUrl`, `xrayUrl` and `accessUrl` from the entry when set. Otherwise derive them from the platform `url` as `<url>/artifactory/`, `<url>/xray/` and `<url>/access/`.

**Using the jf CLI when it is installed**

jf9s keeps its own HTTP client for all normal traffic, because it is fast and cancellable. It hands `jf` the jobs the CLI already does better. At startup it runs `jf --version` once and records the result; every item below is skipped cleanly when `jf` is missing.

1. **Credentials come from jf.** At startup and after any 401, run `jf config export <serverId>` and decode its Config Token, a base64 JSON object with the server URLs and credentials ([JFrog docs](https://docs.jfrog.com/integrations/docs/jf-config-export)). This handles encrypted configs and always picks up the latest token after the CLI has refreshed it.
2. **jf owns token refresh.** jf9s never calls the refresh-token API for a context that comes from the jf CLI. A refresh rotates both tokens and invalidates the old refresh token at once, so a second refresher would break the user’s `jf` login. On a 401: re-export once; if the token is still rejected, show “run `jf login` or `jf config edit <id>`” and offer `Ctrl-R` to retry. The agent should check whether an ordinary `jf` command (for example `jf rt ping --server-id <id>`) triggers the CLI’s refresh, and if so run it before giving up.
3. **`transport: jf` as a fallback.** A per-context setting sends every request through `jf api`, which calls any JFrog Platform endpoint with the configured URL and credentials and needs jf CLI 2.100.0 or later ([JFrog docs](https://docs.jfrog.com/integrations/docs/use-api-endpoints-via-cli)). Use it for setups the native client can’t handle. It costs one process per request, so the minimum refresh interval rises to 60 s and background paging is limited to 2 pages at a time. Cancellation kills the process. The agent must test how `jf api` reports HTTP status codes before relying on it. Never use `jf rt curl`: it always exits 0 whatever the HTTP status, and it is planned for deprecation ([JFrog docs](https://docs.jfrog.com/integrations/docs/curl-integration)).
4. **Same server switching as the shell.** In `:ctx`, `Enter` switches only inside jf9s. `U` runs `jf config use <id>` to also make it the CLI’s active server, so the CLI does the write, not jf9s.
5. **Transfers after v1.** Downloads and uploads go through `jf rt dl` and `jf rt u` when `jf` is installed, with progress in the status bar, so jf9s gets checksum skipping and parallel transfers for free. Without `jf`, only single-file downloads are offered.
6. **Without jf.** Unencrypted token entries in the jf config still work. Encrypted entries are listed in `:ctx` but greyed out, with a hint to install `jf`.

**Auth methods in v1:** bearer access tokens (including reference tokens), username/password basic auth, `tokenCommand`, and mTLS client certificates. Anything else the jf CLI supports, such as browser SSO login, works through the jf CLI integration below. Never print a token. Log only the token subject and expiry decoded from the JWT.

**jf9s config file** (`~/.config/jf9s/config.yaml`, honour `XDG_CONFIG_HOME`)

```yaml
jf9s:
  currentContext: acme-prod
  refreshRate: 30s          # default refresh for all views
  readOnly: false           # global kill switch for write actions
  logFile: ~/.local/state/jf9s/jf9s.log
  logLevel: info
  skin: default
  ui:
    headless: false         # hide the header
    crumbsless: false
    defaultView: repos
  contexts:                 # optional extra contexts, merged with jf CLI ones
    lab:
      url: https://lab.jfrog.example.internal
      tokenCommand: ["pass", "show", "jfrog/lab"]   # stdout = token, run on demand
      readOnly: true        # per-context override
      project: platform     # default project scope for this context
      transport: http       # http (default) or jf: send every request through `jf api`
      proxyURL: http://proxy.example.internal:3128  # else HTTPS_PROXY / NO_PROXY
      caFile: /etc/ssl/certs/corp-ca.pem           # or caData: <base64 PEM>
      tlsServerName: lab.jfrog.example.internal
      insecureSkipTLSVerify: false
      clientCert: ~/.config/jf9s/certs/lab.crt     # or clientCertData
      clientKey: ~/.config/jf9s/certs/lab.key      # or clientKeyData
aliases:                    # user command aliases, like k9s aliases.yaml
  dl: repos docker-local
  v: violations
```

**Proxy and TLS work like kubeconfig.** Each context can set `proxyURL`, a CA (`caFile` or inline `caData`), `tlsServerName`, `insecureSkipTLSVerify` and a client certificate and key (file or inline data). These mirror kubeconfig’s `proxy-url`, `certificate-authority(-data)`, `tls-server-name`, `insecure-skip-tls-verify` and `client-certificate(-data)`/`client-key(-data)`. Without `proxyURL`, jf9s honours `HTTPS_PROXY`, `HTTP_PROXY` and `NO_PROXY`. A custom CA is added to the system pool, never replaces it. For contexts from the jf CLI, jf9s uses the TLS settings stored in that server entry. `insecureSkipTLSVerify: true` shows a yellow `TLS!` badge in the header.

`readOnly` can be set globally or per context. There is no automatic read-only default for production contexts: it applies only when the user sets it.

The `:ctx` view lists all contexts with source (jf CLI or jf9s), URL, auth type, read-only flag and whether a ping works. `Enter` switches context, which clears all caches and returns to the default view.

## Architecture

jf9s is six thin layers. Each layer only talks to the one below it, and only `client` makes network calls.

*Diagram: Only the client layer talks to JFrog, and all writes pass one gate (jf9s layers · 6 layers, config on the side)*

Rows flow up from `dao` to the table through the app’s update queue. Calls and writes flow down, and every write funnels through `client.Mutate`.

**Core contract: one interface per view**

```go
// internal/resource/resource.go — must not import tview or tcell
type Resource interface {
    Meta() Meta                                   // name, aliases, title, refresh policy, admin-only flag
    Columns(wide bool) []Column                   // header, width hint, sort type
    List(ctx context.Context, s Scope, cursor string) (Page, error)
    Describe(ctx context.Context, r Row) (Detail, error)
    Raw(ctx context.Context, r Row) ([]byte, error)
    Actions(r Row, caps Capabilities) []Action    // caps = read-only, admin, product versions
    Child(r Row) (view string, s Scope, ok bool)   // where Enter goes
}

type Scope struct {
    Context, Project, Repo, Path, Build string
    Filter map[string]string // server-side filters, e.g. severity=High
}

type Page struct {
    Rows  []Row
    Next  string // opaque cursor or offset; "" when done
    Total int    // -1 when unknown
}

type Row struct {
    Key    string // stable identity; keeps the cursor on refresh
    Cells  []string
    Sort   []any  // typed values per column (int64 sizes, time.Time)
    Object any    // the model struct, for describe and actions
}

type Action struct {
    Binding string       // "d", "ctrl-d", "shift-s"
    Name    string       // shown in hints and help
    Mutates bool         // hidden and blocked in read-only mode
    Confirm ConfirmLevel // None, YesNo, TypeToConfirm
    Run     func(ctx context.Context, r Row) (Result, error)
}
```

Adding a view is one file in `internal/resource/` plus one line in the registry. The UI builds the table, key hints, help and command-bar entry from these methods.

**Concurrency model**

- tview owns the main goroutine. Any change to widgets goes through `app.QueueUpdateDraw`; nothing else touches them.
- `dao.Watch(view, scope)` returns a channel of `Update{Page, Err, Stale}`. Only the visible view has a running refresh ticker. Leaving a view cancels its context, which stops in-flight HTTP calls.
- Background page loading appends rows in batches of 500 so the table never re-renders 50,000 rows at once.
- Switching context drops every cache and watch, then rebuilds the client.

## Resource catalogue

v1.0 ships 18 views. Phase numbers refer to the milestones below. Every view must cope with HTTP 403 by showing “not permitted for \<user>” in place of the table, never an empty table that looks like “no data”.

**Views**

| View (aliases) | Columns | Enter goes to | Actions | Phase |
| --- | --- | --- | --- | --- |
| `ctx` | ID, SOURCE, URL, AUTH, READONLY, PING | switch context | `d`, `Ctrl-R` re-ping | 1 |
| `repos` (`r`, `repo`) | KEY, TYPE, PKG, PROJECT, FILES, SIZE, % OF TOTAL, REMOTE URL | `tree` at repo root | `d`, `y`, `z` zap cache (remote only), `x` Xray scan status | 1 |
| `tree` (`ls`) | NAME, KIND, SIZE, MODIFIED, MODIFIED BY, SHA256 (short), DOWNLOADS | folder: deeper; file: `describe` | `p` props, `x` Xray summary, `c` copy, `m` move, `Ctrl-D` delete, `u` copy URL, `o` open in browser | 1 (browse), 3 (writes) |
| `describe` (item) | key/value sheet: path, size, checksums, created, modified, props, Xray status | none | `y` raw JSON, `p` props | 1 |
| `props` | KEY, VALUE | none | `a` add, `e` edit, `Ctrl-D` delete | 3 |
| `aql` | dynamic, taken from the `include` fields | item: `describe` | `:aql <query>`, `s` save query to config | 2 |
| `builds` (`b`) | NAME, LATEST, LAST STARTED, PROJECT | `buildruns` | `d`, `y` | 2 |
| `buildruns` | NUMBER, STARTED, AGENT, VCS REVISION, MODULES, ARTIFACTS, PROMOTION | `buildartifacts` | `x` Xray build summary, `d`, `y` | 2 |
| `buildartifacts` | MODULE, NAME, TYPE, SHA1, scope (deps) | `tree` at the artifact | `Tab` toggles artifacts / dependencies | 2 |
| `violations` (`v`, `vio`) | SEVERITY, TYPE, ISSUE, CVE, SUMMARY, IMPACTED, WATCH, POLICY, CREATED | `describe` with remediation | `/` filters map to API filters (severity, watch, type) | 2 |
| `watches`, `policies` | NAME, RESOURCES, POLICIES / NAME, TYPE, RULES, CREATED | the linked policies or watches | `d`, `y` | 4 |
| `users` (`u`) | NAME, REALM, STATUS, ADMIN, GROUPS, LAST LOGIN | `describe` | `d`, `y` | 4 |
| `groups`, `permissions` | NAME, REALM, MEMBERS / NAME, REPOS, BUILDS, PRINCIPALS | members or targets | `d`, `y` | 4 |
| `tokens` (`tok`) | ID, SUBJECT, DESCRIPTION, SCOPE, ISSUED, EXPIRES, LAST USED, REFRESHABLE | `describe` | `Ctrl-K` revoke | 4 |
| `projects` (`proj`) | KEY, NAME, STORAGE QUOTA, REPOS, MEMBERS | `repos` filtered to the project | `d`, `y` | 4 |
| `pulse` (`health`) | SERVICE, NODE, STATE, VERSION, LATENCY | none | auto-refresh every 10 s | 1 |

After v1.0: packages (Metadata GraphQL API), release bundles v2, replication and federation status, Xray ignore rules, build diffs, and the `:xray` component search.

**API endpoints per view**

Paths are relative to the platform URL. The agent must confirm each one against the OpenAPI specs on docs.jfrog.com before writing a client method. The site publishes a machine-readable index at [docs.jfrog.com/llms.txt](https://docs.jfrog.com/llms.txt) with per-endpoint Markdown pages that include the OpenAPI definition.

| View | Calls | Notes |
| --- | --- | --- |
| `pulse` | `GET /router/api/v1/system/health`, `GET /artifactory/api/system/ping`, `GET /artifactory/api/system/version`, `GET /xray/api/v1/system/ping`, `GET /xray/api/v1/system/version` | Also used at startup to fill the header |
| `repos` | `GET /artifactory/api/repositories` (filters `type`, `packageType`, `project`), `GET /artifactory/api/repositories/{key}` | Sizes come from `GET /artifactory/api/storageinfo`, which is admin-only ([docs](https://jfrog.com/help/r/jfrog-rest-apis/get-storage-summary-info)). Non-admins see blank size columns, not an error |
| `tree` | `POST /artifactory/api/search/aql` with `items.find({"repo":..,"path":..,"type":"any"})` plus `.include(...)`, `.sort()`, `.offset()`, `.limit()` | One AQL call returns size, modified and modified\_by for a whole folder. Fall back to `GET /artifactory/api/storage/{repo}/{path}` if AQL is refused |
| `describe` | `GET /artifactory/api/storage/{repo}/{path}`, `?properties`, `?stats` | Three calls in parallel |
| `props` | `PUT /artifactory/api/storage/{repo}/{path}?properties=k=v`, `DELETE ...?properties=k` | `recursive=0` by default, ask before recursive |
| delete / copy / move | `DELETE /artifactory/{repo}/{path}`, `POST /artifactory/api/copy/{src}?to=/{dst}`, `POST /artifactory/api/move/{src}?to=/{dst}` | Always run copy and move with `dry=1` first and show the result in the confirm dialog |
| zap | `POST /artifactory/api/zap/{repoPath}` | Remote repos only; needs Manage or Delete on the repo ([docs](https://docs.jfrog.com/artifactory/reference/zapcache.md)) |
| `builds` | `GET /artifactory/api/build`, `GET /artifactory/api/build/{name}`, `GET /artifactory/api/build/{name}/{number}` | Pass `project=` when a project is selected |
| `violations` | `POST /xray/api/v1/violations` (filters + `limit`/`offset`) | Use `POST /xray/api/v2/violations` with cursor paging when it is available. It exists from Xray 3.152.0 behind a system property that is off by default, and returns 404 when disabled ([docs](https://docs.jfrog.com/security/reference/get-violations-v2)). Probe once per context and cache the answer |
| Xray on an item | `POST /xray/api/v1/summary/artifact`, `POST /xray/api/v1/artifact/status`, `POST /xray/api/v1/scanArtifact` | Scan needs the Manage Xray Metadata permission ([docs](https://jfrog.com/help/r/xray-rest-apis/scan-artifact)) |
| `watches`, `policies` | `GET /xray/api/v2/watches`, `GET /xray/api/v2/policies` | Read-only |
| `users`, `groups`, `permissions` | `GET /access/api/v2/users`, `GET /access/api/v2/groups`, `GET /access/api/v2/permissions` | Admin only. Users default to a 1,000-row limit, so always pass `limit` ([docs](https://jfrog.com/help/r/jfrog-rest-apis/get-user-list)) |
| `tokens` | `GET /access/api/v1/tokens`, `DELETE /access/api/v1/tokens/{id}` | Admins see all tokens, other users only their own ([docs](https://docs.jfrog.com/administration/reference/gettokens-1)) |
| `projects` | `GET /access/api/v1/projects` | Projects are optional; hide the view on 404 |

Use only the Access API for users, groups, tokens and permissions. JFrog announced in Artifactory 7.161.5 that the older `/artifactory/api/security/*` endpoints are being deprecated, and disabled endpoints return 410 Gone ([docs](https://docs.jfrog.com/integrations/docs/deprecated-jfrog-apis)). Log a warning when any response carries a `Deprecation` header.

## Keybindings and commands

The defaults follow k9s wherever the action has a k9s equivalent, so muscle memory carries over. All bindings can be changed in `~/.config/jf9s/hotkeys.yaml`.

**Global keys**

| Key | Action |
| --- | --- |
| `:` | Command bar (views, aliases, `:ctx <id>`, `:aql <query>`, `:q` quit) |
| `/` | Filter rows; `Esc` clears the filter |
| `?` | Help: lists the keys for the current view, generated from its actions |
| `Enter` / `Esc` | Drill down / go back one level |
| `j` `k` `g` `G` `Ctrl-F` `Ctrl-B` | Move down, up, top, bottom, page down, page up (arrows also work) |
| `Shift-<letter>` | Sort by the column starting with that letter; press again to reverse |
| `Ctrl-R` | Refresh now |
| `Ctrl-A` | List every alias and view |
| `Ctrl-W` | Toggle wide mode (extra columns per view) |
| `Ctrl-Q` or `:q` | Quit |
| `0`–`9` | Favourite repos or saved AQL queries, set in config (like k9s namespace shortcuts) |

**Common resource keys**

| Key | Action |
| --- | --- |
| `d` | Describe (human-readable) |
| `y` | Raw JSON |
| `e` | Open raw JSON in `$EDITOR` (read-only temp file) |
| `p` | Properties |
| `x` | Xray summary or scan status |
| `u` | Copy the item’s URL to the clipboard (OSC 52, so it works over SSH) |
| `o` | Open the item in the JFrog web UI |
| `c` / `m` | Copy / move (prompt for target, dry run first) |
| `Ctrl-D` | Delete |
| `Ctrl-K` | Revoke (tokens) |
| `z` | Zap cache (remote repos) |
| `Space` | Mark rows for bulk actions (delete, copy, move) |

**Command line**

```text
jf9s                          # start with current context
jf9s --context lab            # pick a context
jf9s --readonly               # disable all write actions
jf9s -c repos docker-local    # start in a given view
jf9s info                     # print config paths, contexts, log file
jf9s version
```

## Safety model

jf9s points at production artifact stores, so every write passes through one gate in code, and that gate is easy to test.

1. **One write path.** Every mutating call goes through `client.Mutate(ctx, op)`. `op` describes the method, the path, a human summary and a reversibility flag. No resource may call `http.Client` directly for a write. A lint test fails the build if `resource/` contains `http.MethodDelete`, `MethodPut` or `MethodPost` outside the AQL and search calls, which are POSTs that read.
2. **Read-only mode.** Enabled by `--readonly`, by the global config, or per context. In read-only mode, write actions are hidden from the key hints and help, and `Mutate` returns an error even if called. The header shows a red `RO` badge.
3. **Confirmations.** Every write opens a dialog that shows the context ID, the full target path or paths, the item count and the dry-run result where the API supports one. Deleting more than 1 item requires typing the repo key (or `yes` for tokens), not just pressing `y`.
4. **No recursive surprises.** Folder delete, recursive property changes and bulk actions show the item count and total size from AQL before asking.
5. **Audit trail.** Every write is logged locally with timestamp, context, user, method, path and HTTP status. JFrog keeps its own audit, but this one is useful when the user asks “what did I just do”.
6. **Permissions.** jf9s never checks permissions up front. It lets the server decide, and turns 401, 403 and 404 into clear messages in the view. On start it reads the token’s scope (from the JWT, without verifying it) to grey out admin-only views and avoid a wall of 403s.
7. **Secrets.** Tokens never reach the log, the raw JSON view, the clipboard or crash output. The `client` layer redacts the `Authorization` header and any JSON field named `*token*`, `password` or `secret` before logging.

## Performance, pagination, errors and logging

The UI must never freeze on the network. Every fetch runs in a goroutine with a `context.Context` that is cancelled when the user leaves the view.

**Budgets**

| Metric | Target |
| --- | --- |
| Cold start to first rendered view | < 1 s on a warm network; the header can fill in later |
| Key press to screen update (cached data) | < 50 ms |
| Memory with 100,000 rows loaded | < 300 MB |
| Requests per minute at idle (default refresh) | < 10 per open view |
| HTTP timeout | 15 s per request, configurable; AQL 60 s |

**Pagination**

- Table views load the first page (500 rows) right away, then fetch more pages in the background up to a cap (default 50,000 rows). The title shows `[500+]` while loading and the final count when done.
- AQL views use `.offset()` and `.limit()`. Violations use `offset` and `limit` on v1 and an opaque cursor on v2. Users need an explicit `limit`.
- Filtering with `/` is client-side on the loaded rows. If the cap was hit, the status bar says so and suggests `:aql` for a server-side search.

**Caching and refresh**

- The `dao` layer caches each resource list per context and key for its refresh interval. Going back to a view shows cached data at once and refreshes in the background.
- Expensive calls (`storageinfo`, full AQL scans) are marked `OnDemand` and refresh only on `Ctrl-R`.
- Refresh keeps the cursor on the same row key, not the same row index.

**Errors**

- Retry idempotent GETs up to 3 times with jittered backoff on 429, 502, 503 and 504, honouring `Retry-After`. Never retry writes automatically.
- Show errors in the flash area for 5 s, and keep them in a `:log` view with the request ID, method, path, status and the first 2 KB of the body.
- A failed refresh keeps the last good data on screen and marks the title with a stale age, for example `↻ failed 2m ago`.

**Logging**

- `slog` JSON to `~/.local/state/jf9s/jf9s.log` (honour `XDG_STATE_HOME`), rotated at 10 MB, 3 files kept.
- `--log-level debug` logs every request with timing, redacted as described in the safety model.
- A crash restores the terminal first, then writes the stack trace to the log and prints its path.

## Testing strategy

CI must pass with no JFrog server. A live instance is only used for an optional, manually triggered contract test.

| Layer | What to test | How |
| --- | --- | --- |
| `client/*` | Request building, auth headers, pagination, retries, error mapping, redaction | `httptest.Server` serving recorded JSON from `testdata/fixtures/<service>/<endpoint>/*.json`; table-driven tests |
| `config` | jf CLI config parsing (plain and `enc: true`), precedence, XDG paths, `tokenCommand` | Fixture config files; fake `jf` binary on `PATH` for `config export` |
| `resource/*` | Columns rendered from models, sort keys, actions offered per role and read-only state, child navigation | Pure Go tests on `resource.Resource` with a fake `dao`; no terminal |
| `dao` | Cache expiry, cancellation on view exit, stale data kept on error | Fake clock and fake client |
| `ui` / `app` | Key dispatch, nav stack, command bar, confirm dialogs | `tcell.SimulationScreen` driving key events, then assert on screen cells (golden snapshots in `testdata/golden/`) |
| Safety | No write without confirm; read-only blocks every write; no `Mutate` bypass | Unit tests + the lint test from the safety model |
| Contract (optional) | Fixtures still match a real server | `make contract JF9S_CONTRACT_CONTEXT=lab`: re-records fixtures against a lab instance and diffs them; never against prod |

To get a disposable server for local development, the agent can use the JFrog Artifactory OSS or JCR Docker images, which cover the Artifactory views. Xray and Access views need a licensed trial or a lab instance, so they rely on recorded fixtures.

Coverage target: 80% for `client`, `config`, `dao` and `resource`; the UI layer is covered by golden snapshots instead of a number. Run `go vet`, `staticcheck`, `golangci-lint` and `go test -race ./...` on every pull request.

## Milestones and acceptance criteria

The work splits into five milestones. Each one ends in a tagged release that someone can install and use daily. Read-only value comes first; writes come only after the safety gate exists.

*Diagram: Five milestones, each shippable, end at v1.0 (delivery plan · 5 milestones, v0.1 to v1.0)*

M3 is the gate: no write action ships before `Mutate`, read-only mode and confirm dialogs are done and tested.

**M1 Browse (v0.1)**

- [ ] `go install` github.com/rakeshavasarala/jf9s/cmd/jf9s@latest and GoReleaser snapshot builds work for Linux, macOS and Windows
- [ ] Contexts load from `jfrog-cli.conf.v6`, including encrypted configs via `jf config export`; `:ctx` lists and switches them
- [ ] Header shows context, user, Artifactory and Xray versions; `pulse` shows service health
- [ ] `repos` lists all repo types with sizes for admins and blank sizes for others
- [ ] `tree` browses any local or remote-cache repo with 10,000+ items in a folder without freezing
- [ ] `describe`, `y` raw JSON, `/` filter, column sort, `?` help, breadcrumbs and `Esc` all work
- [ ] Logging, redaction and the `:log` view are in place

**M2 Investigate (v0.2)**

- [ ] `builds` → `buildruns` → `buildartifacts` drill-down works, with project scoping
- [ ] `:aql <query>` runs any `items.find` query and renders the included fields as columns; saved queries in config
- [ ] `violations` lists with filters for severity, type and watch; uses v2 cursor paging when the server supports it
- [ ] `x` on an artifact shows its Xray summary and scan status

**M3 Act safely (v0.3 beta)**

- [ ] `client.Mutate`, the safety lint test, read-only mode (flag, config, per context) and the `RO` badge
- [ ] Confirm dialogs with dry runs for copy and move, and type-to-confirm for bulk writes
- [ ] Properties add, edit and delete; item delete; copy; move; zap cache; Xray scan
- [ ] Multi-select with `Space` for bulk delete, copy and move
- [ ] Local audit log of every write

**M4 Administer (v0.4)**

- [ ] `users`, `groups`, `permissions`, `projects`, `watches` and `policies` views, admin-only views greyed out for others
- [ ] `tokens` view with expiry highlighting (expired red, under 7 days yellow) and `Ctrl-K` revoke

**M5 Release (v1.0)**

- [ ] Skins, `hotkeys.yaml`, user aliases, favourites on `0`–`9`, wide mode
- [ ] Performance budgets from the performance section measured and met against a lab instance
- [ ] GitHub Releases and a Homebrew tap, signed checksums, a README with a GIF, `CONTRIBUTING.md`
- [ ] Contract tests re-run against the lab instance with no diffs

## Instructions for the implementing agent

Work through the milestones in order and keep each one shippable. Stop and ask the owner only when a JFrog API behaves differently from this spec, or when a decision below doesn’t cover a case.

**How to work**

1. Start each milestone by writing or updating the matching ADR in `docs/adr/`, then the `client` methods with fixtures and tests, then the `resource` files, then the UI wiring.
2. Before writing any client method, open the endpoint’s page under [docs.jfrog.com](https://docs.jfrog.com/llms.txt) and copy its request and response shape into a fixture. Never guess field names.
3. Read the k9s source for patterns (table view, key actions, command bar, skins), but do not copy files wholesale. k9s is Apache-2.0, so keep its notice if any code is adapted.
4. Keep commits small, with Conventional Commit messages. One pull request per milestone, with a short demo recording (`vhs` or `asciinema`) in its description.
5. Update `README.md` (install, first run, keys) and `CHANGELOG.md` at the end of each milestone.
6. Don’t add dependencies beyond the stack table without an ADR saying why.

**Definition of done for each milestone**

- [ ] All views and actions listed for the milestone work against fixtures and, where possible, a lab instance
- [ ] `go test -race ./...`, `golangci-lint` and the safety lint pass
- [ ] Help screen and key hints are generated for every new view
- [ ] Read-only mode verified for every new write action
- [ ] Errors for 401, 403, 404 and network failure checked by hand in every new view
- [ ] README, CHANGELOG and ADRs updated
- [ ] Demo recording attached to the pull request

**Decisions**

- Open source at github.com/rakeshavasarala/jf9s under the Apache-2.0 licence, the same as k9s. The Go module path is github.com/rakeshavasarala/jf9s. CI on GitHub Actions; releases built by GoReleaser. The repo, docs, fixtures and examples use only generic names (`acme`, `example.internal`), never a real company’s.
- No automatic read-only mode for production contexts. Read-only applies only when the user sets it by flag, globally or per context.
- `tokenCommand` is the only secrets integration in v1. No Vault or OS keychain support.
- No minimum Artifactory or Xray version for now. Detect versions and features at runtime, hide what a server doesn’t support, and list the versions tested in the README.
- Projects are in use, so project scope is first-class: a `project` per context, a project selector in the header (`:proj`), and `project` passed to every API that accepts it.
- Proxy and custom CA settings follow the kubeconfig model, including mTLS client certificates in v1.
- When the jf CLI is installed, jf9s uses it for credentials and token refresh, with `transport: jf` as a fallback, as described in the configuration section.
