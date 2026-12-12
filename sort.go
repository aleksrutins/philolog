package philolog

import (
	"maps"
	"slices"
)

func cmpBig(a, b uint64) int {
	if a > b {
		return -1
	} else {
		return 1
	}
}

func SortedLanguages(langs map[string]*LanguageStats) []string {
	sorted := slices.Collect(maps.Keys(langs))
	slices.SortFunc(sorted, func(a, b string) int { return cmpBig(langs[a].Bytes, langs[b].Bytes) })

	return sorted
}
