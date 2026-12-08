# qBittorrent port-sync

Keeps qBittorrent's listening port aligned with Gluetun's forwarded-port file.
Every polling cycle reads qBittorrent's live preferences, repairing drift even
when Proton's forwarded port has not changed. Matching ports do not trigger a
write. Read/write failures are logged and retried on subsequent cycles; expired
sessions are reauthenticated before retrying the request.

## TrueNAS stack

[`docker-compose.truenas.yml`](docker-compose.truenas.yml) runs Gluetun,
qBittorrent, and port-sync. Both application containers share Gluetun's network
namespace. Secrets are injected through Infisical by the parent repository's
`make qbittorrent-up` target.

- Gluetun is pinned to `v3.41.3` with `pull_policy: missing`. Review releases and
  bump this tag deliberately; routine deployment does not follow `latest`.
- Proton selection is restricted to US port-forwarding-capable servers.
- The LAN firewall allowlist is `192.168.1.0/24`, matching the NAS interface and
  default gateway verified during the UniFi migration. Recheck it if routing or
  VLANs change. This allows namespace-initiated LAN traffic; it is not a WAN
  port-forward rule.
- qBittorrent has two minutes to flush resume data on shutdown.

### Deploying changes

Publish the updated port-sync image before deployment: changing this source
checkout does not rebuild the image referenced by Compose. CI publishes
versioned images from semantic release tags after formatting, vet, tests, and
build pass. Compose pins port-sync to `0.1.3`; bump this alongside future
releases rather than following `latest`.

Replacing Gluetun alone can leave the other containers using its old network
namespace. During an approved maintenance window, recreate the entire stack
from the parent repository inside the TrueNAS provisioner (or through the host's
`make` alias, which proxies to it):

```sh
make qbittorrent-down && make qbittorrent-up
```

This interrupts transfers. A container restart alone does not apply Compose
changes. Check that all three containers become healthy, the forwarded-port
file matches qBittorrent's live listening port, and WebUI access and transfers
recover. For rollback, restore the previous Compose revision and image version
and recreate the whole stack again.

### Performance tuning

City selection, MTU, qBittorrent rate limits, disk I/O, and ZFS settings are
intentionally unchanged. Capture current versions, upload/download rates,
active peers, disk utilization, and Plex playback behavior first; then change
one layer at a time and compare the same workload. Verify interface names and
available settings against the running Gluetun/qBittorrent versions rather than
assuming the tuning guide's proposed values apply.

## Validation

```sh
gofmt -l .
go vet ./...
go test -race ./... -v
go build ./...
```
