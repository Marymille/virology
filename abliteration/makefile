SHELL := /bin/bash
GO    := go
AGENT  := agent/cmd/agent
SERVER := server/cmd/server

.PHONY: build build-server build-agent build-frontend run-server demo clean test

build: build-frontend build-server build-agent

build-frontend:
	cd frontend && npm ci && npm run build
	rm -rf server/web/dist && cp -r frontend/dist server/web/dist

build-server:
	cd server && $(GO) build -o ../bin/server ./cmd/server

build-agent:
	cd agent && GOOS=windows GOARCH=amd64 \
		$(GO) build -ldflags "-s -w" -o ../bin/agent.exe ./cmd/agent

run-server:
	./bin/server --listen :8443 --ca ca.pem

demo: build
	./scripts/demo.sh

clean:
	rm -rf bin server/web/dist
