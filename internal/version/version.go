// Package version manages version naming of app
package version

import (
	"runtime/debug"
	"strings"
)

const (
	defaultVersion = "dev"
	develVersion   = "(devel)"
)

// Resolve returns the version to report, preferring an explicit build version.
func Resolve(buildVersion string) string {
	moduleVersion := ""
	if info, ok := debug.ReadBuildInfo(); ok {
		moduleVersion = info.Main.Version
	}

	return resolve(buildVersion, moduleVersion)
}

func resolve(buildVersion, moduleVersion string) string {
	if buildVersion != "" {
		return normalize(buildVersion)
	}

	return normalize(moduleVersion)
}

func normalize(v string) string {
	if v == "" || v == develVersion {
		return defaultVersion
	}

	return strings.TrimPrefix(v, "v")
}
