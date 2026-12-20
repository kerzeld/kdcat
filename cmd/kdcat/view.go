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
	Name     string
	Accent   string
	Colors   map[string]colorValue
	Whiskers map[string]string
	Opacity  string
	OpacityN string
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
	colors := make(map[string]string, len(baseColors))
	for k, v := range baseColors {
		colors[k] = newNOKLCH(v.L, v.C, v.H).Hex()
	}

	accents := buildAccents()
	for name, hex := range accents {
		colors[name] = hex
	}
	accentHex, ok := accents[t.Accent]
	if !ok {
		return themeView{}, fmt.Errorf("unknown accent %q", t.Accent)
	}
	accentColor, err := parseHex(accentHex)
	if err != nil {
		return themeView{}, err
	}
	for key, hex := range neutralRamp(accentColor.NOKLCH(), t) {
		colors[key] = hex
	}

	view := themeView{
		Name:     "kdcat-" + t.Name,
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
