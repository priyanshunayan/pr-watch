#!/bin/sh
set -eu
cd "$(dirname "$0")"
command -v gh >/dev/null || { echo "Install GitHub CLI first: https://cli.github.com" >&2; exit 1; }
gh auth status --hostname github.com >/dev/null || { echo "Run gh auth login first" >&2; exit 1; }
dest="$HOME/.local/share/pr-watch/gh-pr-watch"
mkdir -p "$dest"
if [ -f ./go.mod ]; then
  go build -trimpath -o "$dest/gh-pr-watch" .
else
  install -m 755 ./gh-pr-watch "$dest/gh-pr-watch.new"
  mv "$dest/gh-pr-watch.new" "$dest/gh-pr-watch"
fi
cd "$dest"
if ! gh extension list | grep -Eq '^gh pr-watch[[:space:]]'; then
  gh extension install .
fi
gh pr-watch setup
