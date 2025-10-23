package utils

import (
	"io"
	"log"
	"os"
	"path/filepath"
)

// SetupLogging configures logging to write to a file instead of stdout/stderr
// This prevents log output from interfering with the TUI
func SetupLogging(debug bool) error {
	if !debug {
		// In production mode, discard all logs
		log.SetOutput(io.Discard)
		return nil
	}

	// In debug mode, write logs to a file
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	logDir := filepath.Join(homeDir, ".local", "share", "wifiman")
	err = os.MkdirAll(logDir, 0755)
	if err != nil {
		return err
	}

	logFile := filepath.Join(logDir, "wifiman.log")
	file, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}

	log.SetOutput(file)
	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)
	log.Printf("=== Wifiman started ===")
	
	return nil
}
