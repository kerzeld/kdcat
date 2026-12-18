package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Color is an sRGB color with float channels (0..255) and alpha (0..1).
// It is intentionally small: the templates only need parsing, OKLCH
// conversion, mixing, and the hex/hexa/rgb renderings used by the old
// TypeScript pipeline.
type Color struct {
	R, G, B float64
	A       float64
}

func clamp(v, lo, hi float64) float64 {
	return math.Max(lo, math.Min(hi, v))
}

func round(v float64) int {
	return int(math.Round(v))
}

func parseHex(s string) (Color, error) {
	h := strings.TrimPrefix(strings.TrimSpace(s), "#")
	if len(h) == 3 {
		h = string([]byte{h[0], h[0], h[1], h[1], h[2], h[2]})
	}
	if len(h) != 6 && len(h) != 8 {
		return Color{}, fmt.Errorf("invalid hex color %q", s)
	}
	parse := func(i int) (float64, error) {
		v, err := strconv.ParseUint(h[i:i+2], 16, 8)
		return float64(v), err
	}
	r, err := parse(0)
	if err != nil {
		return Color{}, err
	}
	g, err := parse(2)
	if err != nil {
		return Color{}, err
	}
	b, err := parse(4)
	if err != nil {
		return Color{}, err
	}
	a := 1.0
	if len(h) == 8 {
		v, err := parse(6)
		if err != nil {
			return Color{}, err
		}
		a = v / 255
	}
	return Color{R: r, G: g, B: b, A: a}, nil
}

func (c Color) Hex() string {
	return fmt.Sprintf("#%02X%02X%02X", round(c.R), round(c.G), round(c.B))
}

func (c Color) Hexa() string {
	return fmt.Sprintf("#%02X%02X%02X%02X", round(c.R), round(c.G), round(c.B), round(c.A*255))
}

func (c Color) RGBString() string {
	return fmt.Sprintf("%d, %d, %d", round(c.R), round(c.G), round(c.B))
}

func (c Color) RGBFunc() string {
	return fmt.Sprintf("rgb(%d, %d, %d)", round(c.R), round(c.G), round(c.B))
}

func (c Color) WithAlpha(a float64) Color {
	c.A = clamp(a, 0, 1)
	return c
}

func (c Color) Alpha() float64 {
	return c.A
}

func (c Color) Red() float64   { return c.R }
func (c Color) Green() float64 { return c.G }
func (c Color) Blue() float64  { return c.B }

// Lightness returns OKLCH lightness as a percentage (0..100).
func (c Color) Lightness() float64 {
	return c.OKLCH().L * 100
}

// WithLightness returns a copy with the OKLCH lightness replaced (0..100),
// keeping hue and clamping chroma into gamut so lightness stays exact.
func (c Color) WithLightness(l float64) Color {
	o := c.OKLCH()
	L := clamp(l, 0, 100) / 100
	out := newOKLCH(L, math.Min(o.C, maxChroma(L, o.H)), o.H)
	out.A = c.A
	return out
}

// WithSaturationL returns a copy with chroma set to a percentage of the
// largest in-gamut chroma for its lightness and hue (0..100).
func (c Color) WithSaturationL(s float64) Color {
	o := c.OKLCH()
	out := newOKLCH(o.L, clamp(s, 0, 100)/100*maxChroma(o.L, o.H), o.H)
	out.A = c.A
	return out
}

// Mix blends fg over bg with fg weight `weight` (0..1), matching the `color`
// package's mix() as used by the old computed view.
func Mix(fg, bg Color, weight float64) Color {
	return colorMix(bg, fg, 1-weight)
}

func colorMix(c1, c2 Color, p float64) Color {
	w := 2*p - 1
	a := c1.A - c2.A

	var w1 float64
	if w*a == -1 {
		w1 = w
	} else {
		w1 = (w + a) / (1 + w*a)
	}
	w1 = (w1 + 1) / 2
	w2 := 1 - w1

	return Color{
		R: w1*c1.R + w2*c2.R,
		G: w1*c1.G + w2*c2.G,
		B: w1*c1.B + w2*c2.B,
		A: c1.A*p + c2.A*(1-p),
	}
}
