package main

import (
	"fmt"
	"math"
	"strings"
)

type colorValue struct {
	Hex   string // without '#'
	RGB   string // "r, g, b"
	Color Color
}

type themeView struct {
	Name      string
	Accent    string
	Colors    map[string]colorValue
	Whiskers  map[string]string
	Opacity   string
	OpacityN  string
	IconTheme string
}

func toColorValue(hex string) (colorValue, error) {
	c, err := parseHex(hex)
	if err != nil {
		return colorValue{}, err
	}
	return colorValue{
		Hex:   strings.TrimPrefix(hex, "#"),
		RGB:   c.RGBString(),
		Color: c,
	}, nil
}

func buildThemeView(t theme) (themeView, error) {
	colors := make(map[string]string, len(mochaColors))
	for k, v := range mochaColors {
		colors[k] = v
	}

	for _, override := range t.Overrides {
		for key, patch := range override.Overrides {
			h, s, v := override.Base.H, override.Base.S, override.Base.V
			if patch.H != nil {
				h = *patch.H
			}
			if patch.S != nil {
				s = *patch.S
			}
			if patch.V != nil {
				v = *patch.V
			}
			colors[key] = newHSV(h, s, v).Hex()
		}
	}

	view := themeView{
		Name:     "catppuccin-kerzeld-" + t.Name,
		Accent:   t.Accent,
		Colors:   make(map[string]colorValue, len(colors)+1),
		Opacity:  "0.9",
		OpacityN: fmt.Sprintf("%d", int(math.Floor(255*0.9))),
	}

	for name, hex := range colors {
		value, err := toColorValue(hex)
		if err != nil {
			return themeView{}, err
		}
		view.Colors[name] = value
	}

	accent, ok := view.Colors[t.Accent]
	if !ok {
		return themeView{}, fmt.Errorf("accent %q missing from palette", t.Accent)
	}
	view.Colors["accent"] = accent
	view.Whiskers = buildComputedView(view)

	return view, nil
}
