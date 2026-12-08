# Changelog

## [0.1.3] - 2026-12-07

### Changed

- Pin Gluetun to v3.41.3 and select port-forwarding-capable Proton servers.
- Update the LAN firewall allowlist for the UniFi subnet, 192.168.1.0/24.
- Allow qBittorrent two minutes to shut down and flush resume data.
- Gate image publication on formatting, vet, regression tests, and build.
- Pin the port-sync deployment image to 0.1.3 for reproducible rollouts.

### Fixed

- Reconcile qBittorrent's live listening port every cycle, repairing drift and
  refreshing expired sessions even when the forwarded port is unchanged.
