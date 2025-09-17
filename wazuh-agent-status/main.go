package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"

	"github.com/fsnotify/fsnotify"
	"gopkg.in/natefinch/lumberjack.v2"
	"nhooyr.io/websocket"
	"nhooyr.io/websocket/wsjson"
)

const versionURL = "https://raw.githubusercontent.com/ADORSYS-GIS/wazuh-agent/main/version.txt"

var isUpdateInProgress int32 // Flag to track if the update is in progress

// Version is set at build time via ldflags
var Version = "dev"

func getSystemLogFilePath() string {
	var logDir string

	switch runtime.GOOS {
	case "linux", "darwin":
		logDir = "/var/log"
	case "windows":
		logDir = "C:\\ProgramData\\wazuh\\logs"
	default:
		logDir = "./logs"
	}

	// Ensure the directory exists (Windows only, since /var/log usually exists)
	if runtime.GOOS == "windows" {
		if err := os.MkdirAll(logDir, 0755); err != nil {
			log.Fatalf("failed to create log directory: %v", err)
		}
	}

	return filepath.Join(logDir, "wazuh-agent-status.log")
}

func init() {
	logFilePath := getSystemLogFilePath()

	log.SetOutput(&lumberjack.Logger{
		Filename:   logFilePath,
		MaxSize:    10, // MB
		MaxBackups: 3,
		MaxAge:     28, // days
		Compress:   true,
	})

	log.Printf("Logging to: %s", logFilePath) // Debugging info
}

func main() {
	for _, arg := range os.Args[1:] {
		if arg == "--version" || arg == "-v" {
			fmt.Println(Version)
			return
		}
	}
	fmt.Printf("Starting server... (version: %s)\n", Version)

	if runtime.GOOS == "windows" {
		windowsMain()
	} else {
		log.Println("Starting wazuh-agent-status WebSocket server...")
		registerHTTPHandlers()
		log.Println("wazuh-agent-status server listening on port 50506 (WebSocket at /ws)")
		if err := http.ListenAndServe(":50506", nil); err != nil {
			log.Fatalf("Failed to start HTTP server: %v", err)
		}
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()
	reader := bufio.NewReader(conn)

	for {
		message, err := reader.ReadString('\n')
		if err != nil {
			log.Printf("Connection closed or error: %v", err)
			return
		}

		command := message //[:len(message)-1] // Remove newline character
		command = strings.TrimSpace(command)
		switch command {
		case "status":
			status, connection := checkServiceStatus()
			conn.Write([]byte(fmt.Sprintf("Status: %s, Connection: %s\n", status, connection)))
		case "pause":
			conn.Write([]byte("Pausing the Wazuh Agent...\n"))
			pauseAgent()
			conn.Write([]byte("Paused the Wazuh Agent\n"))
		case "restart":
			conn.Write([]byte("Restarting the Wazuh Agent...\n"))
			restartAgent()
			conn.Write([]byte("Restarted the Wazuh Agent\n"))
		case "update":
			log.Println("Received update command...")
			atomic.StoreInt32(&isUpdateInProgress, 1)
			updateAgent()
			atomic.StoreInt32(&isUpdateInProgress, 0)
			log.Println("Update finished")
		case "update-status":
			if atomic.LoadInt32(&isUpdateInProgress) == 1 {
				conn.Write([]byte("Update: Progressing\n"))
			} else {
				conn.Write([]byte("Update: Disable\n"))
			}
		case "check-version":
			localVersion := getLocalVersion()
			onlineVersion := fetchOnlineVersion()

			if localVersion == "" || onlineVersion == "" {
				conn.Write([]byte("VersionCheck: Unknown\n"))
			} else if localVersion != onlineVersion {
				conn.Write([]byte(fmt.Sprintf("VersionCheck: Outdated, v%s\n", localVersion)))
			} else {
				conn.Write([]byte(fmt.Sprintf("VersionCheck: Up to date, v%s\n", localVersion)))
			}
		default:
			conn.Write([]byte(fmt.Sprintf("Unknown command: %s \n", command)))
		}
	}
}

// HTTP and WebSocket setup
func registerHTTPHandlers() {
	http.HandleFunc("/ws", wsHandler)
}

type wsServerMessage struct {
	Type         string `json:"type"`
	Status       string `json:"status,omitempty"`
	Connection   string `json:"connection,omitempty"`
	VersionState string `json:"version_state,omitempty"`
	Version      string `json:"version,omitempty"`
	UpdateState  string `json:"update_state,omitempty"`
	Info         string `json:"info,omitempty"`
}

type wsClientMessage struct {
	Action string `json:"action"`
}

// wsConnState stores last-sent values to avoid redundant pushes per connection
type wsConnState struct {
	LastStatus       string
	LastConnection   string
	LastVersionState string
	LastVersion      string
	LastUpdateState  string
}

func wsHandler(w http.ResponseWriter, r *http.Request) {
	c, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true})
	if err != nil {
		log.Printf("websocket accept error: %v", err)
		return
	}
	defer c.Close(websocket.StatusNormalClosure, "server closing")

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()

	// Per-connection state and initial push
	st := &wsConnState{}
	pushStatus(ctx, c, st)
	pushVersion(ctx, c, st)
	pushUpdateState(ctx, c, st)

	// Start file watchers for instant updates
	stopWatch := make(chan struct{})
	go startStateWatcher(ctx, c, st, stopWatch)
	go startVersionWatcher(ctx, c, st, stopWatch)

	// Reader for client actions
	go func() {
		for {
			var msg wsClientMessage
			if err := wsjson.Read(ctx, c, &msg); err != nil {
				log.Printf("websocket read error: %v", err)
				cancel()
				return
			}
			switch strings.ToLower(strings.TrimSpace(msg.Action)) {
			case "pause":
				pauseAgent()
				_ = wsjson.Write(ctx, c, wsServerMessage{Type: "info", Info: "Paused the Wazuh Agent"})
				pushStatus(ctx, c, st)
			case "restart":
				restartAgent()
				_ = wsjson.Write(ctx, c, wsServerMessage{Type: "info", Info: "Restarted the Wazuh Agent"})
				pushStatus(ctx, c, st)
			case "update":
				if atomic.CompareAndSwapInt32(&isUpdateInProgress, 0, 1) {
					st.LastUpdateState = ""
					pushUpdateState(ctx, c, st)
					go func() {
						updateAgent()
						atomic.StoreInt32(&isUpdateInProgress, 0)
						pushUpdateState(context.Background(), c, st)
						pushVersion(context.Background(), c, st)
					}()
				} else {
					st.LastUpdateState = ""
					pushUpdateState(ctx, c, st)
				}
			case "status":
				pushStatus(ctx, c, st)
			case "check-version":
				pushVersion(ctx, c, st)
			default:
				_ = wsjson.Write(ctx, c, wsServerMessage{Type: "info", Info: fmt.Sprintf("Unknown action: %s", msg.Action)})
			}
		}
	}()

	<-ctx.Done()
	close(stopWatch)
	return
}

