package philolog

import (
	"image/color"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_CONFIG_NOSYSTEM=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

// makeRepo creates a git repository in a temp dir holding the given
// files (path -> contents) in a single commit, and returns its path.
func makeRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not found in PATH")
	}
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	runGit(t, dir, "config", "user.email", "test@example.com")
	runGit(t, dir, "config", "user.name", "Test")
	runGit(t, dir, "config", "commit.gpgsign", "false")
	for name, contents := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "test")
	return dir
}

func TestGetLanguagesCountsByExtension(t *testing.T) {
	dir := makeRepo(t, map[string]string{
		"main.go":       strings.Repeat("g", 20),
		"sub/nested.go": strings.Repeat("g", 30), // Go total: 50
		"app.py":        strings.Repeat("p", 30),
		"script.PY":     strings.Repeat("p", 20),   // Python total: 50 (extension is case-insensitive)
		"notes.txt":     strings.Repeat("t", 1000), // unmapped extension: ignored
		"Makefile":      strings.Repeat("m", 500),  // no extension: ignored
		".env":          strings.Repeat("e", 100),  // dotfile: ignored
		"empty.go":      "",                        // zero bytes: contributes nothing
	})

	result, err := GetLanguages(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(result) != 2 {
		t.Fatalf("len(result) = %d, want 2 (%v)", len(result), result)
	}
	if _, ok := result[""]; ok {
		t.Error("result has empty-language entry for unmapped/extensionless files")
	}

	want := map[string]LanguageStats{
		"Go":     {Bytes: 50, Percent: 50, Color: color.RGBA{R: 0x00, G: 0xAD, B: 0xD8, A: 0xFF}},
		"Python": {Bytes: 50, Percent: 50, Color: color.RGBA{R: 0x35, G: 0x72, B: 0xA5, A: 0xFF}},
	}
	for lang, w := range want {
		got, ok := result[lang]
		if !ok {
			t.Errorf("result[%q]: missing", lang)
			continue
		}
		if *got != w {
			t.Errorf("result[%q] = %+v, want %+v", lang, *got, w)
		}
	}
}

func TestGetLanguagesAmbiguousExtensions(t *testing.T) {
	cases := []struct {
		name, file, contents, want string
	}{
		{"implementation", "Foo.m", "@implementation Foo\n@end\n", "Objective-C"},
		{"C++ implementation", "Foo.mm", "@implementation Foo\n@end\n", "Objective-C++"},
		{"header", "Foo.h", "@interface Foo : NSObject\n@end\n", "Objective-C"},
		{"header with forward declaration", "Foo.h", "@class Bar;\n@interface Foo : NSObject\n@end\n", "Objective-C"},
		{"MATLAB", "foo.m", "function y = foo(x)\ny = x;\nend\n", "MATLAB"},
		{"uppercase extension", "FOO.H", "class Foo;\n", "C++"},
		{"C++ header", "Foo.h", "class Bar;\n@interface Foo : NSObject\n@end\n", "Objective-C++"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			result, err := GetLanguages(makeRepo(t, map[string]string{c.file: c.contents}))
			if err != nil {
				t.Fatal(err)
			}
			got, ok := result[c.want]
			if !ok || len(result) != 1 {
				t.Fatalf("result = %v, want only %q", result, c.want)
			}
			if got.Color != LanguageColors[c.want] {
				t.Errorf("color = %v, want %v", got.Color, LanguageColors[c.want])
			}
		})
	}
}

func TestGetLanguagesZeroByteOnly(t *testing.T) {
	dir := makeRepo(t, map[string]string{
		"empty.go": "",
	})

	result, err := GetLanguages(dir)
	if err != nil {
		t.Fatal(err)
	}
	got, ok := result["Go"]
	if !ok {
		t.Fatalf("result[Go]: missing from %v", result)
	}
	if got.Bytes != 0 || got.Percent != 0 {
		t.Errorf("result[Go] = %+v, want zero bytes and percent", *got)
	}
}

func TestGetLanguagesNotARepo(t *testing.T) {
	result, err := GetLanguages(t.TempDir())
	if err == nil {
		t.Fatal("GetLanguages(non-repo) error = nil, want error")
	}
	if result != nil {
		t.Errorf("GetLanguages(non-repo) result = %v, want nil", result)
	}
}
