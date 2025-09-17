# Wazuh Agent Status - Live Demo Guide

## Pre-Demo Setup (5 minutes)

### 1. Start the WebSocket Server
```bash
cd /home/eva/Projects/wazuh-agent-status/wazuh-agent-status
go build -tags=test -o wazuh-agent-status-test .
./wazuh-agent-status-test &
```

**What to explain:**
- "We're starting the WebSocket server with test stubs to simulate Wazuh agent behavior"
- "The server runs on port 50506 and provides real-time status updates"

### 2. Start the Tray Client
```bash
cd /home/eva/Projects/wazuh-agent-status/wazuh-agent-status-client
go run . &
```

**What to explain:**
- "This launches the system tray application that connects to our WebSocket server"
- "You should see the Wazuh icon appear in your system tray"

### 3. Prepare WebSocket Dumper (Optional)
```bash
cd /home/eva/Projects/wazuh-agent-status/scripts/ws_dump
# Keep this terminal ready to run: go run .
```

**What to explain:**
- "This utility shows the raw WebSocket messages for technical demonstration"

---

## Demo Script (15-20 minutes)

### Section 1: Introduction (2 minutes)

**Opening Statement:**
> "Today I'll demonstrate the Wazuh Agent Status project - a real-time monitoring solution that transforms traditional command-line Wazuh management into an intuitive graphical interface."

**Key Points to Cover:**
- Traditional Wazuh requires SSH and command-line access
- Our solution provides instant visual feedback
- Uses modern WebSocket technology for zero-latency updates

### Section 2: Architecture Overview (3 minutes)

**Show the project structure:**
```bash
tree -L 2 /home/eva/Projects/wazuh-agent-status/
```

**Explain the components:**
- **Server (`wazuh-agent-status/`)**: WebSocket server, file watchers, agent control
- **Client (`wazuh-agent-status-client/`)**: System tray app, real-time UI updates
- **Installation (`scripts/`)**: Automated deployment scripts
- **Testing (`scripts/ws_dump/`)**: Development and demo utilities

**Architecture Diagram to Draw:**
```
[Wazuh Agent Files] → [File Watchers] → [WebSocket Server] → [Tray Client] → [User Interface]
```

### Section 3: Live WebSocket Communication (4 minutes)

**Start the WebSocket dumper:**
```bash
cd /home/eva/Projects/wazuh-agent-status/scripts/ws_dump
go run .
```

**Expected Output:**
```json
WS recv: {Type:status Status:Active Connection:Connected}
WS recv: {Type:version VersionState:Up to date Version:v1.6.0}
WS recv: {Type:update UpdateState:Disable}
```

**What to explain:**
- "These are the real-time messages sent from server to client"
- "No polling - the server pushes updates instantly when changes occur"
- "Three message types: status, version, and update progress"

### Section 4: System Tray Demonstration (4 minutes)

**Click on the tray icon and show:**
- **Agent Status**: "Active" with green dot
- **Connection Status**: "Connected" with green dot  
- **Version Info**: "v1.6.0"
- **Update Status**: "Up to date"
- **Control Options**: Pause, Restart buttons

**What to explain:**
- "Color-coded indicators: Green = good, Gray = problem"
- "All information updates in real-time without user action"
- "Single click access to agent controls"

### Section 5: Interactive Controls (3 minutes)

**Demonstrate tray menu actions:**

1. **Click "Pause"**
   - Show WebSocket dumper output
   - Explain: "Action sent via WebSocket, server processes it, status updates pushed back"

2. **Click "Restart"**  
   - Show immediate UI feedback
   - Explain: "No command-line needed, works from any user context"

**Commands to show the message flow:**
```bash
# In the ws_dump terminal, you'll see:
# WS recv: {Type:info Info:Paused the Wazuh Agent}
# WS recv: {Type:status Status:Inactive Connection:Disconnected}
```

