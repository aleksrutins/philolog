package heuristics

import (
	"farthergate.com/philolog/heuristics/cpp"
	"github.com/msuozzo/go-git2"
)

func CheckType(f *git2.File, t string) string {
	return cpp.CheckHeuristics(f, t)
}
