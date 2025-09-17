package main

import (
	"context"
	"fmt"
	"time"

	"nhooyr.io/websocket"
	"nhooyr.io/websocket/wsjson"
)

type wsServerMessage struct {
	Type         string `json:"type"`
	Status       string `json:"status,omitempty"`
	Connection   string `json:"connection,omitempty"`
	VersionState string `json:"version_state,omitempty"`
	Version      string `json:"version,omitempty"`
	UpdateState  string `json:"update_state,omitempty"`
	Info         string `json:"info,omitempty"`
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()

	c, _, err := websocket.Dial(ctx, "ws://localhost:50506/ws", nil)
	if err != nil {
		fmt.Printf("dial error: %v\n", err)
		return
	}
	defer c.Close(websocket.StatusNormalClosure, "done")

	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		var msg wsServerMessage
		rctx, rcancel := context.WithTimeout(ctx, 1500*time.Millisecond)
		err := wsjson.Read(rctx, c, &msg)
		rcancel()
		if err != nil {
			continue
		}
		fmt.Printf("WS recv: %+v\n", msg)
	}
}
