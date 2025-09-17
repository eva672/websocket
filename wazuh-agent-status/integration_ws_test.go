//go:build test
// +build test

package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"nhooyr.io/websocket"
	"nhooyr.io/websocket/wsjson"
)

// Integration smoke test: start server, connect client, receive initial status
func TestIntegration_ServerClient_InitialStatus(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/ws", wsHandler)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	wsURL := "ws" + srv.URL[len("http"):] + "/ws"

	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()

	c, _, err := websocket.Dial(ctx, wsURL, nil)
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}
	defer c.Close(websocket.StatusNormalClosure, "done")

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		var msg wsServerMessage
		rctx, rcancel := context.WithTimeout(ctx, 300*time.Millisecond)
		err := wsjson.Read(rctx, c, &msg)
		rcancel()
		if err != nil {
			continue
		}
		if msg.Type == "status" {
			return
		}
	}
	t.Fatalf("did not receive initial status message")
}
