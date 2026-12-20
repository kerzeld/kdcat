package main

import (
	"math"
	"sort"
)

// noklch is the polar form of OKLab normalized so chroma is a percentage
// (0..100) of the maximum in-gamut chroma for the lightness and hue.
// Lightness is 0..1 and hue is in degrees.
type noklch struct {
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

// NOKLCH converts the sRGB color to normalized OKLCH.
func (c Color) NOKLCH() noklch {
	r, g, b := linearize(c.R/255), linearize(c.G/255), linearize(c.B/255)

	l := 0.4122214708*r + 0.5363325363*g + 0.0514459929*b
	m := 0.2119034982*r + 0.6806995451*g + 0.1073969566*b
	s := 0.0883024619*r + 0.2817188376*g + 0.6299787005*b
	l_, m_, s_ := math.Cbrt(l), math.Cbrt(m), math.Cbrt(s)

	L := 0.2104542553*l_ + 0.7936177850*m_ - 0.0040720468*s_
	a := 1.9779984951*l_ - 2.4285922050*m_ + 0.4505937099*s_
	bb := 0.0259040371*l_ + 0.7827717662*m_ - 0.8086757660*s_

	rawC := math.Hypot(a, bb)
	if rawC < 1e-6 {
		return noklch{L: L, C: 0, H: 0}
	}
	h := math.Atan2(bb, a) * 180 / math.Pi
	if h < 0 {
		h += 360
	}
	C := 0.0
	if max := maxChroma(L, h); max > 0 {
		C = math.Min(rawC/max*100, 100)
	}
	return noklch{L: L, C: C, H: h}
}

// newNOKLCH converts a normalized OKLCH triplet back to sRGB, clipping
// out-of-gamut channels to the displayable range.
func newNOKLCH(L, C, H float64) Color {
	rawC := clamp(C, 0, 100) / 100 * maxChroma(L, H)
	r, g, b := oklchToLinear(L, rawC, H)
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

func cubicRoots(c3, c2, c1, c0, lo, hi float64) []float64 {
	g := func(x float64) float64 { return ((c3*x+c2)*x+c1)*x + c0 }
	pts := []float64{lo, hi}
	a, b, c := 3*c3, 2*c2, c1
	if math.Abs(a) < 1e-15 {
		if math.Abs(b) > 1e-15 {
			if r := -c / b; r > lo && r < hi {
				pts = append(pts, r)
			}
		}
	} else if disc := b*b - 4*a*c; disc >= 0 {
		s := math.Sqrt(disc)
		for _, r := range []float64{(-b - s) / (2 * a), (-b + s) / (2 * a)} {
			if r > lo && r < hi {
				pts = append(pts, r)
			}
		}
	}
	sort.Float64s(pts)
	const tol = 1e-12
	var roots []float64
	add := func(r float64) {
		for _, e := range roots {
			if math.Abs(e-r) < 1e-9 {
				return
			}
		}
		roots = append(roots, r)
	}
	for i, p := range pts {
		if math.Abs(g(p)) <= tol {
			add(p)
		}
		if i+1 == len(pts) {
			break
		}
		q := pts[i+1]
		gp, gq := g(p), g(q)
		if gp*gq >= 0 {
			continue
		}
		for k := 0; k < 60; k++ {
			m := (p + q) / 2
			gm := g(m)
			if (gp < 0) == (gm < 0) {
				p, gp = m, gm
			} else {
				q = m
			}
		}
		add((p + q) / 2)
	}
	return roots
}

// maxChroma returns the largest in-gamut chroma for a lightness and hue.
func maxChroma(L, H float64) float64 {
	if L <= 0 || L >= 1 {
		return 0
	}
	rad := math.Pi / 180
	cos, sin := math.Cos(H*rad), math.Sin(H*rad)
	pl := 0.3963377774*cos + 0.2158037573*sin
	pm := -0.1055613458*cos - 0.0638541728*sin
	ps := -0.0894841775*cos - 1.2914855480*sin
	channels := [3][3]float64{
		{4.0767416621, -3.3077115913, 0.2309699292},
		{-1.2684380046, 2.6097574011, -0.3413193965},
		{-0.0041960863, -0.7034186147, 1.7076147010},
	}
	best := 0.0
	for _, w := range channels {
		c3 := w[0]*pl*pl*pl + w[1]*pm*pm*pm + w[2]*ps*ps*ps
		c2 := 3 * L * (w[0]*pl*pl + w[1]*pm*pm + w[2]*ps*ps)
		c1 := 3 * L * L * (w[0]*pl + w[1]*pm + w[2]*ps)
		c0 := L * L * L * (w[0] + w[1] + w[2])
		for _, target := range []float64{0, 1} {
			for _, c := range cubicRoots(c3, c2, c1, c0-target, 0, 0.5) {
				if c > best && inGamut(L, c, H) {
					best = c
				}
			}
		}
	}
	return best
}
