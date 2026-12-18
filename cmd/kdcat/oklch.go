package main

import "math"

// oklch is the polar form of OKLab: perceptual lightness (0..1), chroma and
// hue (degrees). Unlike HSL/HSV its lightness steps are perceptually even.
type oklch struct {
	L, C, H float64
}

func linearize(v float64) float64 {
	if v <= 0.04045 {
		return v / 12.92
	}
	return math.Pow((v+0.055)/1.055, 2.4)
}

func delinearize(v float64) float64 {
	if v <= 0.0031308 {
		return 12.92 * v
	}
	return 1.055*math.Pow(v, 1.0/2.4) - 0.055
}

// OKLCH converts the sRGB color to OKLab's cylindrical form.
func (c Color) OKLCH() oklch {
	r, g, b := linearize(c.R/255), linearize(c.G/255), linearize(c.B/255)

	l := 0.4122214708*r + 0.5363325363*g + 0.0514459929*b
	m := 0.2119034982*r + 0.6806995451*g + 0.1073969566*b
	s := 0.0883024619*r + 0.2817188376*g + 0.6299787005*b
	l_, m_, s_ := math.Cbrt(l), math.Cbrt(m), math.Cbrt(s)

	L := 0.2104542553*l_ + 0.7936177850*m_ - 0.0040720468*s_
	a := 1.9779984951*l_ - 2.4285922050*m_ + 0.4505937099*s_
	bb := 0.0259040371*l_ + 0.7827717662*m_ - 0.8086757660*s_

	h := math.Atan2(bb, a) * 180 / math.Pi
	if h < 0 {
		h += 360
	}
	return oklch{L: L, C: math.Hypot(a, bb), H: h}
}

// newOKLCH converts an OKLCH triplet back to sRGB, clipping out-of-gamut
// channels to the displayable range.
func newOKLCH(L, C, H float64) Color {
	r, g, b := oklchToLinear(L, C, H)
	to8 := func(v float64) float64 {
		v = delinearize(math.Max(0, math.Min(1, v))) * 255
		return math.Max(0, math.Min(255, v))
	}
	return Color{R: to8(r), G: to8(g), B: to8(b), A: 1}
}

// oklchToLinear returns linear sRGB channels, possibly outside 0..1.
func oklchToLinear(L, C, H float64) (float64, float64, float64) {
	a := C * math.Cos(H*math.Pi/180)
	b := C * math.Sin(H*math.Pi/180)

	l_ := L + 0.3963377774*a + 0.2158037573*b
	m_ := L - 0.1055613458*a - 0.0638541728*b
	s_ := L - 0.0894841775*a - 1.2914855480*b
	l, m, s := l_*l_*l_, m_*m_*m_, s_*s_*s_

	return 4.0767416621*l - 3.3077115913*m + 0.2309699292*s,
		-1.2684380046*l + 2.6097574011*m - 0.3413193965*s,
		-0.0041960863*l - 0.7034186147*m + 1.7076147010*s
}

func inGamut(L, C, H float64) bool {
	r, g, b := oklchToLinear(L, C, H)
	const eps = 1e-7
	for _, v := range [3]float64{r, g, b} {
		if v < -eps || v > 1+eps {
			return false
		}
	}
	return true
}

// maxChroma returns the largest in-gamut chroma for a lightness and hue.
func maxChroma(L, H float64) float64 {
	lo, hi := 0.0, 0.5
	for i := 0; i < 32; i++ {
		mid := (lo + hi) / 2
		if inGamut(L, mid, H) {
			lo = mid
		} else {
			hi = mid
		}
	}
	return lo
}
