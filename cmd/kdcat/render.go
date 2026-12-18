package main

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

//go:embed templates
var templateFS embed.FS

func tokenMap(view themeView, iconTheme string) map[string]string {
	tokens := map[string]string{
		"name":          view.Name,
		"accent":        view.Accent,
		"opacity.float": view.Opacity,
		"opacity.num":   view.OpacityN,
		"iconTheme":     iconTheme,
	}
	for name, value := range view.Colors {
		tokens["colors."+name+".hex"] = value.Hex
		tokens["colors."+name+".rgb"] = value.RGB
		tokens["colors."+name+".hexa"] = strings.TrimPrefix(value.Color.Hexa(), "#")
	}
	for name, value := range view.Whiskers {
		tokens["whiskers."+name] = value
	}
	return tokens
}

func renderString(tmpl string, tokens map[string]string) (string, error) {
	open, close := "{{", "}}"
	if strings.HasPrefix(tmpl, "{{=<% %>=}}") {
		tmpl = strings.TrimPrefix(tmpl, "{{=<% %>=}}")
		tmpl = strings.TrimPrefix(tmpl, "\r\n")
		tmpl = strings.TrimPrefix(tmpl, "\n")
		open, close = "<%", "%>"
	}

	re := regexp.MustCompile(regexp.QuoteMeta(open) + `\s*([A-Za-z0-9_.]+)\s*` + regexp.QuoteMeta(close))
	var firstErr error
	out := re.ReplaceAllStringFunc(tmpl, func(match string) string {
		key := strings.TrimSpace(match[len(open) : len(match)-len(close)])
		value, ok := tokens[key]
		if !ok {
			firstErr = fmt.Errorf("unknown template token %q", key)
			return ""
		}
		return value
	})
	if firstErr != nil {
		return "", firstErr
	}
	return out, nil
}

func renderTheme(name, outRoot, iconTheme string) error {
	t, ok := themeByName(name)
	if !ok {
		return fmt.Errorf("unknown theme %q (available: %s)", name, strings.Join(themeNames(), ", "))
	}
	view, err := buildThemeView(t)
	if err != nil {
		return err
	}
	view.IconTheme = iconTheme
	tokens := tokenMap(view, iconTheme)

	destRoot := filepath.Join(outRoot, name)
	preserved := []string{
		"firefox/colors-link.txt",
		"firefox/manifest.json",
		"userStyles.json",
	}
	saved := map[string][]byte{}
	for _, rel := range preserved {
		if data, err := os.ReadFile(filepath.Join(destRoot, rel)); err == nil {
			saved[rel] = data
		}
	}
	if err := os.RemoveAll(destRoot); err != nil {
		return err
	}
	if err := os.MkdirAll(destRoot, 0o755); err != nil {
		return err
	}
	err = fs.WalkDir(templateFS, "templates", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel := strings.TrimPrefix(path, "templates/")
		data, err := templateFS.ReadFile(path)
		if err != nil {
			return err
		}
		rendered, err := renderString(string(data), tokens)
		if err != nil {
			return fmt.Errorf("%s: %w", rel, err)
		}
		dest := filepath.Join(destRoot, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return err
		}
		return os.WriteFile(dest, []byte(rendered), 0o644)
	})
	if err != nil {
		return err
	}
	for rel, data := range saved {
		dest := filepath.Join(destRoot, rel)
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(dest, data, 0o644); err != nil {
			return err
		}
	}
	return nil
}

func renderThemeFile(relPath, iconTheme string, t theme) (string, error) {
	view, err := buildThemeView(t)
	if err != nil {
		return "", err
	}
	view.IconTheme = iconTheme
	data, err := templateFS.ReadFile("templates/" + relPath)
	if err != nil {
		return "", err
	}
	return renderString(string(data), tokenMap(view, iconTheme))
}
