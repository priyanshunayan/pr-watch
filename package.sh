#!/bin/sh
set -eu
out=$(mktemp -d)
trap 'rm -rf "$out"' EXIT
cp install.sh "$out/"
for arch in arm64 amd64; do
  case "$arch" in
    amd64) target=x86_64 ;;
    arm64) target=arm64 ;;
  esac
  ./notifier/build.sh "$out" "$target"
  GOOS=darwin GOARCH="$arch" CGO_ENABLED=0 go build -trimpath -o "$out/gh-pr-watch" .
  tar -czf "pr-watch-darwin-$arch.tar.gz" -C "$out" gh-pr-watch install.sh "PR Watch.app"
done
