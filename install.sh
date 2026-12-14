#!/bin/sh
set -eu
cd "$(dirname "$0")"
command -v gh >/dev/null || { echo "Install GitHub CLI first: https://cli.github.com" >&2; exit 1; }
gh auth status --hostname github.com >/dev/null || { echo "Run gh auth login first" >&2; exit 1; }
dest="$HOME/.local/share/pr-watch/gh-pr-watch"
mkdir -p "$dest" "$HOME/Applications"
app="$HOME/Applications/PR Watch.app"
if [ -f ./go.mod ]; then
  ./notifier/build.sh "$HOME/Applications" "$(uname -m)"
  go build -trimpath -o "$dest/gh-pr-watch" .
else
  ditto "PR Watch.app" "$app"
  install -m 755 ./gh-pr-watch "$dest/gh-pr-watch.new"
  mv "$dest/gh-pr-watch.new" "$dest/gh-pr-watch"
fi
/System/Library/Frameworks/CoreServices.framework/Frameworks/LaunchServices.framework/Support/lsregister -f "$app"
cd "$dest"
if ! gh extension list | grep -Eq '^gh pr-watch[[:space:]]'; then
  gh extension install .
fi
gh pr-watch setup
