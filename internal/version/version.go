// Package version contains build-time application version information.
package version

// Values are injected by the build command using -ldflags.
// The defaults are used for local development builds.
var (
	Number      = "dev"
	ReleaseDate = "Development build"
)
