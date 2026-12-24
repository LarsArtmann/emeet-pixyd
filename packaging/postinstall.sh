#!/bin/sh
# Package install hint (deb postinst, rpm %post, Arch .INSTALL post_install):
# the two steps the installation guide leaves to the user once the package
# manager is done. Output only and checked nowhere: a hint must never fail
# the transaction.
cat <<'EOF'
emeet-pixyd installed. Two steps left, as the desktop user who runs the calls:

  1. Enable and start the service:
     systemctl --user enable --now emeet-pixyd.service

  2. Log out and back in once so uaccess grants your user the camera device
     node. No replug is needed: the install already reloaded the udev rules.
EOF

# Same udev reload as reload-udev.sh. The hook files stay standalone (rpm and
# pacman embed their content), so the reload is copied here and
# packaging_drift_test.go pins the two copies identical.
(
  set -e
  if [ -d /run/udev ] && command -v udevadm >/dev/null 2>&1; then
    udevadm control --reload-rules || :
    udevadm trigger --subsystem-match=hidraw --subsystem-match=video4linux --action=change || :
  fi
)
