{
  description = "EMEET PIXY webcam auto-activation daemon — face tracking, privacy, noise cancellation";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-parts = {
      url = "github:hercules-ci/flake-parts";
      inputs.nixpkgs-lib.follows = "nixpkgs";
    };
    treefmt-nix = {
      url = "github:numtide/treefmt-nix";
      inputs.nixpkgs.follows = "nixpkgs";
    };
    home-manager = {
      url = "github:nix-community/home-manager";
      inputs.nixpkgs.follows = "nixpkgs";
    };
  };

  outputs =
    inputs@{
      self,
      nixpkgs,
      flake-parts,
      treefmt-nix,
      home-manager,
    }:
    let
      version = self.rev or self.dirtyRev or "dev";

      inherit (nixpkgs) lib;

      sourceFiles = lib.fileset.unions [
        (lib.fileset.fileFilter (
          file:
          (lib.hasSuffix ".go" file.name && !lib.hasSuffix "_test.go" file.name)
          || lib.hasSuffix ".mod" file.name
          || lib.hasSuffix ".sum" file.name
          || lib.hasSuffix ".templ" file.name
        ) ./.)
        ./static
        # The native-package payload package.nix installs (nfpms contents
        # entries without a packager filter): without these the derivation
        # source carries no packaging files and the install steps cannot find
        # them.
        ./packaging/70-emeet-pixy.rules
        ./packaging/emeet-pixyd.service
        ./packaging/io.github.larsartmann.emeet-pixyd.metainfo.xml
        ./packaging/man/emeet-pixyd.1
        ./packaging/man/emeet-pixy.1
        ./README.md
        # The daemon vendorHash single source: package.nix evaluates inside the
        # store source, so the file it reads must be copied there (2026-12-24
        # "cannot stat" lesson). The `.nix` suffix is load-bearing: BuildFlow's
        # nix-hash-fix repair searches `*.nix` files for the stale value and
        # replaces it verbatim, so a file without that suffix is never repaired.
        ./nix/vendor-hash.nix
      ];

      src = lib.fileset.toSource {
        root = ./.;
        fileset = sourceFiles;
      };

      checkSourceFiles = lib.fileset.unions [
        (lib.fileset.fileFilter (
          file:
          lib.hasSuffix ".go" file.name
          || lib.hasSuffix ".mod" file.name
          || lib.hasSuffix ".sum" file.name
          || lib.hasSuffix ".templ" file.name
        ) ./.)
        ./static
        ./.golangci.yml
      ];

      checkSrc = lib.fileset.toSource {
        root = ./.;
        fileset = checkSourceFiles;
      };
    in
    flake-parts.lib.mkFlake { inherit inputs; } {
      # Inline systems: nixpkgs 26.11 dropped x86_64-darwin, which github:nix-systems/default still lists.
      # Linux-only daemon (package.nix sets lib.platforms.linux): aarch64-darwin
      # would make every eval of packages.aarch64-darwin.* refuse — keeping it
      # listed was why `nix flake check --all-systems` could never pass.
      systems = [
        "x86_64-linux"
        "aarch64-linux"
      ];

      imports = [
        treefmt-nix.flakeModule
      ];

      perSystem =
        {
          config,
          pkgs,
          ...
        }:
        let
          # templ MUST be the go.mod-pinned version: `templ generate` output is
          # version-specific and the go.mod runtime no longer defines what other
          # versions emit (nixpkgs 0.3.1020 emitted templ.ResolveAttributeValue,
          # undefined in the v0.3.1100 runtime — a devShell/BuildFlow codegen run
          # broke the build twice, 2026-11-07). Pin the binary itself so every
          # `templ` on PATH generates canonically; bump together with go.mod's
          # github.com/a-h/templ.
          templPinned = pkgs.buildGoModule.override { go = pkgs.go_1_27; } {
            pname = "templ";
            version = "0.3.1100";
            src = pkgs.fetchFromGitHub {
              owner = "a-h";
              repo = "templ";
              rev = "v0.3.1100";
              hash = "sha256-QViQAMtCqaXS4GodlSCW/nE4Sox+EF49sbb7h9RBIS0=";
            };
            vendorHash = "sha256-MMAoHofeZzGNFsjxY4nrPRyaiKOk4fLYY+kIVmdAL3g=";
            subPackages = [ "cmd/templ" ];
            ldflags = [
              "-s"
              "-w"
              "-extldflags -static"
            ];
          };

          # TODO #301: the devShell dprint wrapper (dprintWrapped) resolves the
          # plugin URLs of the root dprint.json (its single source, parsed
          # below) to store files, so fmt/check never download. The hashes are
          # SRI, like every hash literal in this file; nix_hashes_test.go
          # pins exactly the three below as the only SRI literals outside
          # templPinned and rejects a legacy base32 one anywhere. Bump
          # protocol: bump the URL in dprint.json, run
          #   nix store prefetch-file --hash-type sha256 <new-url>
          # and paste the printed hash here under the new URL (SRI form).
          dprintUrls = (builtins.fromJSON (builtins.readFile ./dprint.json)).plugins;
          dprintPluginHashes = {
            "https://plugins.dprint.dev/json-0.23.0.wasm" =
              "sha256-Ph8bfBQn32vYmBoRqqLEZv3o0RFend5MZSEwRYU5RDw=";
            "https://plugins.dprint.dev/g-plane/pretty_yaml-v0.6.0.wasm" =
              "sha256-QKL92nBAMX6xsjUg86AHaaVXHu2wScTKkXXBue66Aa4=";
            "https://plugins.dprint.dev/dockerfile-0.4.1.wasm" =
              "sha256-3JU2sddEiX0TrT0GIfVR+PNiFD+fbQb/B4Hg4El8t5Q=";
          };
          dprintPlugins = map (
            url:
            pkgs.fetchurl {
              inherit url;
              hash =
                dprintPluginHashes.${url}
                  or (throw "no hash for dprint plugin ${url}; add one to dprintPluginHashes in flake.nix (nix store prefetch-file --hash-type sha256)");
            }
          ) dprintUrls;

          # The wrapper hands fmt/check the store plugin files through dprint's
          # documented --plugins override and leaves config discovery alone:
          # the root dprint.json keeps resolving includes/excludes
          # repo-relatively (a --config store copy silently checks nothing,
          # because file discovery is relative to the config file).
          dprintWrapped = pkgs.writeShellApplication {
            name = "dprint";
            runtimeInputs = [ pkgs.dprint ];
            text = ''
              for arg in "$@"; do
                case "$arg" in
                  --plugins | --plugins=* | --config | --config=* | -c)
                    exec dprint "$@"
                    ;;
                esac
              done
              case ''${1:-} in
                fmt | check)
                  sub="$1"
                  shift
                  exec dprint "$sub" --plugins ${toString dprintPlugins} "$@"
                  ;;
                *)
                  exec dprint "$@"
                  ;;
              esac
            '';
          };

          # GoReleaser version fact (TODO #309) — the ONE local GoReleaser fact.
          # CI does NOT pin GoReleaser: both goreleaser-action steps (release.yml
          # "Run GoReleaser", go-test.yml "validate") float `version: "~> v2"` on
          # purpose (RELEASING.md §8 — the validate job continuously proves the
          # config against the latest v2, and dependabot does not cover the
          # action's version: input). The devShell therefore ships plain
          # pkgs.goreleaser — no override (a buildGoModule pin would need two
          # fresh digests only `nix build` can compute) — and this line records
          # the version the LOCKED flake.lock nixpkgs revision provides:
          # 2.20.7, measured 2026-12-28 (nixpkgs build, `GitVersion: 2.20.7`;
          # also the version the current .goreleaser.yaml was proven against
          # by a full snapshot the same day). Re-measure WITH every flake.lock
          # nixpkgs bump (never alone):
          #   nix develop --command goreleaser --version
          # and update this line to exactly what it reports. The drift guard is
          # scripts/check-goreleaser-version.sh, which compares the goreleaser
          # on PATH against release.yml's version: input.
          # The devShell evaluates this fact (goreleaser below): a locked
          # nixpkgs whose GoReleaser differs fails `nix develop` and `nix flake
          # check` with a throw naming the measured version, so a lock bump
          # cannot leave the fact stale, and an "unused binding" cleanup cannot
          # delete it (a BuildFlow fix run did exactly that on 2026-12-28).
          goreleaserVersion = "v2.20.7";
        in
        {
          treefmt = {
            projectRootFile = "go.mod";
            programs = {
              gofumpt.enable = true;
              templ.enable = true;
              nixfmt.enable = true;
            };
            # Generated files are owned by `templ generate` (devShell and CI
            # regenerate them; the nix derivations consume the committed
            # files — a stale committed _templ.go fail-fasts at nix build
            # instead, PR #19): gofumpt would rewrite
            # generator output (var x = vs x := churn between templ versions)
            # and oscillate against every regenerate. goimports is NOT in
            # treefmt because its go/packages driver shells out to `go`, which
            # wants a toolchain download the offline check sandbox cannot
            # perform; import grouping is enforced by golangci-lint (gci +
            # goimports) in CI and the pre-commit gate instead.
            settings.formatter.gofumpt.excludes = [
              "vendor/*"
              "*_templ.go"
              "**_templ.go"
            ];
            # The vendorHash source is a bare hash line that carries its `.nix`
            # suffix only for BuildFlow's `*.nix`-only repair (see sourceFiles):
            # nixfmt cannot parse it.
            settings.formatter.nixfmt.excludes = [ "nix/vendor-hash.nix" ];
            # treefmt-nix's default templ wrapper carries the nixpkgs default
            # `go` (1.26.x): templ fmt parses the generated code via
            # go/packages, and that `go` sees go.mod's `go 1.27` and tries a
            # toolchain download — which the offline check sandbox cannot do.
            # Pin the wrapper's go to go_1_27 so no download is ever needed.
            settings.formatter.templ.command = lib.mkForce (
              pkgs.writeShellApplication {
                name = "templ";
                runtimeInputs = [
                  pkgs.go_1_27
                  templPinned
                ];
                text = ''
                  exec templ "$@"
                '';
              }
            );
          };

          packages = {
            emeet-pixyd = pkgs.callPackage ./package.nix {
              inherit
                src
                version
                ;
              buildGoModule = pkgs.buildGoModule.override { go = pkgs.go_1_27; };
            };
            default = config.packages.emeet-pixyd;
          };

          apps.default = {
            type = "app";
            program = "${config.packages.default}/bin/emeet-pixyd";
            meta = {
              mainProgram = "emeet-pixyd";
              description = "EMEET PIXY webcam auto-activation daemon";
              homepage = "https://github.com/LarsArtmann/emeet-pixyd";
              license = {
                shortName = "MIT";
                fullName = "MIT License";
                url = "https://opensource.org/licenses/MIT";
              };
              maintainers = [ ];
              platforms = [
                "x86_64-linux"
                "aarch64-linux"
              ];
            };
          };

          checks = {
            format = config.treefmt.build.check self;
            build = config.packages.default;

            lint = (pkgs.buildGoModule.override { go = pkgs.go_1_27; }) {
              pname = "emeet-pixyd-lint";
              inherit version;
              src = checkSrc;
              # Same single source as the package call and package.nix: no
              # second daemon hash literal to keep in sync.
              vendorHash = lib.fileContents ./nix/vendor-hash.nix;
              proxyVendor = true;
              doCheck = false;

              nativeBuildInputs = [
                pkgs.golangci-lint
              ];

              GOWORK = "off";

              buildPhase = ''
                export HOME=$TMPDIR
                export GOCACHE=$TMPDIR/go-cache
                runHook preBuild
                golangci-lint run --timeout 2m ./...
                runHook postBuild
              '';

              installPhase = ''
                runHook preInstall
                mkdir -p $out
                runHook postInstall
              '';
            };
            test = config.packages.default.overrideAttrs (_: {
              doCheck = true;
            });

            # Boots a VM with the NixOS module enabled and asserts the
            # module's rendered system state (udev rules for BOTH PIXY
            # product IDs, tmpfiles entry, hardened user unit). The daemon
            # itself cannot run headless (no camera, no graphical session).
            vmTest = pkgs.testers.nixosTest {
              name = "emeet-pixy-module";

              nodes.defaults =
                { pkgs, ... }:
                {
                  imports = [ self.nixosModules.default ];

                  users.users.pixy = {
                    isNormalUser = true;
                    extraGroups = [ "video" ];
                  };

                  # port deliberately UNSET: this node pins the default that
                  # pixy.DefaultWebAddr (internal/pixy/pixy.go) and downstream
                  # port registries (SystemNix's ports.emeet-pixyd) couple to.
                  hardware.emeet-pixy = {
                    enable = true;
                    package = self.packages.${pkgs.stdenv.hostPlatform.system}.emeet-pixyd;
                    user = "pixy";
                  };
                };

              nodes.machine =
                { pkgs, ... }:
                {
                  imports = [ self.nixosModules.default ];

                  users.users.pixy = {
                    isNormalUser = true;
                    extraGroups = [ "video" ];
                  };

                  hardware.emeet-pixy = {
                    enable = true;
                    package = self.packages.${pkgs.stdenv.hostPlatform.system}.emeet-pixyd;
                    user = "pixy";
                    auto = "off";
                    port = 8091;
                  };
                };

              testScript = ''
                defaults.start()

                with subtest("unset port renders the daemon's loopback default"):
                    unit = defaults.succeed(
                        "cat /etc/systemd/user/emeet-pixyd.service"
                    )
                    assert "EMEET_PIXYD_WEB_ADDR=127.0.0.1:8090" in unit, \
                        "default port drifted from the 8090 convention"

                defaults.shutdown()
                machine.start()

                with subtest("udev rules cover all three PIXY-family product IDs"):
                    rules = machine.succeed("cat /etc/udev/rules.d/*.rules")
                    assert 'ATTRS{idProduct}=="00c0|0101|0118"' in rules, \
                        "udev rules missing the 00c0|0101|0118 alternation (issues #6, #26)"
                    assert rules.count('ATTRS{idProduct}=="00c0|0101|0118"') == 2, \
                        "expected one hidraw and one video4linux rule"

                with subtest("state dir tmpfiles rule present"):
                    machine.succeed("grep -q '^d /run/emeet-pixyd' /etc/tmpfiles.d/*.conf")

                with subtest("user service unit rendered with config and hardening"):
                    # cat the canonical path directly. The earlier
                    # `cat $(find /etc/systemd/user ...)` hung forever: NixOS
                    # links /etc/systemd/user into the store as a SYMLINK,
                    # find does not descend it, so the substitution was empty
                    # and bare `cat` blocked reading stdin.
                    unit = machine.succeed(
                        "cat /etc/systemd/user/emeet-pixyd.service"
                    )
                    assert unit.strip() != "", \
                        "emeet-pixyd user unit is empty"
                    assert "ProtectSystem=strict" in unit
                    assert "EMEET_PIXYD_AUTO=off" in unit
                    assert "EMEET_PIXYD_DEFAULT_AUDIO=nc" in unit
                    # The port option must flow into the rendered unit as a
                    # loopback WEB_ADDR — downstream port registries couple
                    # to this knob, a silent convention match is not enough.
                    assert "EMEET_PIXYD_WEB_ADDR=127.0.0.1:8091" in unit

                machine.shutdown()
              '';
            };

            # Boots a VM that runs Home Manager for a test user with
            # hardware.emeet-pixy.enable and asserts the module's user service
            # actually STARTS in that user session (the module test above only
            # renders files), serves /api/status on the configured loopback
            # port, and runs a unit carrying the configured environment.
            vmTestHomeManager = pkgs.testers.nixosTest {
              name = "emeet-pixy-home-manager";

              nodes.machine =
                { pkgs, ... }:
                {
                  imports = [ inputs.home-manager.nixosModules.home-manager ];

                  users.users.pixy = {
                    isNormalUser = true;
                    extraGroups = [ "video" ];
                    # The user manager (and with it the user service) only
                    # runs at boot when linger is enabled; the VM never logs
                    # in interactively.
                    linger = true;
                  };

                  environment.systemPackages = [ pkgs.curl ];

                  home-manager.users.pixy = {
                    imports = [ self.homeManagerModules.default ];

                    home.stateVersion = "25.05";

                    hardware.emeet-pixy = {
                      enable = true;
                      package = self.packages.${pkgs.stdenv.hostPlatform.system}.emeet-pixyd;
                      user = "pixy";
                      auto = "off";
                      port = 8091;
                    };
                  };
                };

              testScript = ''
                machine.start()

                with subtest("the user manager runs for the linger user"):
                    # The system unit first: a user-level wait_for_unit asks
                    # systemctl --user, which fails (exit 1, no retry) while
                    # no manager runs for the user yet.
                    machine.wait_for_unit("user@1000.service")
                    machine.wait_for_unit("default.target", "pixy")

                with subtest("the user service is active for that user"):
                    # Home Manager links the unit and starts WantedBy units
                    # during its activation, so that oneshot must be finished
                    # before the unit is expected to run (a unit that is
                    # inactive with no pending job fails the wait at once).
                    machine.wait_for_unit("home-manager-pixy.service")
                    machine.wait_for_unit("emeet-pixyd.service", "pixy")

                with subtest("the daemon serves the API on the configured loopback port"):
                    machine.wait_until_succeeds("curl -fsS http://127.0.0.1:8091/api/status")

                with subtest("the unit the user session runs carries the configured environment"):
                    status, unit = machine.systemctl("cat emeet-pixyd.service", "pixy")
                    assert status == 0, "systemctl --user cat emeet-pixyd.service failed"
                    assert "EMEET_PIXYD_WEB_ADDR=127.0.0.1:8091" in unit, \
                        "the configured port option must flow into the user unit as a loopback WEB_ADDR"
                    assert "EMEET_PIXYD_AUTO=off" in unit
                    assert "EMEET_PIXYD_STATE_DIR=%t/emeet-pixyd" in unit
                    assert "ProtectSystem=strict" in unit
                    assert "WantedBy=default.target" in unit

                machine.shutdown()
              '';
            };
          };

          devShells.default = pkgs.mkShellNoCC {
            packages = [
              pkgs.go_1_27
              pkgs.golangci-lint
              templPinned
              # GoReleaser from the locked nixpkgs (version fact:
              # goreleaserVersion above, enforced here) — CI floats `~> v2` and
              # scripts/pre-tag-check.sh runs goreleaser from PATH, so the
              # devShell carries it; before this entry the pre-tag script's
              # goreleaser/snapshot gates SKIPped under `nix develop`
              # (tool not found).
              (
                if "v${pkgs.goreleaser.version}" != goreleaserVersion then
                  throw "goreleaserVersion in flake.nix (${goreleaserVersion}) is stale: the locked nixpkgs provides GoReleaser v${pkgs.goreleaser.version}. Set goreleaserVersion to v${pkgs.goreleaser.version}, re-run the GoReleaser snapshot (RELEASING.md) and update the version mentions it lists."
                else
                  pkgs.goreleaser
              )
              # Lychee for BuildFlow's link-check step: it reports lychee
              # "unavailable" when the tool is missing from PATH, so the
              # check silently never ran for this repo.
              pkgs.lychee
              # Vulnix for BuildFlow's nix vulnerability-scan step (same
              # unavailable-never-ran failure). Usage note: a stray
              # `result` symlink in the tree poisons its scan.
              pkgs.vulnix
              # store-resolved plugins, no plugin download (see dprintWrapped)
              dprintWrapped
              pkgs.git
              pkgs.v4l-utils
            ];

            GOWORK = "off";

            shellHook = ''
              # Install the pre-commit lint gate (idempotent, store-linked so
              # it always tracks the committed script). Works with both the
              # default .git/hooks and a configured core.hooksPath.
              hook_path="$(git rev-parse --git-path hooks/pre-commit)"
              mkdir -p "$(dirname "$hook_path")"
              ln -sfn "${./scripts/pre-commit}" "$hook_path"
            '';
          };
        };

      flake = {
        overlays.default = final: _prev: {
          emeet-pixyd = self.packages.${final.stdenv.hostPlatform.system}.emeet-pixyd;
        };

        nixosModules.default = import ./modules/nixos.nix;

        # The Home Manager module (modules/home-manager.nix): the same
        # hardware.emeet-pixy option path as the NixOS module, installing the
        # package and the hardened systemd user unit into a user session.
        # Both names are the same module (import caches by path).
        homeManagerModules = {
          default = import ./modules/home-manager.nix;
          emeet-pixyd = import ./modules/home-manager.nix;
        };
      };
    };
}
