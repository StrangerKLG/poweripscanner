# PowerIPScanner (PIPS)

PowerIPScanner is a modular network discovery and active-device monitoring tool. The first MVP provides one Go core for CLI, local web UI, API, exports, snapshots, and Linux system tray integration.

## Current capabilities

- IPv4 CIDR scan with a `/16` safety limit;
- ICMP plus configurable TCP probes;
- reverse DNS, Linux neighbor-table MAC enrichment, open TCP ports;
- `online` / `offline` results and status filtering;
- JSON and CSV exports;
- saved snapshots and snapshot diff;
- local HTTP API and embedded web UI;
- Linux StatusNotifierItem tray icon without GTK runtime dependencies.

## Build

```bash
go build -o bin/pips ./cmd/pips
go build -o bin/pips-tray ./cmd/pips-tray
```

## CLI

```bash
./bin/pips scan --network 192.168.1.0/24 --status online --format json
./bin/pips scan --network 192.168.1.0/24 --status offline --format csv --output offline.csv
./bin/pips diff data/BEFORE.json data/AFTER.json
./bin/pips serve --listen 127.0.0.1:7070
```

Open <http://127.0.0.1:7070> for the web interface.

## Tray

```bash
./bin/pips serve --listen 127.0.0.1:7070 --data-dir data
./bin/pips-tray --url http://127.0.0.1:7070
```

The Linux tray uses the standard StatusNotifierItem D-Bus protocol. It requires a graphical session with a compatible tray watcher (KDE Plasma and most AppIndicator-enabled desktops). Activating the icon opens the local web UI.
The tray is only a desktop client; the web/API process should run separately (for example as a systemd service).

## Safety and limitations

- No router or switch actions are implemented in the MVP.
- UDP service discovery, vendor database, SNMP and persistent SQLite inventory are backlog items.
- Some hosts block ICMP and all configured TCP ports; those hosts can appear offline.
- MAC discovery is limited to devices present in the local OS neighbor table.
- The license is intentionally not selected yet; do not publish a release until the owner chooses one.
