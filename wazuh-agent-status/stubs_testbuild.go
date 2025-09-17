//go:build test
// +build test

package main

func windowsMain() {}

func checkServiceStatus() (string, string) {
	return "Active", "Connected"
}

func pauseAgent()   {}
func restartAgent() {}
func updateAgent()  {}
