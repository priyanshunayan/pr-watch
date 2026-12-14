# PR Watch

Get a Mac notification when checks finish on any open, non-draft PR you authored on GitHub.com. Run `gh pr-watch status` for a live list with PR links.

## macOS notifications

These screenshots show the same example PR when QA passes and after it merges.

<p align="center">
  <img src="docs/images/ready.svg" width="380" alt="PR Watch notification for octocat/hello-world#42 showing QA success and readiness to merge">
  <img src="docs/images/merged.svg" width="380" alt="PR Watch notification confirming octocat/hello-world#42 merged into main">
</p>

## Install or update

Sign in with [GitHub CLI](https://cli.github.com/) using `gh auth login`. Use a recent version with `gh api --slurp`. Paste this block in Terminal. It downloads a prebuilt binary for your Mac and installs the background agent for your account.

```sh
(
  set -e
  work=$(mktemp -d)
  trap 'rm -rf "$work"' EXIT
  case "$(uname -m)" in
    arm64) arch=arm64 ;;
    x86_64) arch=amd64 ;;
    *) exit 1 ;;
  esac
  cd "$work"
  gh release download -R priyanshunayan/pr-watch -p "pr-watch-darwin-$arch.tar.gz"
  tar -xzf "pr-watch-darwin-$arch.tar.gz"
  ./install.sh
)
```

To build from source, install Xcode Command Line Tools and Go 1.22+ and run:

```sh
gh repo clone priyanshunayan/pr-watch && cd pr-watch && ./install.sh
```

Setup sends a test banner. If it doesn't appear, allow notifications for PR Watch in System Settings → Notifications and check Focus settings. PR titles can appear on the lock screen. Use a saved GitHub CLI login available to background processes.

## Commands

| Command | Purpose |
| --- | --- |
| `gh pr-watch status` | Fetch current checks without changing notification history |
| `gh pr-watch test` | Send another test banner |
| `gh pr-watch stop` | Disable monitoring, including at login |
| `gh pr-watch start` | Resume monitoring |

## What triggers a notification?

- The first scan records existing results quietly. Future scans discover new PRs and stop tracking closed, merged or draft PRs.
- Every minute while logged in and awake, the agent checks the latest commit. All reported jobs and commit statuses must finish, including optional checks. A failure alone doesn't end the wait. PRs without checks stay quiet.
- The external `QA-Automation` commit status also gets an alert when it finishes. If everything finishes together you get one banner.
- When a tracked PR disappears from the open list, PR Watch checks it directly. A confirmed merge sends one notification with the target branch, even if auto-merge skipped the readiness alert. Closing a PR without merging or returning it to draft is silent.
- A PR that later becomes mergeable gets a readiness alert. GitHub's CLEAN and UNSTABLE states allow merging, including with optional failures. Branch policies and your permissions still apply.
- New commits and reruns can alert again. Checks registered after a scan may produce a later update. Polling can miss transitions between scans. GitHub search supports up to 1,000 matching PRs.

The watcher uses your active GitHub CLI account. It stores check IDs, results and commit references locally in `~/Library/Application Support/pr-watch/`, with diagnostics in `errors.log`. No hosted service or separate token is required.

## Remove

```sh
gh pr-watch stop
gh extension remove pr-watch
```

To remove the remaining binary and history, delete `~/Applications/PR Watch.app`, `~/.local/share/pr-watch/` and `~/Library/Application Support/pr-watch/`.

## Development

Run `go test ./...` and `go vet ./...`. On macOS, run `./package.sh` to build both macOS archives. Pushing a version tag such as `v0.1.0` runs the release workflow.
