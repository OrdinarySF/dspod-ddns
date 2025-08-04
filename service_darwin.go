//go:build darwin
// +build darwin

package main

import (
	"fmt"
	"os"
)

func installService() {
	fmt.Println("Service installation is not supported on macOS. Please use launchd instead.")
	os.Exit(1)
}

func removeService() {
	fmt.Println("Service removal is not supported on macOS. Please use launchd instead.")
	os.Exit(1)
}

func startService() {
	fmt.Println("Service start is not supported on macOS. Please use launchd instead.")
	os.Exit(1)
}

func stopService() {
	fmt.Println("Service stop is not supported on macOS. Please use launchd instead.")
	os.Exit(1)
}

func runService(debug bool) {
	// Run as a regular program
	performDNSUpdate()
}

func isWindowsService() (bool, error) {
	return false, nil
}
