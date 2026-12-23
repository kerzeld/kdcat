package main

// Catppuccin Latte accent colors in normalized OKLCH, sorted by hue and
// hand-adjusted. Chroma is expressed as a percentage of each color's maximum
// in-gamut chroma. The neutral shades (crust … text) are generated from the
// active accent in themes.go.
var baseColors = map[string]noklch{
	"red":       {L: 0.694, C: 89.543, H: 23.809},
	"maroon":    {L: 0.785, C: 79.46, H: 33.272},
	"flamingo":  {L: 0.786, C: 69.90, H: 15.867},
	"rosewater": {L: 0.894, C: 70.05, H: 40.097},
	"peach":     {L: 0.792, C: 86.80, H: 48.429},
	"yellow":    {L: 0.891, C: 72.95, H: 81.777},
	"green":     {L: 0.804, C: 55.14, H: 140.445},
	"teal":      {L: 0.804, C: 70.73, H: 183.105},
	"sapphire":  {L: 0.787, C: 71.41, H: 218.889},
	"sky":       {L: 0.882, C: 96.69, H: 238.382},
	"blue":      {L: 0.671, C: 78.95, H: 268.087},
	"lavender":  {L: 0.764, C: 85.10, H: 280.135},
	"mauve":     {L: 0.705, C: 80.22, H: 299.016},
	"pink":      {L: 0.750, C: 79, H: 0.453},
}
