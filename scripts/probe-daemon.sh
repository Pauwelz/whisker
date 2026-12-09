#!/bin/sh
# Print the version of bin/whisker-daemon. Run it only if its hash matches SHA256SUMS; print nothing otherwise.
# Empty output makes the Plugin download the release binary. WHISKER_DEV_DAEMON=1 skips the hash check for local builds.
set -u
root=$(cd "$(dirname "$0")/.." && pwd)
bin=$root/bin/whisker-daemon
if [ "${WHISKER_DEV_DAEMON:-}" != 1 ]; then
  . "$root/scripts/daemon-sum.sh"
  expected=$(daemon_sum "$root")
  actual=$(sha256sum "$bin" 2>/dev/null | cut -d' ' -f1)
  [ -n "$expected" ] && [ "$actual" = "$expected" ] || exit 0
fi
exec "$bin" --version 2>/dev/null
