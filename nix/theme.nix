{
  lib,
  stdenv,
  go,
  theme ? "pink",
  iconTheme ? "Gruvbox-Plus-Dark",
}:

stdenv.mkDerivation (finalAttrs: {
  pname = "kdcat-${theme}";
  version = "2.0.0";

  src = lib.cleanSourceWith {
    src = ../.;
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

  nativeBuildInputs = [ go ];

  buildPhase = ''
    runHook preBuild
    export CGO_ENABLED=0
    export GOCACHE="$TMPDIR/go-cache"
    go build -trimpath -buildvcs=false -o kdcat ./cmd/kdcat
    ./kdcat \
      -theme ${lib.escapeShellArg theme} \
      -icon-theme ${lib.escapeShellArg iconTheme} \
      -out out
    runHook postBuild
  '';

  installPhase = ''
    runHook preInstall
    mkdir -p $out
    cp -r out/${theme}/. $out/
    runHook postInstall
  '';

  meta = {
    description = "Catppuccin Kerzeld theme assets (${theme})";
    homepage = "https://github.com/kerzeld/kdcat";
    license = lib.licenses.mit;
    platforms = lib.platforms.linux;
  };
})
