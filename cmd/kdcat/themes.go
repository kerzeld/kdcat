package main

type theme struct {
	Name          string
	Accent        string
	BaseChroma    float64
	SurfaceChroma float64
	OverlayChroma float64
	SubtextChroma float64
	TextChroma    float64
}

var neutralSteps = []string{
	"crust", "mantle", "base", "surface0", "surface1", "surface2",
	"overlay0", "overlay1", "overlay2", "subtext0", "subtext1", "text",
}

const (
	neutralLo = 0.28
	neutralHi = 0.90
)

// Every Catppuccin accent name can be the active accent. Each keeps its accent.H
// but uses one shared OKLCH lightness.
var accentOrder = []string{
	"red", "maroon", "flamingo", "rosewater", "peach", "yellow", "green",
	"teal", "sky", "sapphire", "blue", "lavender", "mauve", "pink",
}

func buildAccents() map[string]string {
	accents := make(map[string]string, len(accentOrder))
	for _, name := range accentOrder {
		a := baseColors[name]
		accents[name] = newNOKLCH(a.L, a.C, a.H).Hex()
	}
	return accents
}

func neutralChroma(t theme, step string) float64 {
	switch step {
	case "crust", "mantle", "base":
		return t.BaseChroma
	case "surface0", "surface1", "surface2":
		return t.SurfaceChroma
	case "overlay0", "overlay1", "overlay2":
		return t.OverlayChroma
	case "subtext0", "subtext1":
		return t.SubtextChroma
	default:
		return t.TextChroma
	}
}

// neutralRamp spreads the neutral shades evenly across OKLCH lightness, with
// per-group normalized chroma and the active accent hue.
func neutralRamp(accent noklch, t theme) map[string]string {
	ramp := make(map[string]string, len(neutralSteps))
	n := float64(len(neutralSteps) - 1)
	for i, name := range neutralSteps {
		L := neutralLo + (neutralHi-neutralLo)*float64(i)/n
		ramp[name] = newNOKLCH(L, neutralChroma(t, name), accent.H).Hex()
	}
	return ramp
}

func themeByName(name string) (theme, bool) {
	for _, t := range themes {
		if t.Name == name {
			return t, true
		}
	}
	return theme{}, false
}

func themeNames() []string {
	names := make([]string, len(themes))
	for i, t := range themes {
		names[i] = t.Name
	}
	return names
}
