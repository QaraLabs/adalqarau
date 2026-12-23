// Package version provides build version information.
// Variables are set via ldflags during build.
package version

const _shortCommitLen = 7

// Build information set via ldflags.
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
	return Version + "-" + ShortCommit()
}

// ShortCommit returns the abbreviated commit hash.
func ShortCommit() string {
	return Commit[:min(len(Commit), _shortCommitLen)]
}
