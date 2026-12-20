# kdcat

> Originally named `catppuccin-overrides`. The palettes are Catppuccin
> Latte-derived; the Kerzeld overrides and the generator are maintained here.
> Generated theme names use the `kdcat-*` prefix (`kdcat-pink`,
> `kdcat-pink-glassy`).

Catppuccin themes are among the most accessible and easiest to customize themes available. So here are some overrides for my own styles.

Generates theme files for: Zed, GTK 3/4, Firefox, Ghostty, oh-my-posh, Noctalia, Kvantum (KvLibadwaita), niri, rmpc, Zen Browser, kdeglobals, Trolltech.conf and Stylus (catppuccin/userstyles).

The generator is a Go program with **no dependencies outside the standard library**. The Firefox Color link is the only feature that needs an external tool (`xz`).

## Usage

Generate every theme (the default):

```sh
go run ./cmd/kdcat -all -out out
# or
nix run .#kdcat -- -all -out out
```

Generate one theme:

```sh
go run ./cmd/kdcat -theme pink -out out
```

Output is written to `out/<theme>/`.

Available themes: `green`, `pink`, `red`, `yellow` (`-list` prints them).

### Manual artifacts

These are intentionally not part of the pre-generated theme output:

```sh
# Firefox Color link; needs `xz` in PATH
go run ./cmd/kdcat -firefox-link pink -out out

# catppuccin/userstyles import; downloads the upstream export
go run ./cmd/kdcat -userstyles pink -out out

# force a fresh userstyles download instead of using the cache
go run ./cmd/kdcat -userstyles pink -refresh-userstyles -out out

# Firefox theme manifest
go run ./cmd/kdcat -firefox-manifest pink -out out

# labelled swatch strip for previewing the palette (SVG)
go run ./cmd/kdcat -sample-image pink -out out
```

`-userstyles` caches the upstream export at
`out/.cache/userstyles-import.json`, so repeated runs are offline-friendly.

`-sample-image` writes `out/<theme>/sample.svg` (labelled swatch strip) and is
preserved across regenerations like the other manual artifacts.

The link is also printed to stdout.

## Color spacing

`colors.go` stores the 14 Catppuccin Latte accent colors in normalized OKLCH
(`noklch`), hand-adjusted; chroma is expressed as a percentage of the maximum
in-gamut chroma for the lightness and hue. `theme.Accent` selects which one is
active; `crust` … `text` are generated from it with even OKLCH lightness steps,
tinted with the accent's hue and per-group normalized chroma (`BaseChroma`,
`SurfaceChroma`, `OverlayChroma`, `SubtextChroma`, `TextChroma` in `theme_list.go`).

## Flake outputs

| Output | Description |
|--------|-------------|
| `packages.<system>.<theme>` | one theme |
| `packages.<system>.kdcat` | the generator binary |
| `apps.<system>.kdcat` | `nix run` entry point |
| `checks.<system>.generator` | `go vet` + `go test ./...` |
| `checks.<system>.gofmt` | Go files are formatted |
| `checks.<system>.palettes` | committed palettes match generator output |
| `devShells.<system>.default` | Go + xz |

The nixos flake consumes `lib.mkTheme` for the per-theme package and
`lib.palettes` for eval-time colors.

## Layout

```
*.go            generator, color math, computed view, renderer
cmd/kdcat/templates/  mustache-style templates per target (embedded)
nix/            per-theme and binary derivations, eval-time palettes
out/            generated output per theme
doc/            per-target notes
```

## Development

```sh
go build ./...
gofmt -w *.go
./scripts/update-palettes.sh
```
