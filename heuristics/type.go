package heuristics

import (
	"farthergate.com/philolog/heuristics/c"
	"github.com/msuozzo/go-git2"
)

func CheckType(f *git2.File, t string) string {
	return c.CheckHeuristics(f, t)
}
