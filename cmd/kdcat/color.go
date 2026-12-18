package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Color is an sRGB color with float channels (0..255) and alpha (0..1).
// It is intentionally small: the templates only need parsing, HSV/HSL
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

// HSL returns hue (0..360), saturation (0..100), and lightness (0..100).
func (c Color) HSL() (float64, float64, float64) {
	r, g, b := c.R/255, c.G/255, c.B/255
	min := math.Min(r, math.Min(g, b))
	max := math.Max(r, math.Max(g, b))
	delta := max - min

	var h float64
	switch max {
	case min:
		h = 0
	case r:
		h = (g - b) / delta
	case g:
		h = 2 + (b-r)/delta
	case b:
		h = 4 + (r-g)/delta
	}
	h = math.Min(h*60, 360)
	if h < 0 {
		h += 360
	}

	l := (min + max) / 2
	var s float64
	switch {
	case max == min:
		s = 0
	case l <= 0.5:
		s = delta / (max + min)
	default:
		s = delta / (2 - max - min)
	}
	return h, s * 100, l * 100
}

func (c Color) Lightness() float64 {
	_, _, l := c.HSL()
	return l
}

func (c Color) SaturationL() float64 {
	_, s, _ := c.HSL()
	return s
}

func hslToRGB(h, s, l float64) (float64, float64, float64) {
	h /= 360
	s /= 100
	l /= 100

	if s == 0 {
		v := l * 255
		return v, v, v
	}

	t2 := l * (1 + s)
	if l >= 0.5 {
		t2 = l + s - l*s
	}
	t1 := 2*l - t2

	var rgb [3]float64
	for i := 0; i < 3; i++ {
		t3 := h + 1.0/3.0*-(float64(i)-1)
		if t3 < 0 {
			t3++
		}
		if t3 > 1 {
			t3--
		}
		switch {
		case 6*t3 < 1:
			rgb[i] = t1 + (t2-t1)*6*t3
		case 2*t3 < 1:
			rgb[i] = t2
		case 3*t3 < 2:
			rgb[i] = t1 + (t2-t1)*(2.0/3.0-t3)*6
		default:
			rgb[i] = t1
		}
	}
	return rgb[0] * 255, rgb[1] * 255, rgb[2] * 255
}

// WithLightness returns a copy with the HSL lightness replaced.
func (c Color) WithLightness(l float64) Color {
	h, s, _ := c.HSL()
	r, g, b := hslToRGB(h, s, clamp(l, 0, 100))
	return Color{R: r, G: g, B: b, A: c.A}
}

// WithSaturationL returns a copy with the HSL saturation replaced.
func (c Color) WithSaturationL(s float64) Color {
	h, _, l := c.HSL()
	r, g, b := hslToRGB(h, clamp(s, 0, 100), l)
	return Color{R: r, G: g, B: b, A: c.A}
}

func hsvToRGB(h, s, v float64) (float64, float64, float64) {
	hh := h / 60
	ss := s / 100
	vv := v / 100

	hi := int(math.Floor(hh)) % 6
	f := hh - math.Floor(hh)

	p := 255 * vv * (1 - ss)
	q := 255 * vv * (1 - ss*f)
	t := 255 * vv * (1 - ss*(1-f))
	vv *= 255

	switch hi {
	case 0:
		return vv, t, p
	case 1:
		return q, vv, p
	case 2:
		return p, vv, t
	case 3:
		return p, q, vv
	case 4:
		return t, p, vv
	default:
		return vv, p, q
	}
}

func newHSV(h, s, v float64) Color {
	r, g, b := hsvToRGB(h, s, v)
	return Color{R: r, G: g, B: b, A: 1}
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
