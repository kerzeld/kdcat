{
  description = "Kerzeld theme generator (Catppuccin Mocha-derived, originally catppuccin-overrides)";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  outputs =
    { self, nixpkgs }:
    let
      lib = nixpkgs.lib;
      systems = [
        "x86_64-linux"
        "aarch64-linux"
      ];
      forAllSystems = lib.genAttrs systems;
      palettes = import ./nix/palettes.nix;
      themeNames = builtins.attrNames palettes;
      src = lib.cleanSourceWith {
        src = ./.;
        filter =
          path: _type:
          let
            base = baseNameOf (toString path);
          in
          !(builtins.elem base [
            ".git"
            "node_modules"
            "out"
            "result"
          ]);
      };
      mkBinary = pkgs: pkgs.callPackage ./nix/binary.nix { };
    in
    {
      packages = forAllSystems (
        system:
        let
          pkgs = import nixpkgs { inherit system; };
          binary = mkBinary pkgs;
          mkTheme =
            theme:
            pkgs.callPackage ./nix/theme.nix {
              inherit theme;
              kdcat = binary;
            };
          themes = pkgs.linkFarm "kdcat-themes" (
            map (theme: {
              name = theme;
              path = mkTheme theme;
            }) themeNames
          );
        in
        (lib.genAttrs themeNames mkTheme)
        // {
          inherit themes;
          kdcat = binary;
          default = themes;
        }
      );

      checks = forAllSystems (
        system:
        let
          pkgs = import nixpkgs { inherit system; };
          binary = mkBinary pkgs;
        in
        {
          generator = pkgs.runCommand "kdcat-tests" { nativeBuildInputs = [ pkgs.go ]; } ''
            cp -r ${src} source
            chmod -R u+w source
            cd source
            export CGO_ENABLED=0
            export GOCACHE="$TMPDIR/go-cache"
            go vet ./...
            go test ./...
            touch $out
          '';

          gofmt = pkgs.runCommand "kdcat-gofmt" { nativeBuildInputs = [ pkgs.go ]; } ''
            cd ${src}
            test -z "$(gofmt -l cmd/kdcat/*.go)"
            touch $out
          '';

          palettes = pkgs.runCommand "kdcat-palettes" { nativeBuildInputs = [ binary ]; } ''
            ${binary}/bin/kdcat -all -out out
            for theme in pink yellow orange lemon red green; do
              diff -u ${src}/nix/palettes/$theme.nix out/$theme/nix/kerzeld-colors.nix
            done
            touch $out
          '';
        }
      );

      devShells = forAllSystems (
        system:
        let
          pkgs = import nixpkgs { inherit system; };
        in
        {
          default = pkgs.mkShell {
            packages = [
              pkgs.go
              pkgs.xz
            ];
          };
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
        inherit mkBinary;
        # Use the caller's package set so consumers do not pull a second nixpkgs.
        mkTheme =
          {
            pkgs,
            theme,
            iconTheme ? "Gruvbox-Plus-Dark",
          }:
          pkgs.callPackage ./nix/theme.nix {
            inherit theme iconTheme;
            kdcat = mkBinary pkgs;
          };
      };
    };
}
