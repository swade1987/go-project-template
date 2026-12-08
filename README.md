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
- **A hardened pipeline**: every action pinned to a commit SHA, least-privilege tokens, no
  persisted checkout credentials, and no build cache in the jobs that publish.
- **Monthly, grouped [Dependabot](https://docs.github.com/en/code-security/dependabot) updates** for
  Go modules, actions, base images and the docs toolchain.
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

   (On Linux, use `sed -i` without the `''`.) Then check the result with `git diff`. Pay attention
   to `go.mod`, `.goreleaser.yml`, the `Dockerfile`, `.github/CODEOWNERS`, the author in `main.go`
   and the copyright holder in `LICENSE`.
3. Replace the `example` command (`pkg/commands/example` and its import in `main.go`) with your
   own commands.
4. Replace this README with your project's own. The documentation site is built from it.
5. Set up the repository on GitHub:
   - Create a personal access token (classic) with the `repo` scope (`public_repo` is enough for a
     public repository) and `write:packages`, and save it as an Actions secret named
     `SEMANTIC_RELEASER_GITHUB_TOKEN`. semantic-release pushes the release tag with it, because a
     tag pushed with the workflow's own `GITHUB_TOKEN` does not trigger other workflows, so the
     release would never build. The release workflow also uses it to push the image, and
     `ghcr.io` accepts only classic tokens.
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
the same release and keeps it as a workflow artifact, so the signing path is exercised before it is
needed.

### Verifying a release

```console
cosign verify-blob --bundle checksums.txt.sigstore.json \
  --certificate-identity-regexp '^https://github.com/swade1987/go-project-template/' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  checksums.txt
sha256sum --ignore-missing -c checksums.txt

cosign verify ghcr.io/swade1987/go-project-template:vX.Y.Z \
  --certificate-identity-regexp '^https://github.com/swade1987/go-project-template/' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
```

## Contributing

See [CONTRIBUTING.md](https://github.com/swade1987/go-project-template/blob/main/CONTRIBUTING.md).
Report security issues privately, as described in
[SECURITY.md](https://github.com/swade1987/go-project-template/blob/main/SECURITY.md).

## License

[MIT](https://github.com/swade1987/go-project-template/blob/main/LICENSE)
