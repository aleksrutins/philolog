package cpp

import (
	"strings"

	"github.com/msuozzo/go-git2"
)

func isSecretlyCpp(f *git2.File) bool {
	c, err := f.Contents()
	if err != nil {
		return false
	}
	return strings.Contains(c, "class") || strings.Contains(c, "template") || strings.Contains(c, "::")
}
