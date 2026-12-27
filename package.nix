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

  # Read from the repo's single source (flake.nix's sourceFiles copies it into
  # the store source): the daemon vendorHash lives only in nix/vendor-hash.nix.
  vendorHash = lib.fileContents ./nix/vendor-hash.nix;
  proxyVendor = true;

  doCheck = false;

  ldflags = [
    "-s"
    "-w"
    "-X main.buildVersion=${version}"
  ];

  postInstall = ''
    ln -s $out/bin/emeet-pixyd $out/bin/emeet-pixy

    # The native-package payload (.goreleaser.yaml nfpms contents entries
    # without a packager filter): $out mirrors /usr, user units follow the
    # nixpkgs share/systemd/user convention, and the man pages compress the
    # way scripts/compress-man-pages.sh does (Debian Policy: gzip -9n).
    install -Dm644 packaging/70-emeet-pixy.rules $out/lib/udev/rules.d/70-emeet-pixy.rules
    install -Dm644 packaging/emeet-pixyd.service $out/share/systemd/user/emeet-pixyd.service
    install -Dm644 packaging/io.github.larsartmann.emeet-pixyd.metainfo.xml $out/share/metainfo/io.github.larsartmann.emeet-pixyd.metainfo.xml
    install -Dm644 README.md $out/share/doc/emeet-pixyd/README.md
    mkdir -p $out/share/man/man1
    gzip -9n -c packaging/man/emeet-pixyd.1 > $out/share/man/man1/emeet-pixyd.1.gz
    gzip -9n -c packaging/man/emeet-pixy.1 > $out/share/man/man1/emeet-pixy.1.gz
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
