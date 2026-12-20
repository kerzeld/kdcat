package main

// Catppuccin Latte accent colors in normalized OKLCH, sorted by hue and
// hand-adjusted. Chroma is expressed as a percentage of each color's maximum
// in-gamut chroma. The neutral shades (crust … text) are generated from the
// active accent in themes.go.
var baseColors = map[string]noklch{
	"red":       {L: 0.73, C: 85.543, H: 22.809},
	"maroon":    {L: 0.785, C: 72.46, H: 33.272},
	"flamingo":  {L: 0.816, C: 69.90, H: 15.867},
	"rosewater": {L: 0.894, C: 70.05, H: 40.097},
	"peach":     {L: 0.792, C: 82.80, H: 48.429},
	"yellow":    {L: 0.891, C: 72.95, H: 81.777},
	"green":     {L: 0.844, C: 50.14, H: 136.445},
	"teal":      {L: 0.824, C: 70.73, H: 180.105},
	"sapphire":  {L: 0.837, C: 73.41, H: 212.889},
	"sky":       {L: 0.862, C: 96.69, H: 235.382},
	"blue":      {L: 0.76, C: 84.95, H: 252.087},
	"lavender":  {L: 0.804, C: 85.10, H: 273.135},
	"mauve":     {L: 0.788, C: 79.22, H: 297.016},
	"pink":      {L: 0.767, C: 79, H: 355.453},
}
