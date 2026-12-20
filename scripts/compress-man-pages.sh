#!/usr/bin/env bash
# Compresses the manual pages the way Debian Policy 12.1 requires, gzip -9n:
# lintian reports every other form as an error, and GoReleaser packages the
# result into the deb, the rpm and the Arch package alike.
#
# Usage: scripts/compress-man-pages.sh <source-dir> <output-dir>
# Every <source-dir>/*.1 becomes <output-dir>/<name>.1.gz.
set -euo pipefail

source_dir="${1:?source directory}"
output_dir="${2:?output directory}"

mkdir -p "${output_dir}"
for page in "${source_dir}"/*.1; do
  gzip -9n -c "${page}" > "${output_dir}/$(basename "${page}").gz"
done
