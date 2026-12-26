#!/usr/bin/env bash
set -euo pipefail
export CGO_ENABLED=0 GOTOOLCHAIN=local
go version
go mod download
go mod verify
go mod tidy -diff
gofmt -w cmd internal
echo 'BEGIN FORMAT'
git diff -- cmd internal | gzip -n | base64
echo 'END FORMAT'
go vet ./...
go test -timeout 90s -count=1 -v ./...
go install golang.org/x/vuln/cmd/govulncheck@v1.11.0
export GOOS=windows GOARCH=amd64
go vet ./...
"$(go env GOPATH)/bin/govulncheck" -show verbose ./cmd/proxychecker
mkdir -p dist
go build -mod=readonly -trimpath -buildvcs=false -ldflags "-s -w -X main.version=0.3.0-win.${GITHUB_SHA:0:12}" -o dist/ProxyChecker.exe ./cmd/proxychecker
go version -m dist/ProxyChecker.exe
(cd dist && sha256sum ProxyChecker.exe | tee SHA256SUMS.txt)
