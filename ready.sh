#!/usr/bin/env bash
# Shared from Baldrick Reserve (shared/go/gh-extension/ready.sh).
set -u

repo_root=$(git -C "$(dirname "$0")" rev-parse --show-toplevel) || exit 1
cd "$repo_root" || exit 1

failed=0
for check in format lint cov cc complex meta e2e version; do
    printf '\n==> gh flarebyte %s\n' "$check"
    if ! gh flarebyte "$check"; then
        printf 'Failed: gh flarebyte %s\n' "$check" >&2
        failed=1
    fi
done

printf '\n==> Checking branch\n'
branch=$(git symbolic-ref --quiet --short HEAD) || branch=
if [[ -z "$branch" || "$branch" == main ]]; then
    printf 'Switch to a feature branch before opening a PR.\n' >&2
    failed=1
fi

if [[ "$failed" == 0 ]]; then
    status=PASS
    color=$'\033[32m'
    status_fd=1
else
    status=FAIL
    color=$'\033[31m'
    status_fd=2
fi

if [[ -t "$status_fd" && -z "${NO_COLOR:-}" && -n "${TERM:-}" && "$TERM" != dumb ]]; then
    status="${color}${status}"$'\033[0m'
fi
printf '\nPR readiness %s\n' "$status" >&"$status_fd"
exit "$failed"