func pushStatus(ctx context.Context, c *websocket.Conn, st *wsConnState) {
	status, connection := checkServiceStatus()
	if st.LastStatus == status && st.LastConnection == connection {
		return
	}
	st.LastStatus = status
	st.LastConnection = connection
	_ = wsjson.Write(ctx, c, wsServerMessage{Type: "status", Status: status, Connection: connection})
}

func pushVersion(ctx context.Context, c *websocket.Conn, st *wsConnState) {
	localVersion := strings.TrimSpace(getLocalVersion())
	onlineVersion := strings.TrimSpace(fetchOnlineVersion())
	versionState := "Unknown"
	versionDisplay := "Unknown"
	if localVersion == "" || onlineVersion == "" || localVersion == "Unknown" || onlineVersion == "Unknown" {
		versionState = "Unknown"
		versionDisplay = "Version: Unknown"
	} else if localVersion != onlineVersion {
		versionState = "Outdated"
		versionDisplay = fmt.Sprintf("v%s", localVersion)
	} else {
		versionState = "Up to date"
		versionDisplay = fmt.Sprintf("v%s", localVersion)
	}
	if st.LastVersionState == versionState && st.LastVersion == versionDisplay {
		return
	}
	st.LastVersionState = versionState
	st.LastVersion = versionDisplay
	_ = wsjson.Write(ctx, c, wsServerMessage{Type: "version", VersionState: versionState, Version: versionDisplay})
}

func pushUpdateState(ctx context.Context, c *websocket.Conn, st *wsConnState) {
	state := "Disable"
	if atomic.LoadInt32(&isUpdateInProgress) == 1 {
		state = "Progressing"
	}
	if st.LastUpdateState == state {
		return
	}
	st.LastUpdateState = state
	_ = wsjson.Write(ctx, c, wsServerMessage{Type: "update", UpdateState: state})
}

