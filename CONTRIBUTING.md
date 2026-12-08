# Contributing

Thanks for considering a contribution.

## Before you start

Open an issue for anything beyond a small fix, so we can agree on the approach before you spend
time on it.

## Commits and pull requests

- Commit messages follow [Conventional Commits](https://www.conventionalcommits.org/). CI enforces
  this (`commit-lint`).
- Pull request titles follow it too, because a squash merge takes its message from the title. CI
  checks this as well (`pr-lint`).
- Sign off every commit (`git commit -s`) to certify the
  [Developer Certificate of Origin](https://developercertificate.org/).
- Keep pull requests small and focused.

Run `make initialise` once after cloning. It installs the pre-commit hooks, which run golangci-lint,
the tests and a Conventional Commits check before anything reaches CI.

## Testing changes locally

You need Go (the version in `go.mod`), [golangci-lint](https://golangci-lint.run/),
[GoReleaser](https://goreleaser.com), [syft](https://github.com/anchore/syft) and Docker with buildx
for the targets below, and [pre-commit](https://pre-commit.com) for the hooks.

```console
make test    # go test -race
make lint    # golangci-lint
make build   # a full snapshot release into dist/, unsigned
make image   # the container image, built from source
```

## Reporting issues

Open an issue with what you expected, what happened instead, and how to reproduce it. Report
security issues privately, as described in [SECURITY.md](https://github.com/swade1987/go-project-template/blob/main/SECURITY.md).
