{
  lib,
  stdenv,
  go,
  iconTheme ? "Gruvbox-Plus-Dark",
}:

stdenv.mkDerivation (finalAttrs: {
  pname = "kdcat-themes";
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
    ./kdcat -all -icon-theme ${lib.escapeShellArg iconTheme} -out out
    runHook postBuild
  '';

  installPhase = ''
    runHook preInstall
    cp -r out $out
    runHook postInstall
  '';

  meta = {
    description = "Pre-generated Catppuccin Kerzeld themes";
    homepage = "https://github.com/kerzeld/kdcat";
    license = lib.licenses.mit;
    platforms = lib.platforms.linux;
  };
})
