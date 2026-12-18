package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPinkPalette(t *testing.T) {
	th, ok := themeByName("pink")
	if !ok {
		t.Fatal("pink theme missing")
	}
	view, err := buildThemeView(th)
	if err != nil {
		t.Fatal(err)
	}
	if view.Name != "kdcat-pink" {
		t.Fatalf("name = %q", view.Name)
	}
	if got := view.Colors["accent"].Hex; got != "F285AA" {
		t.Fatalf("accent = %q", got)
	}
	if got := view.Whiskers["selection_bg"]; got != "#8C4D63" {
		t.Fatalf("selection_bg = %q", got)
	}
	if got := view.Whiskers["selection_bg_disabled"]; got != "#613544" {
		t.Fatalf("selection_bg_disabled = %q", got)
	}
}

func TestColorMath(t *testing.T) {
	c, err := parseHex("#F285AA")
	if err != nil {
		t.Fatal(err)
	}
	if got := c.Hex(); got != "#F285AA" {
		t.Fatalf("round trip = %q", got)
	}
	if got := newHSV(340, 45, 95).Hex(); got != "#F285AA" {
		t.Fatalf("hsv = %q", got)
	}
	if got := Mix(c, Color{A: 1}, 0.58).Hex(); got != "#8C4D63" {
		t.Fatalf("mix = %q", got)
	}
}

func TestRenderTheme(t *testing.T) {
	root := t.TempDir()
	if err := renderTheme("pink", root, "Test-Icons"); err != nil {
		t.Fatal(err)
	}

	for _, rel := range []string{
		"kdeglobals",
		"Trolltech.conf",
		"nix/kerzeld-colors.nix",
		"zed/kdcat.json",
		"zed/kdcat-glassy.json",
		"kvantum/libadwaita-kdcat/libadwaita-kdcat.kvconfig",
		"kvantum/libadwaita-kdcat/libadwaita-kdcat.svg",
		"gtk/gtk-3.0/gtk.css",
		"gtk/gtk-4.0/gtk.css",
		"niri/niri-theme.kdl",
	} {
		if _, err := os.Stat(filepath.Join(root, "pink", rel)); err != nil {
			t.Errorf("%s: %v", rel, err)
		}
	}

	kdeglobals, err := os.ReadFile(filepath.Join(root, "pink", "kdeglobals"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(kdeglobals), "Theme=Test-Icons") {
		t.Error("kdeglobals does not contain the icon theme")
	}

	palette, err := os.ReadFile(filepath.Join(root, "pink", "nix/kerzeld-colors.nix"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(palette), "kdcat-pink") {
		t.Error("palette does not contain the kdcat theme name")
	}

	err = filepath.WalkDir(filepath.Join(root, "pink"), func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, token := range []string{"{{colors.", "{{whiskers.", "{{name}}", "{{iconTheme}}", "{{opacity.", "<%colors."} {
			if strings.Contains(string(data), token) {
				t.Errorf("%s contains unreplaced token %q", path, token)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestRenderDeterministic(t *testing.T) {
	a, b := t.TempDir(), t.TempDir()
	if err := renderTheme("green", a, "Test-Icons"); err != nil {
		t.Fatal(err)
	}
	if err := renderTheme("green", b, "Test-Icons"); err != nil {
		t.Fatal(err)
	}

	files := map[string][]byte{}
	err := filepath.WalkDir(filepath.Join(a, "green"), func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(filepath.Join(a, "green"), path)
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		files[rel] = data
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	err = filepath.WalkDir(filepath.Join(b, "green"), func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(filepath.Join(b, "green"), path)
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		expected, ok := files[rel]
		if !ok {
			t.Fatalf("unexpected file %s", rel)
		}
		if string(data) != string(expected) {
			t.Fatalf("%s differs between runs", rel)
		}
		delete(files, rel)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for rel := range files {
		t.Fatalf("missing file %s in second run", rel)
	}
}
