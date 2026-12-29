package main

import (
	"cmp"
	"runtime/debug"
)

// version comes from the Git tag or commit that Go saw during the build.
func version() string {
	info, ok := debug.ReadBuildInfo()
	if !ok || info.Main.Version == "(devel)" {
		return "dev"
	}
	return cmp.Or(info.Main.Version, "dev")
}
