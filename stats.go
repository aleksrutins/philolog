package philolog

import "image/color"

type LanguageStats struct {
	Bytes   uint64     `json:"bytes"`
	Percent uint8      `json:"percent"`
	Color   color.RGBA `json:"color"`
}
