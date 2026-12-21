# jf9s

A k9s-style terminal UI for the JFrog Platform.

## Install

```bash
go install github.com/rakeshavasarala/jf9s/cmd/jf9s@latest
```

## First run

jf9s reads the same contexts as the `jf` CLI (`~/.jfrog/jfrog-cli.conf.v6`). If you have already run `jf config add` or `jf login`, start:

```bash
jf9s
```

Without `jf`, point at a server with environment credentials (never pass a token as a flag):

```bash
export JF9S_USER=admin
export JF9S_PASSWORD=password
jf9s --url http://localhost:8082
```

Or:

```bash
export JF9S_ACCESS_TOKEN=...
jf9s --url https://acme.jfrog.io --readonly
```

## Keys

| Key | Action |
| --- | --- |
| `:` | Command bar (`:repos`, `:ctx`, `:aql`, `:q`) |
| `/` | Filter rows |
| `Enter` / `Esc` | Drill down / back |
| `d` / `y` / `e` | Describe / raw JSON / `$EDITOR` |
| `?` | Help |
| `Ctrl-R` | Refresh |
| `Ctrl-W` | Wide columns |
| `Ctrl-Q` | Quit |

Write actions (`Ctrl-D`, copy, move, zap, revoke) ask for confirmation and are hidden in `--readonly` mode.

## Plugins

Custom actions live in `~/.config/jf9s/plugins.yaml` and `~/.config/jf9s/plugins.d/*.yaml`. `:plugins` lists what loaded; `:runs` lists recent runs.

jf9s ships one default plugin on the build runs view:

- `x` shows Xray results already stored for the selected item.
- `Alt-x` runs a fresh `jf build-scan` of the selected build. It needs the `jf` CLI on `PATH` and a context that came from the `jf` CLI.

Opt-in file scan (downloads the file first, so it is not a default):

```yaml
plugins:
  file-scan:
    shortCut: Alt-s
    description: Download and scan this file
    scopes: [tree]
    when: {kind: file}
    workdir: true
    steps:
      - command: jf
        args: [rt, download, "$ITEM_REF", "$WORKDIR/"]
      - command: jf
        args: [scan, "$WORKDIR/$FILE"]
    background: true
    readOnly: true
```

## Local Artifactory OSS

```bash
make docker-artifactory
make seed
JF9S_USER=admin JF9S_PASSWORD=password jf9s --url http://localhost:8082
```

Artifactory OSS cannot create extra repositories over REST, so `make seed` writes into the default `example-repo-local` repository. OSS AQL rejects `.sort()`, and jf9s retries those queries without sorting. Copy, move, property writes, repository-config reads, and zap-on-local are Pro features; item delete still works on OSS. Xray and Projects views need a licensed platform; they are covered by fixtures in CI. Access APIs reject HTTP basic auth, so use `JF9S_ACCESS_TOKEN` for users, groups, permissions, and tokens.

A short demo of the browse flow is in [docs/demo.gif](docs/demo.gif).

## Tested versions

Artifactory OSS 7.161.26 (Docker, PostgreSQL). Other 7.x servers are detected at runtime.

## License

Apache-2.0
