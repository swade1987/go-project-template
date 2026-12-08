# Use the mkdocs-material version pinned in docs/requirements.txt, which Dependabot keeps current.
MKDOCS_IMAGE := squidfunk/mkdocs-material:$(shell sed -n 's/^mkdocs-material==//p' docs/requirements.txt)

.PHONY: help initialise test lint build image docs-build docs-serve

## help: list the targets
help:
	@sed -n 's/^## //p' $(MAKEFILE_LIST)

## initialise: install the pre-commit hooks and run them once
initialise:
	pre-commit --version || brew install pre-commit
	pre-commit install --install-hooks
	pre-commit run -a

## test: run the tests with the race detector
test:
	go test -race ./...

## lint: run golangci-lint
lint:
	golangci-lint run ./...

## build: build a snapshot release (binaries, archives, SBOMs and images) into dist/, unsigned
build:
	goreleaser release --snapshot --clean --skip=sign

## image: build the container image from source, without GoReleaser
image:
	docker build -t go-project-template:dev .

## docs-build: build the documentation site into public/
docs-build:
	cp README.md docs/index.md
	docker run --rm -v ${PWD}:/docs $(MKDOCS_IMAGE) build --strict

## docs-serve: serve the documentation site on http://localhost:8000
docs-serve:
	cp README.md docs/index.md
	docker run --rm -it -p 8000:8000 -v ${PWD}:/docs $(MKDOCS_IMAGE)
