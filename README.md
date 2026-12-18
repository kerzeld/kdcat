# kdcat

> Originally named `catppuccin-overrides`. The palettes are Catppuccin
> Mocha-derived; the Kerzeld overrides and the generator are maintained here.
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

Available themes: `pink`, `yellow`, `orange`, `green`, `lemon`, `red` (`-list` prints them).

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
```

`-userstyles` caches the upstream export at
`out/.cache/userstyles-import.json`, so repeated runs are offline-friendly.

The link is also printed to stdout.

## Flake outputs

| Output | Description |
|--------|-------------|
| `packages.<system>.themes` | all themes, pre-generated (`out/<theme>/...`) |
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
