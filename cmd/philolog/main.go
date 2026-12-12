package main

import (
	"log"
	"maps"
	"os"
	"slices"
	"unicode/utf8"

	"farthergate.com/philolog"
	"github.com/acarl005/stripansi"
	"github.com/fatih/color"
	"github.com/rodaine/table"
)

func ColorAwareWidth(s string) int {
	return utf8.RuneCountInString(stripansi.Strip(s))
}

func CmpBig(a, b uint64) int {
	if a > b {
		return -1
	} else {
		return 1
	}
}

func main() {
	langs, err := philolog.GetLanguages(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}

	tbl := table.New("Language", "Bytes", "Percent").
		WithHeaderFormatter(color.New(color.Bold, color.Underline).SprintfFunc()).
		WithWidthFunc(ColorAwareWidth)

	sorted := slices.Collect(maps.Keys(langs))
	slices.SortFunc(sorted, func(a, b string) int { return CmpBig(langs[a].Bytes, langs[b].Bytes) })

	for _, lang := range sorted {
		stats := langs[lang]
		tbl.AddRow(color.RGB(int(stats.Color.R), int(stats.Color.G), int(stats.Color.B)).Sprint(lang), stats.Bytes, stats.Percent)
	}

	tbl.Print()
}
