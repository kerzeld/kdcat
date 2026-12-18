package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

const userStylesURL = "https://github.com/catppuccin/userstyles/releases/download/all-userstyles-export/import.json"

var userStyleLibraryImports = []string{
	`@import "https://userstyles.catppuccin.com/lib/std/v1.less";`,
	`@import "https://userstyles.catppuccin.com/lib/lib.less";`,
	`@import url("https://userstyles.catppuccin.com/lib/lib.less");`,
}

func generateUserStyles(t theme, outRoot, iconTheme string) error {
	view, err := buildThemeView(t)
	if err != nil {
		return err
	}
	view.IconTheme = iconTheme
	tokens := tokenMap(view, iconTheme)

	lessTemplate, err := templateFS.ReadFile("templates/stylus.less")
	if err != nil {
		return err
	}
	lessLibrary, err := renderString(string(lessTemplate), tokens)
	if err != nil {
		return fmt.Errorf("stylus.less: %w", err)
	}

	resp, err := http.Get(userStylesURL)
	if err != nil {
		return fmt.Errorf("fetch catppuccin/userstyles: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("fetch catppuccin/userstyles: %s", resp.Status)
	}

	var styles []map[string]any
	decoder := json.NewDecoder(resp.Body)
	decoder.UseNumber()
	if err := decoder.Decode(&styles); err != nil {
		return fmt.Errorf("decode catppuccin/userstyles: %w", err)
	}

	for _, style := range styles {
		if source, ok := style["sourceCode"].(string); ok {
			for _, libraryImport := range userStyleLibraryImports {
				source = strings.ReplaceAll(source, libraryImport, lessLibrary)
			}
			style["sourceCode"] = source
		}
		if usercss, ok := style["usercssData"].(map[string]any); ok {
			if vars, ok := usercss["vars"].(map[string]any); ok {
				if accent, ok := vars["accentColor"].(map[string]any); ok {
					accent["value"] = view.Accent
				}
			}
		}
	}

	data, err := json.Marshal(styles)
	if err != nil {
		return err
	}
	path := filepath.Join(outRoot, t.Name, "userStyles.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return err
	}
	fmt.Printf("Wrote %s (%d bytes)\n", path, len(data))
	return nil
}
