package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	var (
		themeFlag         = flag.String("theme", "", "generate one theme (default: all themes)")
		allFlag           = flag.Bool("all", false, "generate all themes")
		outFlag           = flag.String("out", "out", "output directory")
		iconThemeFlag     = flag.String("icon-theme", "Gruvbox-Plus-Dark", "icon theme recorded in kdeglobals")
		firefoxLinkFlag   = flag.String("firefox-link", "", "generate the Firefox Color link for this theme")
		userStylesFlag    = flag.String("userstyles", "", "generate userStyles.json for this theme")
		refreshUserStyles = flag.Bool("refresh-userstyles", false, "bypass the userstyles download cache")
		manifestFlag      = flag.String("firefox-manifest", "", "generate the Firefox theme manifest for this theme")
		sampleImageFlag   = flag.String("sample-image", "", "write a labelled swatch strip (SVG) for this theme")
		listFlag          = flag.Bool("list", false, "list available themes")
	)
	flag.Parse()

	if *listFlag {
		fmt.Println(strings.Join(themeNames(), "\n"))
		return nil
	}

	// Manual artifacts are generated separately; they are intentionally not
	// part of the pre-generated theme packages. Flags can be combined.
	manual := false
	if *firefoxLinkFlag != "" {
		t, ok := themeByName(*firefoxLinkFlag)
		if !ok {
			return fmt.Errorf("unknown theme %q (available: %s)", *firefoxLinkFlag, strings.Join(themeNames(), ", "))
		}
		if _, err := generateFirefoxLink(t, *outFlag); err != nil {
			return err
		}
		manual = true
	}
	if *userStylesFlag != "" {
		t, ok := themeByName(*userStylesFlag)
		if !ok {
			return fmt.Errorf("unknown theme %q (available: %s)", *userStylesFlag, strings.Join(themeNames(), ", "))
		}
		if err := generateUserStyles(t, *outFlag, *iconThemeFlag, *refreshUserStyles); err != nil {
			return err
		}
		manual = true
	}
	if *manifestFlag != "" {
		t, ok := themeByName(*manifestFlag)
		if !ok {
			return fmt.Errorf("unknown theme %q (available: %s)", *manifestFlag, strings.Join(themeNames(), ", "))
		}
		if err := generateFirefoxManifest(t, *outFlag); err != nil {
			return err
		}
		manual = true
	}
	if *sampleImageFlag != "" {
		t, ok := themeByName(*sampleImageFlag)
		if !ok {
			return fmt.Errorf("unknown theme %q (available: %s)", *sampleImageFlag, strings.Join(themeNames(), ", "))
		}
		if err := generateSampleImage(t, *outFlag); err != nil {
			return err
		}
		manual = true
	}
	if manual {
		return nil
	}

	names := themeNames()
	if *themeFlag != "" && !*allFlag {
		names = []string{*themeFlag}
	}

	for _, name := range names {
		if _, ok := themeByName(name); !ok {
			return fmt.Errorf("unknown theme %q (available: %s)", name, strings.Join(themeNames(), ", "))
		}
		if err := renderTheme(name, *outFlag, *iconThemeFlag); err != nil {
			return err
		}
		fmt.Printf("Generated %s\n", name)
	}
	return nil
}
