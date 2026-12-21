.PHONY: test lint vet staticcheck build install docker-artifactory docker-artifactory-stop seed contract tidy

GO ?= go
IMAGE ?= releases-docker.jfrog.io/jfrog/artifactory-oss:latest
CONTAINER ?= jf9s-artifactory
JF9S_URL ?= http://localhost:8082

test:
	$(GO) test -race ./...

vet:
	$(GO) vet ./...

staticcheck:
	staticcheck ./...

lint: vet staticcheck
	golangci-lint run ./...
	$(GO) install github.com/rakeshavasarala/tui9s/cmd/safetylint@v0.2.0
	$(GO) vet -vettool=$$($(GO) env GOPATH)/bin/safetylint -allow-post=aql ./internal/resource

build:
	$(GO) build -o bin/jf9s ./cmd/jf9s

install:
	$(GO) install ./cmd/jf9s

tidy:
	$(GO) mod tidy

docker-artifactory:
	docker compose up -d
	@echo "Waiting for Artifactory OSS on $(JF9S_URL) ..."
	@for i in $$(seq 1 90); do \
		if curl -sf $(JF9S_URL)/router/api/v1/system/health >/dev/null 2>&1 || \
		   curl -sf $(JF9S_URL)/artifactory/api/system/ping >/dev/null 2>&1; then \
			echo "Artifactory is up"; exit 0; \
		fi; \
		sleep 5; \
	done; \
	echo "Artifactory did not become ready"; exit 1

docker-artifactory-stop:
	docker compose down

seed:
	./scripts/seed-artifactory.sh

contract:
	JF9S_LIVE_URL=$(JF9S_URL) $(GO) test ./internal/client/artifactory -run TestLiveDockerBrowse -count=1 -v
	./scripts/contract.sh
