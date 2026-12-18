package main

type hsv struct {
	H, S, V float64
}

// hsvPatch leaves nil fields at the base value, matching the TypeScript
// object spread over `{...base, ...overrides[key]}`.
type hsvPatch struct {
	H, S, V *float64
}

type hsvOverride struct {
	Base      hsv
	Overrides map[string]hsvPatch
}

type theme struct {
	Name      string
	Accent    string
	Overrides []hsvOverride
}

func f(v float64) *float64 { return &v }

func baseHSVOverrides() map[string]hsvPatch {
	return map[string]hsvPatch{
		"text":     {S: f(10), V: f(95)},
		"subtext1": {S: f(10), V: f(90)},
		"subtext0": {S: f(10), V: f(85)},
		"overlay2": {S: f(10), V: f(70)},
		"overlay1": {S: f(10), V: f(65)},
		"overlay0": {S: f(10), V: f(60)},
		"surface2": {S: f(10), V: f(50)},
		"surface1": {S: f(10), V: f(45)},
		"surface0": {S: f(10), V: f(40)},
		"base":     {S: f(10), V: f(22)},
		"mantle":   {S: f(10), V: f(19)},
		"crust":    {S: f(10), V: f(16)},
	}
}

func themeOverrides(accent string, base hsv) []hsvOverride {
	overrides := baseHSVOverrides()
	overrides[accent] = hsvPatch{}
	return []hsvOverride{{Base: base, Overrides: overrides}}
}

var themes = []theme{
	{Name: "pink", Accent: "pink", Overrides: themeOverrides("pink", hsv{H: 340, S: 45, V: 95})},
	{Name: "yellow", Accent: "yellow", Overrides: themeOverrides("yellow", hsv{H: 50, S: 45, V: 90})},
	{Name: "orange", Accent: "peach", Overrides: themeOverrides("peach", hsv{H: 13, S: 45, V: 95})},
	{Name: "lemon", Accent: "green", Overrides: themeOverrides("green", hsv{H: 70, S: 50, V: 95})},
	{Name: "red", Accent: "red", Overrides: themeOverrides("red", hsv{H: 0, S: 45, V: 95})},
	{Name: "green", Accent: "green", Overrides: themeOverrides("green", hsv{H: 120, S: 45, V: 95})},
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
