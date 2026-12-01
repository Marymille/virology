#!/bin/bash
set -e
cd agent
GOOS=windows GOARCH=amd64 go build -ldflags "-s -w" -o ../bin/agent.exe ./cmd/agent
ls -lh ../bin/agent.exe
