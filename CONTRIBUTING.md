# Contributing

1. Use Go stable.
2. Keep `internal/resource` and `internal/model` free of tview/tcell imports.
3. Confirm JFrog API shapes on docs.jfrog.com before adding a client method.
4. Add fixtures under `testdata/fixtures`.
5. Run `go test -race ./...` and `make lint`.
6. Use Conventional Commits.
7. Never point contract tests at production.
8. Local Artifactory OSS: `make docker-artifactory && make seed`.
