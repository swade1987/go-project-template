#!/usr/bin/env bash
# Fails when two copies of a pinned version disagree. Dependabot bumps each copy on its own (the
# Dockerfile's golang image, the pre-commit golangci-lint hook) but cannot move the copy it does not
# manage (go.mod's go directive, the golangci-lint version CI installs), so a Dependabot pull
# request that changes one copy fails here until the other is bumped in the same pull request.
set -euo pipefail

status=0

check() {
	local what=$1 want=$2 got=$3 where=$4
	if [[ "$want" != "$got" ]]; then
		echo "::error::${what}: ${where} has ${got}, expected ${want}"
		status=1
	else
		echo "ok: ${what} ${want}"
	fi
}

go_version=$(sed -n 's/^go //p' go.mod)
docker_go=$(sed -n 's/^FROM .*golang:\([0-9.]*\)@.*/\1/p' Dockerfile)
check "Go version" "$go_version" "$docker_go" "Dockerfile (golang image)"

ci_lint=$(sed -n 's/^ *version: \(v2[0-9.]*\)$/\1/p' .github/workflows/ci.yml | head -n1)
hook_lint=$(sed -n '/golangci\/golangci-lint$/{n;s/.*# \(v[0-9.]*\)$/\1/p;}' .pre-commit-config.yaml)
check "golangci-lint version" "$ci_lint" "$hook_lint" ".pre-commit-config.yaml"

exit "$status"
