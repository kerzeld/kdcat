package main

import (
	"bytes"
	"io/fs"
	"math"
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
	if got := view.Colors["accent"].Hex; got != "EF9ABB" {
		t.Fatalf("accent = %q", got)
	}
	if got := view.Whiskers["selection_bg"]; got != "#8B596C" {
		t.Fatalf("selection_bg = %q", got)
	}
	if got := view.Whiskers["selection_bg_disabled"]; got != "#603E4B" {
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
	if got := newNOKLCH(0.745739, 81.88, 359.3424).Hex(); got != "#F285AA" {
		t.Fatalf("noklch = %q", got)
	}
	if got := Mix(c, Color{A: 1}, 0.58).Hex(); got != "#8C4D63" {
		t.Fatalf("mix = %q", got)
	}
}

func TestNOKLCH(t *testing.T) {
	for _, tc := range []struct {
		hex string
		c   float64
	}{
		{"#FF0000", 100},
		{"#00FF00", 100},
		{"#0000FF", 100},
		{"#FFFFFF", 0},
		{"#000000", 0},
		{"#808080", 0},
	} {
		c, err := parseHex(tc.hex)
		if err != nil {
			t.Fatal(err)
		}
		o := c.NOKLCH()
		if math.Abs(o.C-tc.c) > 0.01 {
			t.Errorf("%s: C = %.2f%%, want %.2f%%", tc.hex, o.C, tc.c)
		}
		if got := newNOKLCH(o.L, o.C, o.H).Hex(); got != tc.hex {
			t.Errorf("%s: round trip = %s", tc.hex, got)
		}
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

func TestRenderPreservesManualArtifacts(t *testing.T) {
	root := t.TempDir()
	if err := renderTheme("pink", root, "Test-Icons"); err != nil {
		t.Fatal(err)
	}
	for rel, content := range map[string]string{
		"firefox/colors-link.txt": "link",
		"firefox/manifest.json":   "{}",
		"userStyles.json":         "[]",
	} {
		path := filepath.Join(root, "pink", rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := renderTheme("pink", root, "Test-Icons"); err != nil {
		t.Fatal(err)
	}
	for rel, want := range map[string]string{
		"firefox/colors-link.txt": "link",
		"firefox/manifest.json":   "{}",
		"userStyles.json":         "[]",
	} {
		got, err := os.ReadFile(filepath.Join(root, "pink", rel))
		if err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		if string(got) != want {
			t.Fatalf("%s = %q", rel, got)
		}
	}
}

func TestFirefoxMsgpack(t *testing.T) {
	th, _ := themeByName("pink")
	view, err := buildThemeView(th)
	if err != nil {
		t.Fatal(err)
	}
	data := firefoxMsgpack(view)
	if len(data) == 0 || data[0] != 0x82 {
		t.Fatalf("unexpected map header: %x", data[:1])
	}
	for _, want := range [][]byte{[]byte("name"), []byte("colors"), []byte("kdcat-pink")} {
		if !bytes.Contains(data, want) {
			t.Fatalf("payload missing %q", want)
		}
	}
	if !bytes.Equal(data, firefoxMsgpack(view)) {
		t.Fatal("msgpack output is not deterministic")
	}
}

func TestMsgpackInt(t *testing.T) {
	for _, tc := range []struct {
		value int
		want  []byte
	}{
		{0, []byte{0x00}},
		{127, []byte{0x7f}},
		{128, []byte{0xcc, 0x80}},
		{255, []byte{0xcc, 0xff}},
		{256, []byte{0xcd, 0x01, 0x00}},
	} {
		var buf bytes.Buffer
		writeMsgpackInt(&buf, tc.value)
		if !bytes.Equal(buf.Bytes(), tc.want) {
			t.Fatalf("%d = %x, want %x", tc.value, buf.Bytes(), tc.want)
		}
	}
}

func TestRenderString(t *testing.T) {
	input := "{{=<% %>=}}\n{\"hex\":\"<%colors.base.hex%>\",\"keep\":\"{{ .Name }}\"}"
	got, err := renderString(input, map[string]string{"colors.base.hex": "F285AA"})
	if err != nil {
		t.Fatal(err)
	}
	want := "{\"hex\":\"F285AA\",\"keep\":\"{{ .Name }}\"}"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if _, err := renderString("{{nope}}", map[string]string{}); err == nil {
		t.Fatal("unknown token did not fail")
	}
}

func TestUserStylesCache(t *testing.T) {
	root := t.TempDir()
	cache := filepath.Join(root, ".cache", "userstyles-import.json")
	if err := os.MkdirAll(filepath.Dir(cache), 0o755); err != nil {
		t.Fatal(err)
	}
	want := []byte(`[{"name":"cached"}]`)
	if err := os.WriteFile(cache, want, 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := userStylesData(root, false)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}
