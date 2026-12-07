package theme

import "strings"

// RGB represents a 24-bit TrueColor color.
type RGB struct {
	R, G, B uint8
}

// Lerp linearly interpolates between two RGB colors for t in [0, 1].
func Lerp(a, b RGB, t float64) RGB {
	if t <= 0 {
		return a
	}
	if t >= 1 {
		return b
	}
	return RGB{
		R: uint8(float64(a.R) + (float64(b.R)-float64(a.R))*t),
		G: uint8(float64(a.G) + (float64(b.G)-float64(a.G))*t),
		B: uint8(float64(a.B) + (float64(b.B)-float64(a.B))*t),
	}
}

// Theme defines a restrained, high-craftsmanship color palette.
type Theme struct {
	ID        string
	Name      string
	Tag       string
	Bg        RGB
	Surface   RGB
	SurfaceHi RGB
	Border    RGB
	BorderHi  RGB
	Grid      RGB
	Text      RGB
	TextDim   RGB
	Muted     RGB
	Accent    RGB
	AccentDim RGB
	Accent2   RGB
	Good      RGB
	Warn      RGB
	Alert     RGB
}

var All = []Theme{
	{
		ID:        "obsidian",
		Name:      "OBSIDIAN CYAN",
		Tag:       "SLATE / ICE",
		Bg:        RGB{10, 14, 19},
		Surface:   RGB{13, 18, 25},
		SurfaceHi: RGB{21, 32, 45},
		Border:    RGB{36, 50, 66},
		BorderHi:  RGB{66, 132, 158},
		Grid:      RGB{26, 36, 48},
		Text:      RGB{214, 224, 234},
		TextDim:   RGB{126, 145, 164},
		Muted:     RGB{72, 87, 104},
		Accent:    RGB{86, 200, 232},
		AccentDim: RGB{38, 96, 118},
		Accent2:   RGB{128, 160, 224},
		Good:      RGB{76, 195, 138},
		Warn:      RGB{217, 165, 76},
		Alert:     RGB{214, 104, 104},
	},
	{
		ID:        "matrix",
		Name:      "MATRIX PHOSPHOR",
		Tag:       "PHOSPHOR / CRT",
		Bg:        RGB{7, 12, 9},
		Surface:   RGB{10, 18, 13},
		SurfaceHi: RGB{17, 34, 24},
		Border:    RGB{26, 56, 38},
		BorderHi:  RGB{46, 125, 79},
		Grid:      RGB{19, 41, 28},
		Text:      RGB{196, 232, 207},
		TextDim:   RGB{106, 156, 122},
		Muted:     RGB{58, 94, 71},
		Accent:    RGB{60, 224, 122},
		AccentDim: RGB{27, 102, 56},
		Accent2:   RGB{110, 230, 184},
		Good:      RGB{79, 232, 138},
		Warn:      RGB{200, 214, 99},
		Alert:     RGB{212, 106, 106},
	},
	{
		ID:        "frost",
		Name:      "FROST MONO",
		Tag:       "MINIMAL / STEALTH",
		Bg:        RGB{10, 11, 13},
		Surface:   RGB{14, 16, 19},
		SurfaceHi: RGB{27, 31, 38},
		Border:    RGB{44, 50, 58},
		BorderHi:  RGB{126, 138, 152},
		Grid:      RGB{30, 34, 40},
		Text:      RGB{226, 230, 236},
		TextDim:   RGB{140, 148, 160},
		Muted:     RGB{78, 84, 94},
		Accent:    RGB{212, 222, 234},
		AccentDim: RGB{96, 106, 118},
		Accent2:   RGB{148, 162, 178},
		Good:      RGB{152, 198, 174},
		Warn:      RGB{202, 180, 136},
		Alert:     RGB{196, 126, 126},
	},
	{
		ID:        "amber",
		Name:      "CARBON AMBER",
		Tag:       "INSTRUMENT / WARM",
		Bg:        RGB{14, 13, 11},
		Surface:   RGB{19, 17, 15},
		SurfaceHi: RGB{35, 30, 24},
		Border:    RGB{54, 47, 38},
		BorderHi:  RGB{148, 108, 56},
		Grid:      RGB{36, 32, 26},
		Text:      RGB{226, 219, 208},
		TextDim:   RGB{148, 138, 122},
		Muted:     RGB{88, 80, 70},
		Accent:    RGB{220, 160, 78},
		AccentDim: RGB{112, 80, 38},
		Accent2:   RGB{178, 136, 98},
		Good:      RGB{124, 178, 134},
		Warn:      RGB{218, 170, 86},
		Alert:     RGB{206, 108, 94},
	},
}

// IndexByID returns the theme index matching name/id, defaulting to 0.
func IndexByID(id string) int {
	needle := strings.ToLower(strings.TrimSpace(id))
	for i, t := range All {
		if t.ID == needle || strings.ToLower(t.Name) == needle {
			return i
		}
	}
	return 0
}
