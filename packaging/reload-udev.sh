#!/bin/sh
# Package maintainer script (deb postinst/postrm, rpm %post/%postun, Arch
# .INSTALL post_install/post_remove): make the udev rules this package
# installs take effect without a replug, and drop them again on removal.
# Skipped where no udev daemon runs (chroots, containers). The body runs in a
# subshell so its errexit stays local: rpm concatenates scriptlets into one
# shell and pacman sources the .INSTALL functions. A failing reload must never
# fail the package transaction, so every udevadm call is tolerated.
(
  set -e
  if [ -d /run/udev ] && command -v udevadm >/dev/null 2>&1; then
    udevadm control --reload-rules || :
    udevadm trigger --subsystem-match=hidraw --subsystem-match=video4linux --action=change || :
  fi
)
