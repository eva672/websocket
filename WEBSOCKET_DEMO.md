# Wazuh Agent Status – WebSocket Demo and Operations

This guide shows how to run, verify, and demo the WebSocket-based server and tray client, and how to run the automated tests.

## Overview
- WebSocket server is built into the server binary and listens on `ws://localhost:50505/ws`.
- The client tray connects once and receives push updates (no polling).
- Server pushes on connect: `status`, `version`, `update`.
- File-change watchers trigger immediate pushes when agent state or version changes.

## Prerequisites
- Go toolchain installed
- Ubuntu: `libayatana-appindicator3-dev` (for tray)

```bash
sudo apt-get update && sudo apt-get install -y libayatana-appindicator3-dev
```

## Run the server (binary)
```bash
cd /home/eva/Projects/wazuh-agent-status/wazuh-agent-status
go build -o /tmp/wazuh-agent-status .
/tmp/wazuh-agent-status
```
- Verify listening:
```bash
ss -ltnp | grep 50505
```

## Run the client tray (binary)
```bash
cd /home/eva/Projects/wazuh-agent-status/wazuh-agent-status-client
go build -o /tmp/wazuh-agent-status-client .
/tmp/wazuh-agent-status-client
```
- Tail client logs:
```bash
tail -f ~/.wazuh/wazuh-agent-status-client.log
```

## Optional: Stream WebSocket messages in a terminal
```bash
cd /home/eva/Projects/wazuh-agent-status/scripts/ws_dump
go run .
```
You should see lines like:
```
WS recv: {Type:status Status:Active Connection:Connected ...}
WS recv: {Type:version VersionState:Up to date Version:vX.Y.Z ...}
WS recv: {Type:update UpdateState:Disable}
```

## Demo: Immediate updates without polling
- Stop/start the Wazuh agent and observe instant tray and/or terminal updates:
```bash
# Linux
sudo /var/ossec/bin/wazuh-control stop
sudo /var/ossec/bin/wazuh-control start
```
Expected behavior:
- Tray shows Agent: Inactive/Active and Connection: Disconnected/Connected immediately.
- `ws_dump` prints corresponding `status` updates in real time.

## Automated tests (with test build tag)
Run unit and integration tests for the WebSocket flow:
```bash
# Server tests
cd /home/eva/Projects/wazuh-agent-status/wazuh-agent-status
go test -tags=test -v ./...

# Client tests
cd /home/eva/Projects/wazuh-agent-status/wazuh-agent-status-client
go test -tags=test -v ./...
```
Notes:
- Tests use the `test` build tag to stub OS-specific commands and avoid sudo.

## Logs
- Server logs (Linux/macOS): `/var/log/wazuh-agent-status.log`
- Client logs (Linux/macOS): `~/.wazuh/wazuh-agent-status-client.log`
- Windows server logs: `C:\\ProgramData\\wazuh\\logs\\wazuh-agent-status.log`
- Windows client logs: `%APPDATA%\\wazuh\\logs\\wazuh-agent-status-client.log`

## Run at login (tray client)
Systemd user service (recommended on Ubuntu/GNOME):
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
Check status/logs:
```bash
systemctl --user status wazuh-agent-status-client.service
journalctl --user -u wazuh-agent-status-client.service -f
```

## Troubleshooting
- If `ws_dump` shows "malformed HTTP status code": another process is bound to 50505. Kill it:
```bash
sudo lsof -nP -i :50505 -sTCP:LISTEN -t | xargs -r sudo kill -9
```
- If tray icon doesn’t appear: ensure AppIndicator is enabled and the client is running; check logs.
- WebSocket is the default transport; no `--use-websocket` flag is required.
