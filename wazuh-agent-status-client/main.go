package main

import (
	"context"
	"embed"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/getlantern/systray"
	"gopkg.in/natefinch/lumberjack.v2"
	"nhooyr.io/websocket"
	"nhooyr.io/websocket/wsjson"
)

//go:embed assets/*
var embeddedFiles embed.FS

var (
	statusItem, connectionItem, pauseItem, updateItem, restartItem, versionItem *systray.MenuItem
	enabledIcon, disabledIcon                                                   []byte
)

// Version is set at build time via ldflags
var Version = "dev"

func getUserLogFilePath() string {
	var logDir string

	switch runtime.GOOS {
	case "linux", "darwin":
		logDir = filepath.Join(os.Getenv("HOME"), ".wazuh")
	case "windows":
		logDir = filepath.Join(os.Getenv("APPDATA"), "wazuh", "logs")
	default:
		logDir = "./logs"
	}

	// Ensure the directory exists
	if err := os.MkdirAll(logDir, 0755); err != nil {
		log.Fatalf("failed to create log directory: %v", err)
	}

	return filepath.Join(logDir, "wazuh-agent-status-client.log")
}

// Set up log rotation using lumberjack.func init() {
func init() {
	logFilePath := getUserLogFilePath()

	log.SetOutput(&lumberjack.Logger{
		Filename:   logFilePath,
		MaxSize:    10,
		MaxBackups: 3,
		MaxAge:     30,
		Compress:   true,
	})
}

// WebSocket client state
var (
	wsConn   *websocket.Conn
	wsConnMu sync.Mutex
)

// Server → client message
type wsServerMessage struct {
	Type         string `json:"type"`
	Status       string `json:"status,omitempty"`
	Connection   string `json:"connection,omitempty"`
	VersionState string `json:"version_state,omitempty"`
	Version      string `json:"version,omitempty"`
	UpdateState  string `json:"update_state,omitempty"`
	Info         string `json:"info,omitempty"`
}

// Client → server message
type wsClientMessage struct {
	Action string `json:"action"`
}

// Main entry point
func main() {
	for _, arg := range os.Args[1:] {
		if arg == "--version" || arg == "-v" {
			fmt.Println(Version)
			return
		}
	}
	log.Printf("Starting frontend... (version: %s)", Version)
	systray.Run(onReady, onExit)
}

// onReady sets up the tray icon
func onReady() {
	// Load main icon
	mainIcon, err := getEmbeddedFile(getIconPath())
	if err != nil {
		log.Fatalf("Failed to load main icon: %v", err)
	}
	systray.SetIcon(mainIcon)
	systray.SetTooltip("Wazuh Agent Status")

	// Load status icons.
	enabledIcon, err = getEmbeddedFile("assets/green-dot.png")
	if err != nil {
		log.Printf("Failed to load enabled icon: %v", err)
	}
	disabledIcon, err = getEmbeddedFile("assets/gray-dot.png")
	if err != nil {
		log.Printf("Failed to load disabled icon: %v", err)
	}

	// Create menu items
	statusItem = systray.AddMenuItem("Agent: Unknown", "Wazuh Agent Status")
	statusItem.Disable()
	connectionItem = systray.AddMenuItem("Connection: Unknown", "Wazuh Agent Connection")
	connectionItem.Disable()
	systray.AddSeparator()
	updateItem = systray.AddMenuItem("---", "Update the Wazuh Agent")
	updateItem.Disable() // Initially disabled
	pauseItem = systray.AddMenuItem("Pause", "Pause the Wazuh Agent")
	restartItem = systray.AddMenuItem("Restart", "Restart the Wazuh Agent")
	quitItem := systray.AddMenuItem("Quit", "Quit the application")
	systray.AddSeparator()
	versionItem = systray.AddMenuItem("v---", "The version state of the wazuhbsetup")
	versionItem.Disable() // Initially disabled

	// Start the WebSocket connection loop
	go startWebSocketLoop()

	// Handle menu item clicks
	go handleMenuActions(quitItem)
}

