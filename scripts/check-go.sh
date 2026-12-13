#!/bin/sh
set -e
cd "$(dirname "$0")/../server"

unformatted=$(gofmt -l .)
if [ -n "$unformatted" ]; then
  echo "Run gofmt -w on:"; echo "$unformatted"; exit 1
fi

# domain/ holds the rules and must not depend on the framework or the outside.
if grep -rn --include='*.go' -e '"go.laravel.com' -e '"app/' domain | grep -v '"app/domain'; then
  echo "domain/ must not import go.laravel.com or other app packages"; exit 1
fi

go vet ./...
go test -race ./...
