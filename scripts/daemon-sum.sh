# Sourced by the other scripts. daemon_sum ROOT prints the SHA256SUMS hash of the Daemon asset, or nothing.
daemon_asset=whisker-daemon-linux-amd64
daemon_sum() {
  sed -n "s/^\([0-9a-f]\{64\}\)  $daemon_asset\$/\1/p" "$1/SHA256SUMS" 2>/dev/null || true
}
