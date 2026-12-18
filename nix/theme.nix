{
  lib,
  stdenv,
  kdcat,
  theme ? "pink",
  iconTheme ? "Gruvbox-Plus-Dark",
}:

stdenv.mkDerivation (finalAttrs: {
  pname = "kdcat-${theme}";
  version = "2.0.0";

  nativeBuildInputs = [ kdcat ];

  dontUnpack = true;

  buildPhase = ''
    runHook preBuild
    kdcat \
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
