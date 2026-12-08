# syntax=docker/dockerfile:1.29.0@sha256:572cebbc2b15e6f84c077742952674889cb63cd5e9b80abdffcbe587b6f19183

# The default target builds the binary from source, so a plain `docker build .` works without
# GoReleaser. GoReleaser builds the `goreleaser` target instead, which copies in the binary it has
# already built for each platform.

FROM --platform=$BUILDPLATFORM golang:1.27.5@sha256:ccd523e6cd65ed286bca5101102192dae1e801ee758c6a9cc4fe2555664e460c AS build
ARG TARGETOS
ARG TARGETARCH
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /out/go-project-template .

# chainguard/static publishes only `latest`; the digest pins it, and Dependabot moves the digest.
# hadolint ignore=DL3007
FROM cgr.dev/chainguard/static:latest@sha256:9616212efb30553fb3426d2ce6dc82ff0c0199b209052683a76401331b654b80 AS goreleaser
ARG TARGETPLATFORM
COPY $TARGETPLATFORM/go-project-template /usr/local/bin/go-project-template
ENTRYPOINT ["/usr/local/bin/go-project-template"]

# hadolint ignore=DL3007
FROM cgr.dev/chainguard/static:latest@sha256:9616212efb30553fb3426d2ce6dc82ff0c0199b209052683a76401331b654b80
COPY --from=build /out/go-project-template /usr/local/bin/go-project-template
ENTRYPOINT ["/usr/local/bin/go-project-template"]