### Section 6: Technical Deep Dive (3 minutes)

**Show the WebSocket handler code:**
```bash
grep -A 10 "func wsHandler" /home/eva/Projects/wazuh-agent-status/wazuh-agent-status/main.go
```

**Key technical points:**
- **File System Watchers**: Monitor `/var/ossec/var/run/wazuh-agentd.state`
- **Per-Connection State**: Prevents redundant messages
- **Auto-Reconnection**: Client handles server disconnections gracefully
- **Cross-Platform**: Linux, macOS, Windows support

**Show file watching mechanism:**
```bash
grep -A 5 "fsnotify" /home/eva/Projects/wazuh-agent-status/wazuh-agent-status/main.go
```

### Section 7: Installation & Deployment (2 minutes)

**One-command installation:**
```bash
# Show the install script
head -20 /home/eva/Projects/wazuh-agent-status/scripts/install.sh

# Explain the installation command
echo "curl -sL https://raw.githubusercontent.com/ADORSYS-GIS/wazuh-agent-status/main/scripts/install.sh | sh"
```

**What to explain:**
- "Automated installation with service integration"
- "Supports both admin and user installations"
- "Creates systemd services on Linux, launchd on macOS"

---

## Demo Talking Points

### Key Messages to Emphasize

1. **Zero Latency**: "Changes appear instantly - no polling delays"
2. **User Experience**: "GUI eliminates need for SSH and command-line expertise"
3. **Efficiency**: "WebSocket protocol reduces network overhead compared to polling"
4. **Reliability**: "Auto-reconnection and graceful error handling"

### Technical Highlights

1. **WebSocket Protocol**: Real-time bidirectional communication
2. **File System Monitoring**: `fsnotify` for instant change detection
3. **Cross-Platform**: Native system integration on all platforms
4. **Test Infrastructure**: Comprehensive testing without system dependencies

### Use Case Examples

1. **SOC Teams**: "Visual dashboard for monitoring agent fleet health"
2. **System Administrators**: "Quick troubleshooting without SSH access"
3. **Compliance**: "Ensure agents remain active and connected"
4. **DevOps Integration**: "API-ready for monitoring system integration"

---

## Troubleshooting During Demo

### If Server Won't Start
```bash
# Check port conflicts
sudo lsof -i :50506

# Kill conflicting processes
sudo fuser -k 50506/tcp

# Restart server
./wazuh-agent-status-test
```

### If Tray Icon Doesn't Appear
```bash
# Check if client is running
ps aux | grep wazuh-agent-status-client

# Check client logs
tail -f ~/.wazuh/wazuh-agent-status-client.log
```

### If WebSocket Connection Fails
```bash
# Test connection manually
curl -i -N -H "Connection: Upgrade" -H "Upgrade: websocket" -H "Sec-WebSocket-Key: test" -H "Sec-WebSocket-Version: 13" http://localhost:50506/ws
```

---

## Post-Demo Resources

### Share with Audience
- **GitHub Repository**: `https://github.com/ADORSYS-GIS/wazuh-agent-status`
- **Installation Guide**: Point to README.md
- **Technical Documentation**: WEBSOCKET_DEMO.md

### Follow-up Questions to Expect
1. "How does this compare to Wazuh's built-in monitoring?"
2. "What's the performance impact on the system?"
3. "Can this be integrated with existing monitoring tools?"
4. "How do you handle security and authentication?"

---

## Demo Cleanup

```bash
# Stop all demo processes
pkill -f wazuh-agent-status
pkill -f ws_dump

# Clean up logs
rm -f /tmp/wazuh-logs/wazuh-agent-status.log
```

---

## Success Metrics

By the end of the demo, audience should understand:
- ✅ Real-time nature of the solution (no polling)
- ✅ Ease of use compared to command-line tools
- ✅ Technical architecture and WebSocket benefits
- ✅ Installation and deployment simplicity
- ✅ Practical use cases and business value
