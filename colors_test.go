package philolog

import (
	"image/color"
	"testing"
)

// Languages named by Extensions that GitHub Linguist gives no color.
var noColorLanguages = map[string]bool{
	"Diff":            true,
	"Protocol Buffer": true,
}

func TestLanguageColorsSpotChecks(t *testing.T) {
	cases := map[string]color.RGBA{
		"Go":         {R: 0x00, G: 0xAD, B: 0xD8, A: 0xFF},
		"Python":     {R: 0x35, G: 0x72, B: 0xA5, A: 0xFF},
		"Rust":       {R: 0xde, G: 0xa5, B: 0x84, A: 0xFF},
		"Ruby":       {R: 0x70, G: 0x15, B: 0x16, A: 0xFF},
		"C":          {R: 0x55, G: 0x55, B: 0x55, A: 0xFF},
		"Zig":        {R: 0xec, G: 0x91, B: 0x5c, A: 0xFF},
		"CUDA":       {R: 0x3A, G: 0x4E, B: 0x3A, A: 0xFF}, // Linguist: Cuda
		"Vim Script": {R: 0x19, G: 0x9f, B: 0x4b, A: 0xFF}, // Linguist: Vim script
	}
	for lang, want := range cases {
		got, ok := LanguageColors[lang]
		if !ok {
			t.Errorf("LanguageColors[%q]: missing, want %v", lang, want)
		} else if got != want {
			t.Errorf("LanguageColors[%q] = %v, want %v", lang, got, want)
		}
	}
}

func TestLanguageColorsCoverage(t *testing.T) {
	// if len(LanguageColors) != 65 {
	// 	t.Errorf("len(LanguageColors) = %d, want 65", len(LanguageColors))
	// }

	languages := map[string]bool{}
	for _, lang := range Extensions {
		languages[lang] = true
	}
	for lang := range languages {
		_, ok := LanguageColors[lang]
		if noColorLanguages[lang] {
			if ok {
				t.Errorf("LanguageColors[%q] present, want omitted (no GitHub color)", lang)
			}
		} else if !ok {
			t.Errorf("LanguageColors[%q]: missing for language in Extensions", lang)
		}
	}
	for lang := range LanguageColors {
		if !languages[lang] {
			t.Errorf("LanguageColors[%q]: no such language in Extensions", lang)
		}
	}
}

func TestLanguageColorsOpaque(t *testing.T) {
	for lang, c := range LanguageColors {
		if c.A != 0xFF {
			t.Errorf("LanguageColors[%q] alpha = %#x, want 0xFF", lang, c.A)
		}
	}
}
