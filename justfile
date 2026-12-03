# hodoo: a Go client and CLI for Odoo 19's JSON-2 API.
#
# Run `just` to list the recipes. Server recipes read ODOO_URL/ODOO_API_KEY
# from the environment, .env, or ~/.config/hodoo/env.

set shell := ["bash", "-uc"]
set positional-arguments

bin := justfile_directory() / "hodoo"

# List the recipes
default:
    @just --list

# Build the client binary
build:
    @go build -o {{ bin }} .

# Run the client: just run -- task ls --project acme ("--" is optional)
run *ARGS: build
    @if [ "${1:-}" = "--" ]; then shift; fi; {{ bin }} "$@"

# Formatting, vet, staticcheck, and offline tests
check:
    gofmt -l .
    go vet ./...
    go tool staticcheck ./...
    go test ./...

# The offline test suite alone
test:
    go test ./...

# Release build (stripped static binary with git tag version)
prod-build:
    CGO_ENABLED=0 go build -ldflags="-s -w -X github.com/hanzxtf/hodoo/internal/cli.Version=$(git describe --tags --always --dirty 2>/dev/null || echo dev)" -o {{ bin }} .

# Install the release binary onto PATH: needs root for /usr/local/bin
install prefix="/usr/local/bin": prod-build
    sudo install -d -m 0755 {{ prefix }}
    sudo install -m 0755 {{ bin }} {{ prefix }}/hodoo
    @echo "installed {{ prefix }}/hodoo"
    @{{ prefix }}/hodoo --version

# Is the client ready? Toolchain, binary, credentials, server, and identity
doctor:
    #!/usr/bin/env bash
    set -uo pipefail
    printf '%-12s' 'go'
    go version 2>/dev/null || echo 'not found (install Go 1.24+)'
    printf '%-12s' 'binary'
    if [ -x '{{ bin }}' ]; then
      echo '{{ bin }}'
    else
      echo 'not built yet: just build'
    fi
    printf '%-12s' 'credentials'
    if [ -f .env ]; then
      grep -oE '^[A-Z_]+=' .env | tr -d '=' | paste -sd' ' -
    else
      echo 'no .env: ODOO_URL and ODOO_API_KEY must come from the environment'
    fi
    printf '%-12s' 'output'
    echo "HODOO_OUTPUT=${HODOO_OUTPUT:-table (default)}"
    if [ -x '{{ bin }}' ]; then
      printf '%-12s' 'server'
      if '{{ bin }}' -q odoo-version 2>/dev/null; then
        printf '%-12s' 'identity'
        '{{ bin }}' -q whoami -o json 2>/dev/null |
          python3 -c 'import json,sys; d=json.load(sys.stdin); print(f"{d[\"uid\"]}")' ||
          echo 'could not identify the key: check --url/ODOO_URL and the key'
      else
        echo 'could not reach the server: check --url/ODOO_URL and the certificate (--insecure)'
      fi
    fi

# Remove build output and scenario scratch files
clean:
    rm -f {{ bin }} /tmp/hodoo-scenario-auth.json /tmp/hodoo-scenario-error.json
    @echo 'cleaned binary and scenario scratch files'
