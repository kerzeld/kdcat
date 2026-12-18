package main

import (
	"fmt"
	"html"
	"os"
	"path/filepath"
	"strings"
)

var sampleRows = [][]string{
	{"crust", "mantle", "base", "surface0", "surface1", "surface2",
		"overlay0", "overlay1", "overlay2", "subtext0", "subtext1", "text"},
	{"red", "peach", "yellow", "green", "teal", "sky", "blue", "mauve", "pink"},
}

const (
	sampleSwatchW = 150
	sampleSwatchH = 120
	sampleGap     = 14
	samplePad     = 28
	sampleLabelH  = 46
	sampleRowGap  = 22
	sampleTitleH  = 54
)

func luminance(c Color) float64 {
	return 0.2126*linearize(c.R/255) + 0.7152*linearize(c.G/255) + 0.0722*linearize(c.B/255)
}

// generateSampleImage writes a labelled swatch strip for a theme as SVG.
func generateSampleImage(t theme, outRoot string) error {
	view, err := buildThemeView(t)
	if err != nil {
		return err
	}

	maxCols := 0
	for _, row := range sampleRows {
		if len(row) > maxCols {
			maxCols = len(row)
		}
	}
	width := samplePad*2 + maxCols*sampleSwatchW + (maxCols-1)*sampleGap
	height := samplePad*2 + sampleTitleH + len(sampleRows)*(sampleSwatchH+sampleLabelH) +
		(len(sampleRows)-1)*sampleRowGap

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n",
		width, height, width, height)
	fmt.Fprintf(&b, `<rect width="100%%" height="100%%" fill="#161315"/>`+"\n")
	fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="DejaVu Sans, sans-serif" font-size="18" fill="#d9c3ca">%s</text>`+"\n",
		samplePad, samplePad+18, html.EscapeString(view.Name))

	y := samplePad + sampleTitleH
	for _, row := range sampleRows {
		for i, name := range row {
			value, ok := view.Colors[name]
			if !ok {
				continue
			}
			x := samplePad + i*(sampleSwatchW+sampleGap)
			hex := "#" + value.Hex
			ink := "#ffffff"
			if luminance(value.Color) > 0.55 {
				ink = "#1b181a"
			}
			fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="%d" rx="8" fill="%s"/>`+"\n",
				x, y, sampleSwatchW, sampleSwatchH, hex)
			fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="DejaVu Sans, sans-serif" font-size="13" fill="%s">%s</text>`+"\n",
				x+10, y+sampleSwatchH-12, ink, hex)
			fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="DejaVu Sans, sans-serif" font-size="13" fill="#e8e0e3">%s</text>`+"\n",
				x+2, y+sampleSwatchH+22, html.EscapeString(name))
		}
		y += sampleSwatchH + sampleLabelH + sampleRowGap
	}
	b.WriteString("</svg>\n")

	dest := filepath.Join(outRoot, t.Name, "sample.svg")
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(dest, []byte(b.String()), 0o644); err != nil {
		return err
	}
	fmt.Printf("Wrote %s\n", dest)
	return nil
}
