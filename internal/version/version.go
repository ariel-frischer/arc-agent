// Package version holds arc-agent version information.
// Separate package to avoid import cycles.
package version

import (
	"runtime/debug"
	"strings"
)

var (
	// Set via ldflags during build
	Version   = "dev"
	Commit    = "unknown"
	BuildDate = "unknown"
)

func DisplayVersion() string {
	return displayVersion(Version, buildInfoModuleVersion())
}

func IsDevBuild() bool {
	return Version == "dev"
}

func buildInfoModuleVersion() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}
	version := info.Main.Version
	if version == "" || version == "(devel)" || strings.HasPrefix(version, "v0.0.0-") {
		return ""
	}
	return version
}

func displayVersion(rawVersion string, moduleVersion string) string {
	if rawVersion != "" && rawVersion != "dev" {
		return rawVersion
	}
	if moduleVersion != "" {
		return moduleVersion
	}
	return rawVersion
}
