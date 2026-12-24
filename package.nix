{
  lib,
  buildGoModule,
  src,
  version,
  ...
}:
buildGoModule {
  pname = "emeet-pixyd";
  inherit version;

  inherit src;

  # The daemon's module-set hash, declared once: flake.nix reads it off this
  # derivation for its lint check (TODO #311), so a dependency bump edits this
  # line alone. `nix build` prints the new value in its `got:` line.
  vendorHash = "sha256-KmUokIjNPM1rANA3lRuUtcO+B50agg9PnGETtkTaYPU=";
  proxyVendor = true;

  doCheck = false;

  ldflags = [
    "-s"
    "-w"
    "-X main.buildVersion=${version}"
  ];

  postInstall = ''
    ln -s $out/bin/emeet-pixyd $out/bin/emeet-pixy
  '';

  meta = {
    description = "Auto-activation daemon for EMEET PIXY webcam — face tracking, privacy, noise cancellation";
    homepage = "https://github.com/LarsArtmann/emeet-pixyd";
    license = lib.licenses.mit;
    platforms = lib.platforms.linux;
    mainProgram = "emeet-pixyd";
    inherit version;
  };
}
