package common

// These are set at build time with -ldflags (see .goreleaser.yml); the values here are the defaults
// for a plain `go build`.
var (
	// NAME of the application.
	NAME = "go-project-template"
	// SUMMARY of the version, shown by --version.
	SUMMARY = "v0.0.0-dev"
	// BRANCH the binary was built from.
	BRANCH = "dev"
	// VERSION of the release.
	VERSION = "v0.0.0-dev"
	// COMMIT the binary was built from.
	COMMIT = "dirty"
)

// AppVersion holds the build information.
var AppVersion = AppVersionInfo{
	Name:    NAME,
	Version: VERSION,
	Branch:  BRANCH,
	Summary: SUMMARY,
	Commit:  COMMIT,
}

// AppVersionInfo describes the build.
type AppVersionInfo struct {
	Name    string
	Version string
	Branch  string
	Summary string
	Commit  string
}
