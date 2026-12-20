# AGENTS.md

Guidance for AI agents working in this repository.

## Working style

- Always minimize output tokens while preserving correctness. Prefer concise answers, small diffs, and targeted edits over verbose explanations or rewrites.
- Do not add comments to code unless explicitly requested.
- Do not commit changes unless explicitly asked.

## Repository structure

This repo generates themed overrides (Zed, GTK, Firefox, Ghostty, oh-my-posh, noctalia, rmpc, niri, Zen, Kvantum, kdeglobals, Trolltech.conf) from Catppuccin color palettes. It is a Go program with no dependencies outside the standard library. It was originally named `catppuccin-overrides`.

```
cmd/kdcat/  Go generator, color math, computed view, renderer, Firefox/userstyles helpers
cmd/kdcat/templates/  Mustache-style templates per target (embedded)
out/                Generated output per color (out/pink, out/yellow, ...)
doc/                Per-target notes (firefox.md, kv/KVANTUM_NOTES.md)
flake.nix           Flake outputs: per-theme packages, all-themes package, generator binary, lib.palettes
nix/                Derivations and the palettes consumed by Nix modules
```

Templates use simple `{{a.b}}` variables. `template.omp.json` switches delimiters to `<% %>` on its first line so its own Go-template expressions stay untouched.

### Template vs. include

Prefer the target's own include mechanism over templating a large file for a
few colors:

- **Full theme files** → generate whole (e.g. `rmpc/noctalia.ron`,
  `gtk/gtk-3.0/gtk.css`, `firefox/userChrome-menu.css`).
- **Large mostly-non-theme files** → keep hand-maintained, generate a small
  fragment, pull it in natively:
  - niri: top-level `include "niri-theme.kdl"` (since 25.11; section values
    merge, multipart sections do not; relative includes resolve against the
    *symlink target's* directory, so the fragment must sit next to
    `niri-config.kdl` in the dotfiles dir).
  - Zen/Firefox CSS: `@import url("zen-theme.css")` defining `--kerzeld-*`
    custom properties.

## Theme generation

Generate every theme:

```sh
go run ./cmd/kdcat -all -out out
```

Generate one theme:

```sh
go run ./cmd/kdcat -theme pink -out out
```

Available themes: `green`, `pink`, `red`, `yellow` (configured in `cmd/kdcat/theme_list.go`).

The output is written to `out/<color>/`.

`-icon-theme` controls the `[Icons] Theme=` value in the generated `kdeglobals`
(default `Gruvbox-Plus-Dark`). The nixos flake passes its `theme.iconTheme`
option through `mkTheme`.

### Manual artifacts

These are not part of the default pre-generated theme output:

```sh
go run ./cmd/kdcat -firefox-link pink -out out      # needs xz; writes + prints the link
go run ./cmd/kdcat -userstyles pink -out out        # downloads catppuccin/userstyles
go run ./cmd/kdcat -firefox-manifest pink -out out  # writes firefox/manifest.json
go run ./cmd/kdcat -sample-image pink -out out      # writes sample.svg swatch strip
```

## Applying themes to the nixos flake

The nixos flake consumes this repo as a flake input and links the generated
theme package from the store; there is no copy step. Use
`nix flake update kdcat` in the nixos repo after changing
templates, and run `./scripts/update-palettes.sh` when the palette itself
changes.

## Conventions

- Color tokens (e.g. `mSurface`, `mSurfaceVariant`) are mapped in the templates under `cmd/kdcat/templates/` to Catppuccin shade names (e.g. `base`, `mantle`, `surface0`).
- Theme colors are normalized OKLCH (`noklch`) throughout: chroma is a percentage of the maximum in-gamut chroma for the lightness and hue. Base colors in `colors.go` come from Catppuccin, adjusted by hand; `theme.Accent` selects the active accent, and `neutralRamp` generates `crust` … `text` from it using the theme's per-group normalized chroma (`BaseChroma`, `SurfaceChroma`, `OverlayChroma`, `SubtextChroma`, `TextChroma` in `theme_list.go`). All color math, including the computed-view lightness/chroma tweaks, uses `noklch`.
- To change which Catppuccin shade a token maps to, edit the relevant template file — do NOT edit generated output in `out/` or in the nixos flake, as those are overwritten on regeneration.
- Computed theme tokens live in `computed.go` and are exposed as `{{whiskers.<name>}}`.
- `{{colors.<name>.hex}}` has the leading `#` stripped; `{{whiskers.<name>}}` values already include it. Add `#` manually for `colors.*`.

## Kvantum

See `doc/kv/KVANTUM_NOTES.md` for how Kvantum resolves SVG elements by name,
the known invisible-text-field issue and its fix, and how to preview a theme
headlessly with `kvantumpreview` under Xvfb.
