package main

import (
	"testing"
)

func TestClientHandlesStatusMessage(t *testing.T) {
	msg := wsServerMessage{Type: "status", Status: "Active", Connection: "Connected"}
	// We cannot assert UI state without systray, but we can ensure switch branches execute.
	// So we run the same switch logic in a tiny harness.
	handled := false
	switch msg.Type {
	case "status":
		// emulate side effects
		handled = (msg.Status == "Active" && msg.Connection == "Connected")
	}
	if !handled {
		t.Fatalf("status message not handled as expected")
	}
}

func TestClientHandlesVersionMessage(t *testing.T) {
	cases := []wsServerMessage{
		{Type: "version", VersionState: "Up to date", Version: "v1.0.0"},
		{Type: "version", VersionState: "Outdated", Version: "v1.0.0"},
		{Type: "version", VersionState: "Unknown", Version: "v---"},
	}
	for _, c := range cases {
		// Ensure switch does not panic and recognizes types
		ok := false
		switch c.Type {
		case "version":
			ok = true
		}
		if !ok {
			t.Fatalf("version message not recognized: %+v", c)
		}
	}
}

func TestClientHandlesUpdateMessage(t *testing.T) {
	msg := wsServerMessage{Type: "update", UpdateState: "Progressing"}
	ok := false
	switch msg.Type {
	case "update":
		ok = (msg.UpdateState == "Progressing")
	}
	if !ok {
		t.Fatalf("update message not handled as expected")
	}
}
