#!/usr/bin/env bash
set -euo pipefail

GOOS=windows GOARCH=amd64 go build -o bin/exchange-rate-api.exe ./src/cmd/main.go
