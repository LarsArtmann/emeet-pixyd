# Home Manager module: the hardware.emeet-pixy options of the NixOS module
# (modules/nixos.nix) applied to a user session, so one snippet works in
# both module systems. Options are declared here rather than shared because
# this module's documentation must carry the Home Manager-specific udev and
# state-dir notes that would change the NixOS module's option descriptions.
#
# The user unit keeps the NixOS module's directives that a systemd USER
# manager can apply and drops, for the same reasons the native-package unit
# (packaging/emeet-pixyd.service) drops them:
#   - OOMScoreAdjust=-100: a negative OOM score needs root privileges.
#   - PartOf=graphical-session.target: it would stop the daemon at logout
#     without restarting it at the next login.
#   - WantedBy=graphical-session.target: replaced by default.target so the
#     daemon starts at login regardless of how the display manager wires up
#     the graphical session.
#   - the root tmpfiles rule and ReadWritePaths=/run/emeet-pixyd: a user
#     session cannot write the root-owned /run/emeet-pixyd, so the state
#     directory moves to %t/emeet-pixyd (XDG_RUNTIME_DIR). The unit's
#     RuntimeDirectory= creates it: ReadWritePaths= never creates a missing
#     path, and without the directory the unit dies at NAMESPACE setup
#     before the daemon could mkdir. RuntimeDirectoryPreserve= keeps
#     state.json across restarts.
#   - path=[v4l-utils wireplumber libnotify ffmpeg-headless]: Home Manager
#     user services have no `path` option; the helpers must come from the
#     user environment and a missing one only disables its feature (reported
#     at startup).
#   - the udev rules: they cannot be installed from a user session — see the
#     package option's description below.
{
  pkgs,
  lib,
  config,
  ...
}:
let
  cfg = config.hardware.emeet-pixy;
in
{
  options.hardware.emeet-pixy = {
    enable = lib.mkEnableOption "EMEET PIXY webcam auto-activation daemon";

    package = lib.mkPackageOption pkgs "emeet-pixyd" {
      extraDescription = ''
        The package ships the udev rule file at
        {file}`lib/udev/rules.d/70-emeet-pixy.rules`. Unlike the NixOS
        module, a user session cannot install udev rules: on non-NixOS the
        administrator must copy that file to /etc/udev/rules.d/ once and
        reload udev, or add the package to {option}`services.udev.packages`
        on NixOS — this module sets that automatically when it is evaluated
        in a module system that defines {option}`services.udev`.
      '';
    };

    user = lib.mkOption {
      type = lib.types.str;
      description = ''
        User that owns the runtime state directory (/run/emeet-pixyd).
        Must match the user running the graphical session, since the
        daemon runs as a systemd user service under that session.

        Required but unused by this module: Home Manager runs the service
        inside the session of the user whose configuration it manages;
        the option exists so one snippet works for both modules.
      '';
    };

    port = lib.mkOption {
      type = lib.types.port;
      # Keep in lockstep with pixy.DefaultWebAddr in internal/pixy/pixy.go
      # (the Go default 127.0.0.1:8090) — change both or neither.
      default = 8090;
      description = ''
        TCP port for the web UI and control API. The daemon binds
        127.0.0.1 only — deliberately: the API has no authentication
        and exposes webcam control endpoints (tracking, PTZ, presets,
        privacy), so anything beyond loopback must go through an
        authenticating reverse proxy. This option changes the port,
        never the loopback bind.

        See https://emeet-pixyd.lars.software/guides/monitoring/ for the
        monitoring semantics of the exposed endpoints and the
        reverse-proxy security model.
      '';
    };

    auto = lib.mkOption {
      type = lib.types.enum [
        "off"
        "full"
        "tracking-only"
        "privacy-only"
      ];
      default = "full";
      description = ''
        Automatic camera management strategy:
          off            — manual control: no /proc monitoring, camera keeps whatever mode you set
                            (re-applied automatically after reboots, replugs, and power cycles)
          full           — tracking + noise cancellation + PipeWire source on call start, privacy on call end
          tracking-only  — face tracking on call start, privacy on call end (no audio/source switching)
          privacy-only   — privacy mode on call end (no call-start activation)

        See https://emeet-pixyd.lars.software/guides/auto-modes/ for the full reference.
      '';
    };

    defaultAudio = lib.mkOption {
      type = lib.types.enum [
        "nc"
        "live"
        "org"
      ];
      default = "nc";
      description = "Default audio mode (nc=noise cancel, live, org=original)";
    };

    debug = lib.mkOption {
      type = lib.types.bool;
      default = false;
      description = "Enable debug mode (pprof endpoints at /debug/pprof/)";
    };

    updateCheck = lib.mkOption {
      type = lib.types.bool;
      default = true;
      description = ''
        Let the daemon check GitHub for newer releases (once shortly
        after startup, then daily) and surface a small "update available"
        notice (web panel footer, /api/status, CLI version, Waybar
        tooltip). The check is an unauthenticated GET to
        api.github.com — no version or identifying data is sent. Set to
        false to keep the daemon fully offline.
      '';
    };
  };

  config = lib.mkIf cfg.enable ({
    home.packages = [ cfg.package ];

    systemd.user.services.emeet-pixyd = {
      Unit = {
        Description = "EMEET PIXY Webcam Auto-Activation Daemon";
        After = [
          "pipewire.service"
          "graphical-session.target"
        ];
        Wants = [ "pipewire.service" ];
      };

      Service =
        let
          envVars = {
            EMEET_PIXYD_STATE_DIR = "%t/emeet-pixyd";
            EMEET_PIXYD_AUTO = cfg.auto;
            EMEET_PIXYD_DEFAULT_AUDIO = cfg.defaultAudio;
            EMEET_PIXYD_WEB_ADDR = "127.0.0.1:${toString cfg.port}";
          }
          // lib.optionalAttrs cfg.debug {
            EMEET_PIXYD_DEBUG = "true";
          }
          // lib.optionalAttrs (!cfg.updateCheck) {
            EMEET_PIXYD_UPDATE_CHECK = "off";
          };
        in
        {
          Type = "notify";
          ExecStart = lib.getExe cfg.package;
          Restart = "on-failure";
          RestartSec = 3;
          # The daemon pets the watchdog once per poll cycle (main.go
          # eventLoop ticker -> sdNotify("WATCHDOG=1"); POLL_INTERVAL
          # defaults to 2s). Invariant: WatchdogSec must stay well above
          # the configured poll interval (>= 10x the 2s default) or an
          # operator who raises EMEET_PIXYD_POLL_INTERVAL via an override
          # would get watchdog kills between pings. Keep this in lockstep
          # with the sdNotify site when changing either side.
          WatchdogSec = "30";

          NoNewPrivileges = true;
          PrivateTmp = true;
          ProtectSystem = "strict";
          # ReadWritePaths never creates a missing path: without the runtime
          # directory the unit dies at NAMESPACE setup (226/NAMESPACE) before
          # the daemon can mkdir. Preserved so state.json outlives restarts.
          RuntimeDirectory = "emeet-pixyd";
          RuntimeDirectoryPreserve = "yes";
          ReadWritePaths = [ "%t/emeet-pixyd" ];
          RestrictAddressFamilies = [
            "AF_UNIX"
            "AF_NETLINK"
            "AF_INET"
          ];
          MemoryMax = "256M";

          Environment = lib.mapAttrsToList (name: value: "${name}=${value}") envVars;
        };

      Install = {
        WantedBy = [ "default.target" ];
      };
    };
  });
}
