package c

import (
	"strings"

	"github.com/msuozzo/go-git2"
)

func hasCpp(f string) bool {
	return strings.Contains(f, "class") || strings.Contains(f, "template") || strings.Contains(f, "::")
}

func hasObjC(f string) bool {
	return strings.Contains(f, "@interface")
}

func getHeaderType(f *git2.File, likelyType string) string {
	if !strings.HasSuffix(f.Name, ".h") {
		return likelyType
	}

	c, err := f.Contents()
	if err != nil {
		return likelyType
	}

	cpp := hasCpp(c)
	objc := hasObjC(c)

	if cpp {
		if objc {
			return "Objective-C++"
		}
		return "C++"
	}

	if objc {
		return "Objective-C"
	}

	return likelyType
}
