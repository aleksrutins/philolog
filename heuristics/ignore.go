package heuristics

import (
	"slices"
	"strings"
)

var (
	build = []string{
		"build.yml",
		"build.json",
		"goldberg.pkl",
		".build.yml",
	}
	packageConfig = []string{
		"package.json",
		"package-lock.json",
		"pnpm-lock.yaml",
		"bun.lock",
		"bun.lockb",

		"Cargo.toml",
		"Cargo.lock",

		"lake-manifest.json",

		"Doxyfile",
		"DoxygenLayout.xml",

		"inkblot.yml",
	}
)

func ShouldIgnore(path string) bool {
	return strings.Contains(path, "vendor") ||
		strings.HasSuffix(path, "-lock.json") ||
		strings.HasPrefix(path, ".github/workflows") ||
		strings.HasPrefix(path, ".forgejo/workflows") ||
		strings.HasPrefix(path, "examples/") ||
		strings.HasPrefix(path, "docs/") ||
		slices.Contains(build, path) ||
		slices.Contains(packageConfig, path)
}
