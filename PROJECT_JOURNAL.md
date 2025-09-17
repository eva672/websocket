# Wazuh Agent Status – Implementation Journal (What we did and how to run it)

This document captures everything done in this session, from cloning the repo to implementing tests, demo tooling, and docs, plus the exact commands to run each step.

## 1) Clone the repository
```bash
git clone https://github.com/ADORSYS-GIS/wazuh-agent-status.git
cd wazuh-agent-status
```

## 2) WebSocket server and client
- The original codebase used polling; we migrated to a WebSocket push model to get instant updates and reduce periodic network/CPU overhead.
- The codebase now has a WebSocket server endpoint at `ws://localhost:50505/ws` in `wazuh-agent-status/main.go` and a tray client in `wazuh-agent-status-client/main.go` that connects via WebSocket and updates the tray without polling.
- Verified server pushes: `status`, `version`, `update` on connect and on changes.

Run (from source):
```bash
# Server (foreground)
cd /home/eva/Projects/wazuh-agent-status/wazuh-agent-status
go run .

# Client tray (foreground)
cd /home/eva/Projects/wazuh-agent-status/wazuh-agent-status-client
go run .
```

Build binaries:
```bash
cd /home/eva/Projects/wazuh-agent-status/wazuh-agent-status && go build -o /tmp/wazuh-agent-status .
cd /home/eva/Projects/wazuh-agent-status/wazuh-agent-status-client && go build -o /tmp/wazuh-agent-status-client .
```

## 3) Added automated tests for the WebSocket communication
To safely test without sudo/OS dependencies, we introduced a `test` build tag and stubs.

- Files edited (build tags):
  - `wazuh-agent-status/linux.go`: `//go:build linux && !test`
  - `wazuh-agent-status/darwin.go`: `//go:build darwin && !test`
  - `wazuh-agent-status/windows.go`: `//go:build windows && !test`

- Test stubs (active only under `-tags=test`):
  - `wazuh-agent-status/stubs_testbuild.go` (provides `windowsMain`, `checkServiceStatus`, `pauseAgent`, `restartAgent`, `updateAgent` for test runs).
  - Deleted duplicate: `wazuh-agent-status/stubs_test.go` (to resolve redeclarations).

- Server tests:
  - `wazuh-agent-status/server_ws_test.go` – verifies initial status message is pushed on connect.
  - `wazuh-agent-status/integration_ws_test.go` – smoke test that connects to the test server and receives initial status.

- Client tests:
  - `wazuh-agent-status-client/client_parse_test.go` – verifies message-type handling (status/version/update) without UI dependencies.

Run tests:
```bash
cd /home/eva/Projects/wazuh-agent-status/wazuh-agent-status && go test -tags=test -v ./...
cd /home/eva/Projects/wazuh-agent-status/wazuh-agent-status-client && go test -tags=test -v ./...
```

## 4) Created a terminal WebSocket dumper for demos
- New tool: `scripts/ws_dump` – minimal Go program that connects to `ws://localhost:50505/ws` and prints incoming messages.
  - Files:
    - `scripts/ws_dump/main.go`
    - `scripts/ws_dump/go.mod`

Run:
```bash
cd /home/eva/Projects/wazuh-agent-status/scripts/ws_dump
go run .
```
Expected output example:
```
WS recv: {Type:status Status:Active Connection:Connected ...}
WS recv: {Type:version VersionState:Up to date Version:vX.Y.Z ...}
WS recv: {Type:update UpdateState:Disable}
```

## 5) Documentation updates
- Updated `README.md` with:
  - WebSocket design and behavior (push-based, no polling)
  - Running server/client, quick demo, logs, and tests (`-tags=test`)
- Added `WEBSOCKET_DEMO.md` with step-by-step demo and troubleshooting.

Open:
```bash
xdg-open /home/eva/Projects/wazuh-agent-status/README.md || true
xdg-open /home/eva/Projects/wazuh-agent-status/WEBSOCKET_DEMO.md || true
```

Note on `--use-websocket` flag: Not added, because WebSocket is the default transport; no flag is required.

## 6) Systemd user service for persistent tray icon (optional)
- Makes the tray client start at login and restart on failure.

Create service:
```bash
mkdir -p ~/.config/systemd/user
cat > ~/.config/systemd/user/wazuh-agent-status-client.service << 'EOF'
[Unit]
Description=Wazuh Agent Status Tray
After=graphical-session.target

[Service]
ExecStart=/home/eva/Projects/wazuh-agent-status/wazuh-agent-status-client/wazuh-agent-status-client
Restart=always
RestartSec=3
Environment=DISPLAY=:0
Environment=XDG_CURRENT_DESKTOP=ubuntu:GNOME

[Install]
WantedBy=default.target
EOF

systemctl --user daemon-reload
systemctl --user enable --now wazuh-agent-status-client.service
loginctl enable-linger $USER
```

Check:
```bash
systemctl --user status wazuh-agent-status-client.service
journalctl --user -u wazuh-agent-status-client.service -f
```

## 7) Manual verification (no polling)
- With the server and client running, stop/start the Wazuh agent and observe immediate updates:
```bash
sudo /var/ossec/bin/wazuh-control stop
sudo /var/ossec/bin/wazuh-control start
```
- Tray changes instantly (Agent/Connection labels and icons) and `ws_dump` prints `status` updates in real time.

## 8) Troubleshooting notes
- Port conflict / malformed HTTP:
```bash
sudo lsof -nP -i :50505 -sTCP:LISTEN -t | xargs -r sudo kill -9
```
- Verify listener:
```bash
ss -ltnp | grep 50505
```
- Client/tray logs:
  - Server logs (Linux/macOS): `/var/log/wazuh-agent-status.log`
  - Client logs (Linux/macOS): `~/.wazuh/wazuh-agent-status-client.log`
  - Windows server logs: `C:\\ProgramData\\wazuh\\logs\\wazuh-agent-status.log`
  - Windows client logs: `%APPDATA%\\wazuh\\logs\\wazuh-agent-status-client.log`

---
This journal reflects the changes applied and how to run and demonstrate the WebSocket-based behavior end-to-end.
