# Go Project Template

[![ci](https://github.com/swade1987/go-project-template/actions/workflows/ci.yml/badge.svg)](https://github.com/swade1987/go-project-template/actions/workflows/ci.yml)
![GitHub License](https://img.shields.io/github/license/swade1987/go-project-template)
[![Go Report Card](https://goreportcard.com/badge/github.com/swade1987/go-project-template)](https://goreportcard.com/report/github.com/swade1987/go-project-template)
![GitHub Release](https://img.shields.io/github/v/release/swade1987/go-project-template?include_prereleases)

An opinionated starting point for a Go command-line project, with linting, tests, signed releases,
container images and dependency updates already wired up.

## What you get

- **A command-line scaffold** on [urfave/cli v3](https://cli.urfave.org/) and `log/slog`, with a
  global `--log-level` flag, graceful shutdown on `SIGINT` and `SIGTERM`, and an example command to
  replace.
- **CI on every pull request**: `go vet`, `go test -race`, a check that `go.mod` and `go.sum` are
  tidy, [golangci-lint](https://golangci-lint.run/) v2, [hadolint](https://github.com/hadolint/hadolint),
  and a full snapshot release, so a broken release config fails the pull request rather than the
  next tag.
- **Conventional Commits**, checked on every commit and on the pull request title, and
  [semantic-release](https://semantic-release.gitbook.io/) to version from them.
- **Releases with [GoReleaser](https://goreleaser.com)**: static binaries for Linux, macOS and
  Windows on amd64 and arm64, an SBOM for every archive, and a multi-arch container image on
  `ghcr.io`.
- **Keyless signing with [cosign](https://docs.sigstore.dev/)**: the checksums file and every image
  are signed with the GitHub Actions OIDC identity, so there are no signing keys to manage.
- **A small, non-root image**: a static binary on `cgr.dev/chainguard/static`, about 4 MB.
- **A hardened pipeline**: every action pinned to a commit SHA, semantic-release pinned too, the
  workflow's own `GITHUB_TOKEN` for publishing, no persisted checkout credentials, and no build
  cache in the jobs that publish.
- **A guard against version drift**: CI fails when the Dockerfile's Go version and `go.mod`'s, or
  the golangci-lint version in CI and in pre-commit, disagree. Dependabot can bump one copy but not
  the other, so its pull request fails until both move together.
- **Monthly, grouped [Dependabot](https://docs.github.com/en/code-security/dependabot) updates** for
  Go modules, actions, base images, pre-commit hooks and the docs toolchain. Go module and base
  image updates are `fix` commits, so they ship in a patch release.
- **A documentation site** built from this README with
  [Material for MkDocs](https://squidfunk.github.io/mkdocs-material/) and published to GitHub Pages.

### Opinionated decisions

- Code lives under `pkg/`; there is no `internal/` folder.
- Each command registers itself from its package's `init` function, and `main.go` imports the
  package for that side effect. Commands stay isolated from each other, and adding one to a binary
  is a single import.
- Global flags are defined once on the root command; urfave/cli passes them down to every
  subcommand.

## Using the template

1. Click **Use this template** on GitHub, then clone your new repository.
2. Replace the template's name and owner everywhere. From the repository root:

   ```console
   grep -rl --exclude-dir=.git -e swade1987 -e go-project-template . \
     | xargs sed -i '' -e 's|swade1987/go-project-template|<owner>/<name>|g' \
                       -e 's|go-project-template|<name>|g' -e 's|swade1987|<owner>|g'
   ```

   (On Linux, use `sed -i` without the `''`.) Then check the result with `git diff`. The command
   leaves some text that names this template or its author, which you will want to change by hand:
   the author in `main.go`, the copyright holder in `LICENSE`, the image `description` and
   `authors` labels in `.goreleaser.yml`, and `site_name` in `mkdocs.yml`. Container image names
   must be lowercase, so use a lowercase owner in `.goreleaser.yml` even if your GitHub name is
   not.
3. Replace the `example` command (`pkg/commands/example` and its import in `main.go`) with your
   own commands.
4. Replace this README with your project's own. The documentation site is built from it.
5. Set up the repository on GitHub:
   - Under **Settings → Environments**, create an environment named `release` and limit its
     deployment branches to `main` and `next`.
   - Create a fine-grained personal access token for this repository with read and write access
     to contents, issues and pull requests, and save it as a secret named
     `SEMANTIC_RELEASER_GITHUB_TOKEN` in the `release` environment, so no other branch can read
     it. Only semantic-release uses it: it pushes the release tag, and a tag pushed with the
     workflow's own `GITHUB_TOKEN` would not trigger the release workflow. The release workflow
     itself publishes with `GITHUB_TOKEN`.
   - Under **Settings → Code security**, enable **Private vulnerability reporting**, which
     `SECURITY.md` points reporters to.
   - Under **Settings → Pages**, set the source to **GitHub Actions**.
   - Protect `main` with a ruleset that requires a pull request and these status checks: `test`,
     `golangci-lint`, `hadolint`, `release-snapshot`, `commit-lint` and `pr-lint`.
6. Run `make initialise` to install the pre-commit hooks.

## Layout

```text
main.go                   root command, signal handling and exit code
pkg/common/               command registry, global flags, logging and build information
pkg/commands/example/     an example command to replace
```

## Development

```console
make test         # go test -race
make lint         # golangci-lint
make build        # a full snapshot release into dist/, unsigned
make image        # the container image, built from source with plain docker build
make docs-serve   # the documentation site on http://localhost:8000
```

Run `make` on its own to list every target.

## Releases

Merging to `main` runs semantic-release. A `feat` commit releases a new minor version, a `fix` or
`perf` commit a new patch, and a breaking change (`feat!:`, or a `BREAKING CHANGE:` footer) a new
major. Other types, such as `ci`, `build`, `docs` and `chore`, release nothing.

semantic-release pushes a `vX.Y.Z` tag and creates the GitHub release. The tag runs GoReleaser,
which attaches the archives, SBOMs, `checksums.txt` and its signature to the release, and pushes the
image to `ghcr.io` as `vX.Y.Z` and `latest`. Every push to `main` also builds and signs a snapshot of
the same release, signs `checksums.txt`, and keeps it all as a workflow artifact, so a problem with
checksum signing shows up before a release needs it. Images are built for snapshots but signed only
on a release, because they are only pushed then.

The verification commands below accept only signatures made by the release workflow on a tag.
Snapshots are signed from branches, by a different identity, so they fail them.

### Verifying a release

```console
cosign verify-blob --bundle checksums.txt.sigstore.json \
  --certificate-identity-regexp '^https://github\.com/swade1987/go-project-template/\.github/workflows/goreleaser\.yml@refs/tags/v' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  checksums.txt
sha256sum --ignore-missing -c checksums.txt

cosign verify ghcr.io/swade1987/go-project-template:vX.Y.Z \
  --certificate-identity-regexp '^https://github\.com/swade1987/go-project-template/\.github/workflows/goreleaser\.yml@refs/tags/v' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
```

## Contributing

See [CONTRIBUTING.md](https://github.com/swade1987/go-project-template/blob/main/CONTRIBUTING.md).
Report security issues privately, as described in
[SECURITY.md](https://github.com/swade1987/go-project-template/blob/main/SECURITY.md).

## License

[MIT](https://github.com/swade1987/go-project-template/blob/main/LICENSE)
