{
  description = "Kerzeld theme generator (Catppuccin Mocha-derived, originally catppuccin-overrides)";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  outputs =
    { self, nixpkgs }:
    let
      systems = [
        "x86_64-linux"
        "aarch64-linux"
      ];
      forAllSystems = nixpkgs.lib.genAttrs systems;
      palettes = import ./nix/palettes.nix;
      themeNames = builtins.attrNames palettes;
    in
    {
      packages = forAllSystems (
        system:
        let
          pkgs = import nixpkgs { inherit system; };
          binary = pkgs.callPackage ./nix/binary.nix { };
          themes = pkgs.callPackage ./nix/themes.nix { };
          mkTheme = theme: pkgs.callPackage ./nix/theme.nix { inherit theme; };
        in
        (pkgs.lib.genAttrs themeNames mkTheme)
        // {
          inherit binary themes;
          kdcat = binary;
          default = themes;
        }
      );

      apps = forAllSystems (system: {
        kdcat = {
          type = "app";
          program = "${self.packages.${system}.kdcat}/bin/kdcat";
        };
        default = self.apps.${system}.kdcat;
      });

      lib = {
        inherit palettes themeNames;
        # Use the caller's package set so consumers do not pull a second nixpkgs.
        mkTheme =
          {
            pkgs,
            theme,
            iconTheme ? "Gruvbox-Plus-Dark",
          }:
          pkgs.callPackage ./nix/theme.nix { inherit theme iconTheme; };
      };
    };
}
