package utils

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"pi/internal/common"
)

func CreateSymlinkForDependencies(sourceBaseDir, destBaseDir string) error {
	targetDir := filepath.Dir(destBaseDir)
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return fmt.Errorf("failed to create target parent directory: %v", err)
	}

	// Choose different symlink creation methods based on platform
	if runtime.GOOS == "windows" {
		// Windows platform uses mklink command
		// First check if target exists
		if _, err := os.Stat(destBaseDir); err == nil {
			// If it exists, delete it
			if err := os.Remove(destBaseDir); err != nil {
				return fmt.Errorf("failed to delete existing symlink: %v", err)
			}
		} else if !os.IsNotExist(err) {
			return fmt.Errorf("failed to check target file existence: %v", err)
		}

		cmd := exec.Command("cmd", "/c", "mklink", "/J", destBaseDir, sourceBaseDir)
		output, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("failed to execute mklink command: %v, output: %s", err, string(output))
		}
		//common.Log.Debugf("mklink命令输出: %s\n", string(output))
	} else {
		// Unix/Linux/Mac platforms use os.Symlink
		// First check if target exists
		if _, err := os.Stat(destBaseDir); err == nil {
			// If it exists, delete it
			if err := os.Remove(destBaseDir); err != nil {
				return fmt.Errorf("failed to delete existing symlink: %v", err)
			}
		} else if !os.IsNotExist(err) {
			return fmt.Errorf("failed to check target file existence: %v", err)
		}

		// Create symlink
		if err := os.Symlink(sourceBaseDir, destBaseDir); err != nil {
			return fmt.Errorf("failed to create symlink: %v", err)
		}
		common.Log.Infof("Symlink created successfully: %s -> %s\n", destBaseDir, sourceBaseDir)
	}
	return nil
}

func SetupTestModeSymlinks(subDir string) error {
	// Here we assume build/download is in the same directory structure as the executable
	sourceBaseDir := filepath.Join("D:\\panda\\main_project\\build\\download", subDir)
	// Target directory uses different main directories based on operating system
	var mainDir string
	switch runtime.GOOS {
	case "windows":
		mainDir = "D:\\pi_test"
	case "darwin": // macOS
		mainDir = "/Users/Shared/pi_test"
	default:
		// Other operating systems use default path
		mainDir = filepath.Join(".", "pi_test")
	}
	destBaseDir := filepath.Join(mainDir, "download", subDir)
	if _, err := os.Stat(sourceBaseDir); err != nil {
		common.Log.Errorf("Source directory does not exist: %v", err)
		return fmt.Errorf("source directory does not exist: %v", err)
	}
	// Check if target directory already exists
	if _, err := os.Stat(destBaseDir); err == nil {
		common.Log.Infof("Test mode: target directory %s already exists, skipping symlink creation\n", destBaseDir)
		return nil
	} else if !os.IsNotExist(err) {
		// If other errors occur, return error message
		return fmt.Errorf("failed to check target directory existence: %v", err)
	}
	common.Log.Infof("Test mode: setting symlink from %s to %s\n", sourceBaseDir, destBaseDir)
	return CreateSymlinkForDependencies(sourceBaseDir, destBaseDir)
}

// GetProjectRoot gets project root directory
func GetProjectRoot() (string, error) {
	// Get current working directory
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}

	// Try to find directory containing go.mod or specific files as root directory
	current := cwd
	for {
		// Check if go.mod or other marker files exist
		if _, err := os.Stat(filepath.Join(current, "go.mod")); err == nil {
			return current, nil
		}
		if _, err := os.Stat(filepath.Join(current, "main.go")); err == nil {
			return current, nil
		}

		// Move up one directory
		parent := filepath.Dir(current)
		if parent == current {
			// Reached file system root directory
			return cwd, nil // Return current working directory as fallback
		}
		current = parent
	}
}
