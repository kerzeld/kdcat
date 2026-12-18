package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	userStylesURL = "https://github.com/catppuccin/userstyles/releases/download/all-userstyles-export/import.json"
	userAgent     = "kdcat/2.0"
)

var userStyleLibraryImports = []string{
	`@import "https://userstyles.catppuccin.com/lib/std/v1.less";`,
	`@import "https://userstyles.catppuccin.com/lib/lib.less";`,
	`@import url("https://userstyles.catppuccin.com/lib/lib.less");`,
}

func userStylesData(outRoot string, refresh bool) ([]byte, error) {
	cachePath := filepath.Join(outRoot, ".cache", "userstyles-import.json")
	if !refresh {
		if data, err := os.ReadFile(cachePath); err == nil {
			return data, nil
		}
	}

	req, err := http.NewRequest(http.MethodGet, userStylesURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)

	client := &http.Client{Timeout: 90 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch catppuccin/userstyles: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch catppuccin/userstyles: %s", resp.Status)
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read catppuccin/userstyles: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(cachePath), 0o755); err != nil {
		return nil, err
	}
	if err := os.WriteFile(cachePath, data, 0o644); err != nil {
		return nil, err
	}
	return data, nil
}

func generateUserStyles(t theme, outRoot, iconTheme string, refresh bool) error {
	view, err := buildThemeView(t)
	if err != nil {
		return err
	}
	tokens := tokenMap(view, iconTheme)

	lessTemplate, err := templateFS.ReadFile("templates/stylus.less")
	if err != nil {
		return err
	}
	lessLibrary, err := renderString(string(lessTemplate), tokens)
	if err != nil {
		return fmt.Errorf("stylus.less: %w", err)
	}

	data, err := userStylesData(outRoot, refresh)
	if err != nil {
		return err
	}

	var styles []map[string]any
	decoder := json.NewDecoder(bytes.NewReader(data))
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

	output, err := json.Marshal(styles)
	if err != nil {
		return err
	}
	path := filepath.Join(outRoot, t.Name, "userStyles.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path, output, 0o644); err != nil {
		return err
	}
	fmt.Printf("Wrote %s (%d bytes)\n", path, len(output))
	return nil
}
