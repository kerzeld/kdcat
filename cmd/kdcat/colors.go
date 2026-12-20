package main

// Catppuccin Latte accent colors in normalized OKLCH, sorted by hue and
// hand-adjusted. Chroma is expressed as a percentage of each color's maximum
// in-gamut chroma. The neutral shades (crust … text) are generated from the
// active accent in themes.go.
var baseColors = map[string]noklch{
	"red":       {L: 0.70, C: 88, H: 19.809},
	"maroon":    {L: 0.755, C: 78.46, H: 20.272},
	"flamingo":  {L: 0.816, C: 61.90, H: 22.867},
	"rosewater": {L: 0.844, C: 70.05, H: 37.097},
	"peach":     {L: 0.822, C: 98.80, H: 42.429},
	"yellow":    {L: 0.85, C: 92.95, H: 67.777},
	"green":     {L: 0.794, C: 76.14, H: 136.445},
	"teal":      {L: 0.774, C: 95.73, H: 180.105},
	"sapphire":  {L: 0.797, C: 94.41, H: 212.889},
	"sky":       {L: 0.812, C: 99.69, H: 235.382},
	"blue":      {L: 0.71, C: 92.95, H: 262.087},
	"lavender":  {L: 0.794, C: 98.10, H: 273.135},
	"mauve":     {L: 0.708, C: 88.22, H: 297.016},
	"pink":      {L: 0.73, C: 75, H: 355},
}
