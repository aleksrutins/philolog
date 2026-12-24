package c

import (
	"path"
	"strings"

	"github.com/msuozzo/go-git2"
)

// CheckHeuristics refines the language of files whose extension is ambiguous
// by looking at their contents.
func CheckHeuristics(f *git2.File, likelyType string) string {
	var detect func(string) string
	switch strings.ToLower(path.Ext(f.Name)) {
	case ".h":
		detect = headerType
	case ".m":
		detect = mType
	default:
		return likelyType
	}

	src, err := f.Contents()
	if err != nil {
		return likelyType
	}
	return detect(src)
}
