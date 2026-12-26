set -euo pipefail
go version
# Refresh dependency metadata against the signed Go module mirror.
go get github.com/xtls/xray-core@cb0b20ee851d7fd68a903756b0c6ae3cd6486349
go mod tidy
go mod verify
mkdir -p dist
cp go.mod go.sum dist/
echo '---- BEGIN LOCK ----'
cat go.mod go.sum | gzip -n | base64
echo '---- END LOCK ----'
go install golang.org/x/vuln/cmd/govulncheck@v1.11.0
GOOS=windows GOARCH=amd64 govulncheck ./cmd/proxychecker
