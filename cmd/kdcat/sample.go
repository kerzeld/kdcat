package main

import (
	"fmt"
	"html"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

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

type sampleSwatch struct {
	name string
	hex  string
}

// generateSampleImage writes a labelled swatch strip for a theme as SVG.
func generateSampleImage(t theme, outRoot string) error {
	view, err := buildThemeView(t)
	if err != nil {
		return err
	}

	var rows [][]sampleSwatch
	var neutralRow []sampleSwatch
	for _, name := range neutralSteps {
		neutralRow = append(neutralRow, sampleSwatch{name, "#" + view.Colors[name].Hex})
	}
	var accentRow []sampleSwatch
	for _, name := range accentOrder {
		accentRow = append(accentRow, sampleSwatch{name, "#" + view.Colors[name].Hex})
	}
	sort.Slice(accentRow, func(i, j int) bool {
		ci, _ := parseHex(accentRow[i].hex)
		cj, _ := parseHex(accentRow[j].hex)
		return ci.NOKLCH().H < cj.NOKLCH().H
	})
	selectionRow := []sampleSwatch{
		{"selectionForeground", view.Whiskers["selection_text"]},
		{"selectionBackground", view.Whiskers["selection_bg"]},
		{"selectionBackgroundDisabled", view.Whiskers["selection_bg_disabled"]},
	}
	rows = [][]sampleSwatch{neutralRow, accentRow, selectionRow}

	maxCols := 0
	for _, row := range rows {
		if len(row) > maxCols {
			maxCols = len(row)
		}
	}
	width := samplePad*2 + maxCols*sampleSwatchW + (maxCols-1)*sampleGap
	height := samplePad*2 + sampleTitleH + len(rows)*(sampleSwatchH+sampleLabelH) +
		(len(rows)-1)*sampleRowGap

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n",
		width, height, width, height)
	fmt.Fprintf(&b, `<rect width="100%%" height="100%%" fill="#000000"/>`+"\n")
	fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="DejaVu Sans, sans-serif" font-size="18" fill="#d9c3ca">%s</text>`+"\n",
		samplePad, samplePad+18, html.EscapeString(view.Name))

	y := samplePad + sampleTitleH
	for _, row := range rows {
		for i, sw := range row {
			c, err := parseHex(sw.hex)
			if err != nil {
				return err
			}
			x := samplePad + i*(sampleSwatchW+sampleGap)
			ink := "#ffffff"
			if luminance(c) > 0.55 {
				ink = "#1b181a"
			}
			fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="%d" rx="8" fill="%s"/>`+"\n",
				x, y, sampleSwatchW, sampleSwatchH, sw.hex)
			fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="DejaVu Sans, sans-serif" font-size="13" fill="%s">%s</text>`+"\n",
				x+10, y+sampleSwatchH-12, ink, sw.hex)
			fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="DejaVu Sans, sans-serif" font-size="13" fill="#e8e0e3">%s</text>`+"\n",
				x+2, y+sampleSwatchH+22, html.EscapeString(sw.name))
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
