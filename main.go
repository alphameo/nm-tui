package main

import (
	run "github.com/alphameo/nm-tui/internal"
	ver "github.com/alphameo/nm-tui/internal/version"
)

// version is overridden at build time with -ldflags "-X main.version=...".
var version string

func main() {
	run.Run(ver.Resolve(version))
}