func startWebSocketLoop() {
	for {
		ctx := context.Background()
		c, _, err := websocket.Dial(ctx, "ws://localhost:50506/ws", nil)
		if err != nil {
			log.Printf("WebSocket dial failed: %v", err)
			setDisconnectedUI()
			time.Sleep(3 * time.Second)
			continue
		}

		wsConnMu.Lock()
		wsConn = c
		wsConnMu.Unlock()

		log.Println("WebSocket connected")
		if err := readLoop(ctx, c); err != nil {
			log.Printf("WebSocket read loop ended: %v", err)
		}

		wsConnMu.Lock()
		if wsConn != nil {
			_ = wsConn.Close(websocket.StatusNormalClosure, "reconnect")
		}
		wsConn = nil
		wsConnMu.Unlock()

		setDisconnectedUI()
		time.Sleep(2 * time.Second)
	}
}

func readLoop(ctx context.Context, c *websocket.Conn) error {
	for {
		var msg wsServerMessage
		if err := wsjson.Read(ctx, c, &msg); err != nil {
			return err
		}
		log.Printf("WS recv: %+v", msg)
		switch msg.Type {
		case "status":
			if msg.Status == "Active" {
				statusItem.SetTitle("Agent: Active")
				statusItem.SetIcon(enabledIcon)
			} else {
				statusItem.SetTitle("Agent: Inactive")
				statusItem.SetIcon(disabledIcon)
			}

			if msg.Connection == "Connected" {
				connectionItem.SetTitle("Connection: Connected")
				connectionItem.SetIcon(enabledIcon)
			} else {
				connectionItem.SetTitle("Connection: Disconnected")
				connectionItem.SetIcon(disabledIcon)
			}

		case "version":
			// version string already includes the leading 'v'
			if msg.Version != "" {
				versionItem.SetTitle(msg.Version)
				versionItem.Disable()
			}
			if strings.HasPrefix(msg.VersionState, "Up to date") || msg.VersionState == "Up to date" {
				updateItem.SetTitle("Up to date")
				updateItem.Disable()
			} else if strings.HasPrefix(msg.VersionState, "Outdated") || msg.VersionState == "Outdated" {
				updateItem.SetTitle("Update")
				updateItem.Enable()
			} else {
				updateItem.SetTitle("---")
				updateItem.Disable()
			}

		case "update":
			if msg.UpdateState == "Progressing" {
				updateItem.SetTitle("Updating...")
				updateItem.Disable()
			} else {
				// When the server stops updating, version info will be pushed shortly after
				// so we don't change the button here
			}

		case "info":
			log.Printf("Info: %s", msg.Info)
		default:
			log.Printf("Unknown message type: %+v", msg)
		}
	}
}

func setDisconnectedUI() {
	statusItem.SetTitle("Agent: Unknown")
	statusItem.SetIcon(disabledIcon)
	connectionItem.SetTitle("Connection: Unknown")
	connectionItem.SetIcon(disabledIcon)
	versionItem.SetTitle("v---")
	versionItem.Disable()
	updateItem.SetTitle("---")
	updateItem.Disable()
}

// handleMenuActions listens for menu item clicks and performs actions
func handleMenuActions(quitItem *systray.MenuItem) {
	for {
		select {
		case <-pauseItem.ClickedCh:
			log.Println("Pause clicked")
			sendAction("pause")
		case <-restartItem.ClickedCh:
			log.Println("Restart clicked")
			sendAction("restart")
		case <-updateItem.ClickedCh:
			log.Println("Update clicked")
			// Optimistically set UI; server will confirm via update messages
			updateItem.SetTitle("Updating...")
			updateItem.Disable()
			sendAction("update")
		case <-quitItem.ClickedCh:
			log.Println("Quit clicked")
			systray.Quit()
		}
	}
}

func sendAction(action string) {
	wsConnMu.Lock()
	c := wsConn
	wsConnMu.Unlock()
	if c == nil {
		log.Printf("No WebSocket connection; cannot send action: %s", action)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = wsjson.Write(ctx, c, wsClientMessage{Action: action})
}

// getEmbeddedFile reads a file from the embedded file system
func getEmbeddedFile(path string) ([]byte, error) {
	return embeddedFiles.ReadFile(path)
}

// getIconPath returns iconpath based on the OS
func getIconPath() string {
	switch os := runtime.GOOS; os {
	case "windows":
		return "assets/wazuh-logo.ico" // Path to the ICO icon for Windows
	default:
		return "assets/wazuh-logo.png" // Default icon path
	}
}

// onExit is called when the application is terminated
func onExit() {
	log.Println("Frontend application stopped")
	wsConnMu.Lock()
	if wsConn != nil {
		_ = wsConn.Close(websocket.StatusNormalClosure, "quit")
	}
	wsConn = nil
	wsConnMu.Unlock()
}
