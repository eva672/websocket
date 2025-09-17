# Wazuh Agent Status
[![Release Client](https://github.com/ADORSYS-GIS/wazuh-agent-status/actions/workflows/release.yaml/badge.svg)](https://github.com/ADORSYS-GIS/wazuh-agent-status/actions/workflows/release.yaml)

**Wazuh Agent Status** is an application designed to monitor the state of Wazuh agents. This tool provides real-time insights into the operational status of agents, ensuring they are functioning correctly and efficiently.

## Key Features

- **Real-time Status Monitoring:** Constantly monitors each Wazuh agent, updating statuses directly within your system tray.

- **Status and Connection Indicators:** Uses color-coded icons to show agent activity (Active/Inactive) and connection status (Connected/Disconnected).

- **Control Options:** Easily manage agents through the tray menu with options to pause, restart, or quit the agent.

- **Cross-Platform Compatibility:** Compatible with Linux, macOS, and Windows.

- **Embedded Icons:** Custom, embedded icons ensure immediate visual recognition for easy status assessment.

## Core Functionalities

- **Instant Agent Status Updates:** The system tray displays live updates on each agent’s operational state, ensuring administrators can act promptly if issues arise.

- **Connection Health Validation:** Regular checks confirm each agent’s connection integrity, with clear indications for connection loss or re-establishment.

## WebSocket Design

- The server exposes a WebSocket endpoint at `ws://localhost:50505/ws`.
- On connect, the server immediately pushes:
  - `status` (agent status, connection),
  - `version` (local vs online),
  - `update` (update state).
- The client tray app connects once and updates the tray UI immediately on each message. No polling is used.
- Actions sent from client (pause, restart, update) are processed by the server and relevant state messages are pushed back.

## Running

- Server (foreground):
```bash
wazuh-agent-status         # or run from source: go run ./wazuh-agent-status
```
- Client tray:
```bash
wazuh-agent-status-client  # or run from source: go run ./wazuh-agent-status-client
```

### Demo (quick)
- Start server.
- Start client tray.
- Stop/start Wazuh agent (e.g. `sudo /var/ossec/bin/wazuh-control stop|start`).
- Observe tray items update immediately (Agent/Connection labels, icons). Optionally tail logs (paths below).

> Manual verification: stopping/starting the Wazuh agent immediately updates the tray client without polling.

## Logs

- Server logs:
  - Linux/macOS: `/var/log/wazuh-agent-status.log`
  - Windows: `C:\ProgramData\wazuh\logs\wazuh-agent-status.log`
- Client logs:
  - Linux/macOS: `~/.wazuh/wazuh-agent-status-client.log`
  - Windows: `%APPDATA%\wazuh\logs\wazuh-agent-status-client.log`

## Development and Tests

- Unit and integration tests for the WebSocket flow use the `test` build tag to stub OS-specific commands.
- Run tests:
```bash
cd wazuh-agent-status && go test -tags=test -v ./...
cd ../wazuh-agent-status-client && go test -tags=test -v ./...
```

- Optional helper to see messages in a terminal (without the tray):
```bash
cd scripts/ws_dump
go run .
```

## Installation from code

To install the application, follow these steps:

1. Clone the repository:
   ```bash
   git clone https://github.com/ADORSYS-GIS/wazuh-agent-status.git
   ```
2. Navigate to the project directory:
   ```bash
   cd wazuh-agent-status
   ```
3. Install dependencies:
   ```bash
   go mod tidy
   go mod download
   
   ### Additional steps for Ubuntu
   sudo apt-get update
   sudo apt-get install -y libayatana-appindicator3-dev
   ```

## Building Binaries

You can build binaries for different systems using this command:

- Cross Platform build For Linux, macOS and Windows:
  ```bash
    GOOS=linux GOARCH=amd64 go build -o dist/wazuh-agent-status-linux
    GOOS=darwin GOARCH=amd64 go build -o dist/wazuh-agent-status-macos
    GOOS=windows GOARCH=amd64 go build -o dist/wazuh-agent-status-windows
  ```

> **Note**: Ensure you have a suitable C compiler installed on your system for this to work.

## Quick Start
After building or installing the binary, you can start the application as follows:

Run the application with:
```bash
./dist/wazuh-agent-status
```

### Alternative Installation

Run the following commands to install the app

- ### Ubuntu and macOS
   1. #### Admin app
   ```bash
   curl -sL https://raw.githubusercontent.com/ADORSYS-GIS/wazuh-agent-status/main/scripts/install.sh | PROFILE=admin sh
   ```
   
   2. #### Simple users app
   ```bash
   curl -sL https://raw.githubusercontent.com/ADORSYS-GIS/wazuh-agent-status/main/scripts/install.sh | sh
   ```


After installation, launch the application with:
```bash
wazuh-agent-status
```
