#!/usr/bin/env bash
# Runs the checks CI's check job runs and prints only failures. Success is a
# single "ok" line.
#
#   scripts/check.sh
#
# Keep in step with .github/workflows/ci.yml. The fidelity job (Node, the
# official compiler) is scripts/fixtures.sh --check.
set -uo pipefail
cd "$(dirname "$0")/.."

# CI builds with -mod=readonly. A GOFLAGS=-mod=mod in the environment would
# silently rewrite a stale go.mod here and pass what CI then rejects.
unset GOFLAGS

GOLANGCI="go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.14.0"

step() {
	local name=$1
	shift
	local out
	if ! out=$("$@" 2>&1); then
		# Passing packages are noise when hunting a failure; drop them.
		printf 'FAIL: %s\n' "$name"
		printf '%s\n' "$out" | grep -vE '^(ok |\? )'
		exit 1
	fi
}

step "go mod tidy" go mod tidy -diff
# The library's promise is one dependency, golang.org/x/net.
step "dependencies" bash -c 'deps=$(go list -m -f "{{if not .Main}}{{if not .Indirect}}{{.Path}}{{end}}{{end}}" all | sed /^$/d); [ "$deps" = golang.org/x/net ] || { echo "go.mod requires more than golang.org/x/net:"; echo "$deps"; exit 1; }'
step "gofumpt, goimports" $GOLANGCI fmt --diff ./...
step vet go vet ./...
step golangci-lint $GOLANGCI run ./...
step test go test -race -count=1 ./...
echo ok
