package cpp

import (
	"strings"

	"github.com/msuozzo/go-git2"
)

func CheckHeuristics(f *git2.File, likelyType string) string {
	if !(likelyType == "C" && strings.HasSuffix(f.Name, ".h")) || likelyType == "C++" {
		return likelyType
	}
	if isSecretlyCpp(f) {
		return "C++"
	}
	return likelyType
}
