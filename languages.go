package philolog

import (
	"strings"

	"farthergate.com/philolog/heuristics"
	git "github.com/msuozzo/go-git2"
)

func GetLanguages(dir string) (map[string]*LanguageStats, error) {
	r, err := git.PlainOpen(dir)
	if err != nil {
		return nil, err
	}

	head, err := r.Head()
	if err != nil {
		return nil, err
	}

	commit, err := r.CommitObject(head.Hash())
	if err != nil {
		return nil, err
	}

	tree, err := commit.Tree()
	if err != nil {
		return nil, err
	}

	var totalBytes uint64 = 0
	result := make(map[string]*LanguageStats)

	err = tree.Files().ForEach(func(f *git.File) error {
		if heuristics.ShouldIgnore(f.Name) {
			return nil
		}

		dot := strings.LastIndex(f.Name, ".")
		if dot < 0 {
			return nil
		}
		lang, ok := Extensions[strings.ToLower(f.Name[dot+1:])]
		if !ok {
			return nil
		}

		lang = heuristics.CheckType(f, lang)

		if _, ok := result[lang]; !ok {
			result[lang] = &LanguageStats{Color: LanguageColors[lang]}
		}

		size, err := f.Size()
		if err != nil {
			return err
		}

		totalBytes += uint64(size)
		result[lang].Bytes += uint64(size)
		return nil
	})
	if err != nil {
		return nil, err
	}

	if totalBytes > 0 {
		for _, stats := range result {
			stats.Percent = uint8((stats.Bytes * 100) / totalBytes)
		}
	}

	return result, nil
}
