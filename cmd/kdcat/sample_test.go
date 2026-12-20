package main

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNeutralRampEvenLightness(t *testing.T) {
	for _, th := range themes {
		view, err := buildThemeView(th)
		if err != nil {
			t.Fatal(err)
		}
		var prev float64
		var step float64
		for i, name := range neutralSteps {
			L := view.Colors[name].Color.NOKLCH().L
			if i == 0 {
				prev = L
				continue
			}
			d := L - prev
			if d <= 0 {
				t.Fatalf("%s: %s is not lighter than the previous shade", th.Name, name)
			}
			if i == 1 {
				step = d
			} else if math.Abs(d-step) > 0.006 {
				t.Fatalf("%s: uneven lightness step at %s: %f vs %f", th.Name, name, d, step)
			}
			prev = L
		}
	}
}

func TestAccentSpacing(t *testing.T) {
	th, _ := themeByName("pink")
	view, err := buildThemeView(th)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range accentOrder {
		o := view.Colors[name].Color.NOKLCH()
		hue := baseColors[name].H
		if diff := math.Abs(o.H - hue); diff > 360/2 {
			if 360-diff > 2 {
				t.Errorf("%s: hue %.1f, want %.1f", name, o.H, hue)
			}
		} else if diff > 2 {
			t.Errorf("%s: hue %.1f, want %.1f", name, o.H, hue)
		}
		if math.Abs(o.L-baseColors[name].L) > 0.01 || math.Abs(o.C-baseColors[name].C) > 1 {
			t.Errorf("%s: L %.3f C %.2f%%, want %.3f %.2f%%", name, o.L, o.C, baseColors[name].L, baseColors[name].C)
		}
	}
	if view.Colors["accent"].Hex != view.Colors[th.Accent].Hex {
		t.Errorf("accent alias is not the theme accent")
	}
}

func TestSampleImage(t *testing.T) {
	root := t.TempDir()
	th, _ := themeByName("pink")
	if err := generateSampleImage(th, root); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, "pink", "sample.svg"))
	if err != nil {
		t.Fatal(err)
	}
	svg := string(data)
	view, err := buildThemeView(th)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"kdcat-pink", "crust", "#" + view.Colors["crust"].Hex, "#" + view.Colors["text"].Hex, "</svg>"} {
		if !strings.Contains(svg, want) {
			t.Errorf("sample.svg does not contain %q", want)
		}
	}
}
