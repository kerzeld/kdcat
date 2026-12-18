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
			L := view.Colors[name].Color.OKLCH().L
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
			} else if math.Abs(d-step) > 0.004 {
				t.Fatalf("%s: uneven lightness step at %s: %f vs %f", th.Name, name, d, step)
			}
			prev = L
		}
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
	for _, want := range []string{"kdcat-pink", "crust", "#2A2526", "#F2DAE1", "</svg>"} {
		if !strings.Contains(svg, want) {
			t.Errorf("sample.svg does not contain %q", want)
		}
	}
}
