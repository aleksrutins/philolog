package philolog

import (
	"strings"
	"testing"
)

func TestExtensionsSpotChecks(t *testing.T) {
	cases := map[string]string{
		"rb":    "Ruby",
		"py":    "Python",
		"rs":    "Rust",
		"go":    "Go",
		"js":    "JavaScript",
		"ts":    "TypeScript",
		"c":     "C",
		"h":     "C", // ambiguous .h resolves to C
		"cpp":   "C++",
		"c++":   "C++",
		"zig":   "Zig",
		"zon":   "Zig",
		"sh":    "Shell",
		"hs":    "Haskell",
		"m":     "Objective-C", // ambiguous .m defaults to Objective-C
		"mm":    "Objective-C++",
		"ml":    "OCaml",
		"proto": "Protocol Buffer",
	}
	for ext, want := range cases {
		got, ok := Extensions[ext]
		if !ok {
			t.Errorf("Extensions[%q]: missing, want %q", ext, want)
		} else if got != want {
			t.Errorf("Extensions[%q] = %q, want %q", ext, got, want)
		}
	}
}

func TestExtensionsUnmapped(t *testing.T) {
	// Unknown extensions and deliberately unmapped ones (txt) must be
	// absent. Keys never carry a leading dot.
	for _, ext := range []string{"txt", "nope-not-real", "", ".py", "PY"} {
		if lang, ok := Extensions[ext]; ok {
			t.Errorf("Extensions[%q] = %q, want unmapped", ext, lang)
		}
	}
}

func TestExtensionsKeyInvariants(t *testing.T) {
	// if len(Extensions) != 128 {
	// 	t.Errorf("len(Extensions) = %d, want 128", len(Extensions))
	// }
	for ext, lang := range Extensions {
		if ext == "" {
			t.Error("empty extension key")
		}
		if strings.HasPrefix(ext, ".") {
			t.Errorf("extension %q has a leading dot", ext)
		}
		if ext != strings.ToLower(ext) {
			t.Errorf("extension %q is not lowercase", ext)
		}
		if lang == "" {
			t.Errorf("extension %q maps to empty language", ext)
		}
	}
}
