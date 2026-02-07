// Package version provides build version information.
// Variables are set via ldflags during build.
package version

const shortCommitLen = 7

// Build information set via ldflags.
//
//nolint:gochecknoglobals // These variables are set via ldflags at build time.
var (
	// Version is the semantic version (from git tag).
	Version = "dev"

	// Commit is the git commit hash.
	Commit = "unknown"

	// BuildTime is the build timestamp.
	BuildTime = "unknown"
)

// Full returns the full version string including commit.
func Full() string {
	if Version == "dev" {
		return Commit
	}
	if Commit == "unknown" || Commit == "" {
		return Version
	}
	commitShort := Commit
	if len(commitShort) > shortCommitLen {
		commitShort = commitShort[:shortCommitLen]
	}
	return Version + "-" + commitShort
}
