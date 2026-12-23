package c

import (
	"strings"

	"github.com/msuozzo/go-git2"
)

func CheckHeuristics(f *git2.File, likelyType string) string {
	if !(likelyType == "C" && strings.HasSuffix(f.Name, ".h")) || likelyType == "C++" || likelyType == "Objective-C" || likelyType == "Objective-C++" {
		return likelyType
	}
	return getHeaderType(f, likelyType)
}
