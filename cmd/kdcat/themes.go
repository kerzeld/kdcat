package main

type theme struct {
	Name   string
	Accent string
	Base   oklch
}

var neutralSteps = []string{
	"crust", "mantle", "base", "surface0", "surface1", "surface2",
	"overlay0", "overlay1", "overlay2", "subtext0", "subtext1", "text",
}

const (
	neutralLo     = 0.2692
	neutralHi     = 0.9102
	neutralChroma = 0.2255
)

// neutralRamp spreads the neutral shades evenly across OKLCH lightness. The
// tint follows the theme base hue, with chroma scaled to a low fraction of it.
func neutralRamp(base oklch) map[string]string {
	ramp := make(map[string]string, len(neutralSteps))
	n := float64(len(neutralSteps) - 1)
	for i, name := range neutralSteps {
		L := neutralLo + (neutralHi-neutralLo)*float64(i)/n
		ramp[name] = newOKLCH(L, neutralChroma*base.C*L, base.H).Hex()
	}
	return ramp
}

var themes = []theme{
	{Name: "pink", Accent: "pink", Base: oklch{L: 0.745739, C: 0.138435, H: 359.3424}},
	{Name: "yellow", Accent: "yellow", Base: oklch{L: 0.866297, C: 0.108651, H: 97.8177}},
	{Name: "orange", Accent: "peach", Base: oklch{L: 0.775487, C: 0.107927, H: 36.5016}},
	{Name: "lemon", Accent: "green", Base: oklch{L: 0.921687, C: 0.147919, H: 117.1589}},
	{Name: "red", Accent: "red", Base: oklch{L: 0.736046, C: 0.133522, H: 20.8101}},
	{Name: "green", Accent: "green", Base: oklch{L: 0.870605, C: 0.177752, H: 143.8608}},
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
