package utils

import (
	"os"
	"os/exec"
	"path/filepath"
	"pi/internal/common"
	"runtime"
)

func GetCommond(name string, args ...string) (*exec.Cmd, error) {
	if runtime.GOOS == "window" {
		name = name + ".exe"
	}
	exePath, err := os.Executable()
	if err != nil {
		common.Log.Infof("Failed to get executable path: %v\n", err)
		return nil, err
	}
	exeDir := filepath.Dir(exePath)

	exeRunPath := filepath.Join(exeDir, name)
	common.Log.Infof("Executable path: %s\n", exeRunPath)
	cmd := exec.Command(exeRunPath, args...)
	return cmd, nil
}

// GetCommandSeparator returns the appropriate command separator based on the operating system
// Returns ";" for Windows, "&&" for macOS and Linux
func GetCommandSeparator() string {
	if runtime.GOOS == "windows" {
		// Windows system
		return ";"
	} else {
		// macOS and Linux systems
		return "&&"
	}
}
