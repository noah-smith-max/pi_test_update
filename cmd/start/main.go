package main

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"pi/internal/common"
	"pi/internal/start"
	"runtime"
)

//go:embed resources/*
var resources embed.FS

// main main function to allow module to run independently
func main() {
	unzip := false
	var err error
	// Get the directory where the current executable is located
	exePath, err := os.Executable()
	if err != nil {
		common.Log.Infof(fmt.Sprintf("Failed to get executable path: %v\n", err))
		return
	}
	exeDir := filepath.Dir(exePath)

	// Create piData directory in the same directory as the executable
	piDataDir := filepath.Join(exeDir, "piData")
	if unzip, err = start.ExtractEmbeddedFiles(resources, piDataDir); err != nil {
		common.Log.Errorf(fmt.Sprintf("Failed to init pi files: %v\n", err))
		return
	}
	if !unzip {
		_ = start.RunPiUpdate(piDataDir)
	}

	// Select executable name based on OS
	piMainName := "pi_main.exe"
	if runtime.GOOS != "windows" {
		piMainName = "pi_main"
	}
	cmd, err := start.RunCommond(piDataDir, piMainName, false, os.Args[1:]...)
	if err != nil {
		common.Log.Infof(fmt.Sprintf("Failed to start pi_main: %v\n", err))
		return
	}

	defer func() {
		if cmd.Process != nil && cmd.ProcessState == nil {
			cmd.Process.Kill()
		}
	}()
	_ = cmd.Wait()
}
