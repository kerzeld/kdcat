{
  lib,
  stdenv,
  go,
  makeWrapper,
  xz,
}:

stdenv.mkDerivation (finalAttrs: {
  pname = "kdcat";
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

  nativeBuildInputs = [
    go
    makeWrapper
  ];

  buildPhase = ''
    runHook preBuild
    export CGO_ENABLED=0
    export GOCACHE="$TMPDIR/go-cache"
    go build -trimpath -buildvcs=false -o kdcat ./cmd/kdcat
    runHook postBuild
  '';

  installPhase = ''
    runHook preInstall
    mkdir -p $out/bin
    cp kdcat $out/bin/
    wrapProgram $out/bin/kdcat \
      --prefix PATH : ${lib.makeBinPath [ xz ]}
    runHook postInstall
  '';

  meta = {
    description = "Catppuccin Kerzeld theme generator";
    homepage = "https://github.com/kerzeld/kdcat";
    license = lib.licenses.mit;
    platforms = lib.platforms.linux;
    mainProgram = "kdcat";
  };
})