// startStateWatcher watches the agent state file and pushes status/update changes immediately
func startStateWatcher(ctx context.Context, c *websocket.Conn, st *wsConnState, stop <-chan struct{}) {
	statePath := getAgentStateFilePath()
	watchFile(ctx, statePath, func() {
		pushStatus(ctx, c, st)
		pushUpdateState(ctx, c, st)
	}, stop)
}

// startVersionWatcher watches the local version file and pushes version changes immediately
func startVersionWatcher(ctx context.Context, c *websocket.Conn, st *wsConnState, stop <-chan struct{}) {
	versionPath := getVersionFilePath()
	watchFile(ctx, versionPath, func() {
		pushVersion(ctx, c, st)
	}, stop)
}

// watchFile watches the directory of a file and triggers onChange when the file is modified/created/renamed
func watchFile(ctx context.Context, filePath string, onChange func(), stop <-chan struct{}) {
	if filePath == "" {
		return
	}
	absPath := filePath
	if !filepath.IsAbs(absPath) {
		if p, err := filepath.Abs(absPath); err == nil {
			absPath = p
		}
	}
	dir := filepath.Dir(absPath)
	base := filepath.Base(absPath)

	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		log.Printf("fsnotify.NewWatcher error: %v", err)
		return
	}
	defer watcher.Close()

	if err := watcher.Add(dir); err != nil {
		log.Printf("fsnotify.Add error for dir %s: %v", dir, err)
		return
	}

	for {
		select {
		case <-ctx.Done():
			return
		case <-stop:
			return
		case ev, ok := <-watcher.Events:
			if !ok {
				return
			}
			if filepath.Base(ev.Name) != base {
				continue
			}
			if ev.Op&(fsnotify.Write|fsnotify.Create|fsnotify.Rename|fsnotify.Chmod|fsnotify.Remove) != 0 {
				onChange()
			}
		case err, ok := <-watcher.Errors:
			if !ok {
				return
			}
			log.Printf("fsnotify error: %v", err)
		}
	}
}

// getAgentStateFilePath returns the OS-specific agent state file tracked for connection/status changes
func getAgentStateFilePath() string {
	switch runtime.GOOS {
	case "linux":
		return "/var/ossec/var/run/wazuh-agentd.state"
	case "darwin":
		return "/Library/Ossec/var/run/wazuh-agentd.state"
	case "windows":
		return "C:\\Program Files (x86)\\ossec-agent\\wazuh-agent.state"
	default:
		return ""
	}
}

// Run a command as root using sudo
func runAsRoot(command string, args ...string) (string, error) {
	cmd := exec.Command("sudo", append([]string{command}, args...)...)
	output, err := cmd.CombinedOutput()
	return string(output), err
}

// Read local version from embedded file
func getLocalVersion() string {
	if runtime.GOOS == "windows" {
		output, err := os.ReadFile(getVersionFilePath())
		if err != nil {
			log.Printf("Failed to read local version on Windows: %v", err)
			return "Unknown"
		}
		log.Printf("Local version (Windows): %s", strings.TrimSpace(string(output)))
		return strings.TrimSpace(string(output))
	} else {
		output, err := runAsRoot("cat", getVersionFilePath())
		if err != nil {
			log.Printf("Failed to read local version on Linux/macOS: %v", err)
			return "Unknown"
		}
		log.Printf("Local version (Linux/macOS): %s", output)
		return output
	}
}

// Fetch the latest version from the server
func fetchOnlineVersion() string {
	resp, err := http.Get(versionURL)
	if err != nil {
		log.Printf("Failed to fetch online version: %v", err)
		return "Unknown"
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("Failed to read response: %v", err)
		return "Unknown"
	}
	log.Printf("Online version: %v", string(body))
	return strings.TrimSpace(string(body))
}

// getVersionPath returns version file path based on the OS
func getVersionFilePath() string {
	switch os := runtime.GOOS; os {
	case "linux":
		return "/var/ossec/etc/version.txt"
	case "darwin":
		return "/Library/Ossec/etc/version.txt"
	case "windows":
		return "C:\\Program Files (x86)\\ossec-agent\\version.txt"
	default:
		return "/var/ossec/etc/version.txt"
	}
}
