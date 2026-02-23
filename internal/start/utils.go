package start

import (
	"embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"pi/internal/common"
	"pi/internal/utils"
	"runtime"
	"time"
)

// RunPiUpdate checks if pi_update has run today, handles pi_update_new.exe replacement, and runs pi_update.exe
func RunPiUpdate(commandPath string) error {
	// Check if we've run pi_update today
	if utils.HasCheckedForUpdatesToday(commandPath) {
		return nil
	}

	// Select executable name based on OS
	piUpdateName := "pi_update.exe"
	piUpdateNewName := "pi_update_new.exe"
	if runtime.GOOS != "windows" {
		piUpdateName = "pi_update"
		piUpdateNewName = "pi_update_new"
	}

	piUpdatePath := filepath.Join(commandPath, piUpdateName)
	piUpdateNewPath := filepath.Join(commandPath, piUpdateNewName)

	newExists, err := utils.Exists(piUpdateNewPath)
	if err != nil {
		return fmt.Errorf("failed to check %s existence: %w", piUpdateNewName, err)
	}

	if newExists {
		// Delete old pi_update if it exists
		if oldExists, _ := utils.Exists(piUpdatePath); oldExists {
			if err := os.Remove(piUpdatePath); err != nil {
				return fmt.Errorf("failed to delete old %s: %w", piUpdateName, err)
			}
			common.Log.Infof("Deleted old %s\n", piUpdateName)
		}

		// Rename pi_update_new to pi_update
		if err := os.Rename(piUpdateNewPath, piUpdatePath); err != nil {
			return fmt.Errorf("failed to rename %s: %w", piUpdateNewName, err)
		}
		common.Log.Infof("Renamed %s to %s\n", piUpdateNewName, piUpdateName)
	}

	_, _ = RunCommond(commandPath, piUpdateName, true)

	// Update run log
	_ = os.WriteFile(utils.GetRunLogPath(commandPath),
		[]byte(time.Now().Format("2006-01-02")), 0644)

	return nil
}

func RunCommond(commandPath, name string, isRun bool, args ...string) (*exec.Cmd, error) {
	piMainPath := filepath.Join(commandPath, name)
	cmd := exec.Command(piMainPath, args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if isRun {
		return cmd, cmd.Run()
	} else {
		return cmd, cmd.Start()
	}
}

// ExtractEmbeddedFiles extracts embedded files to the specified directory
func ExtractEmbeddedFiles(resources embed.FS, targetDir string) (bool, error) {
	// Select executable names based on OS
	piMainName := "pi_main.exe"
	piUpdateName := "pi_update.exe"
	if runtime.GOOS != "windows" {
		piMainName = "pi_main"
		piUpdateName = "pi_update"
	}

	// Check if directory or any file doesn't exist
	piMainPath := filepath.Join(targetDir, piMainName)
	piUpdatePath := filepath.Join(targetDir, piUpdateName)
	versionPath := filepath.Join(targetDir, "version.json")

	dirExists, err := utils.Exists(targetDir)
	if err != nil {
		return false, fmt.Errorf("failed to check directory existence: %w", err)
	}

	mainExists, err := utils.Exists(piMainPath)
	if err != nil {
		return false, fmt.Errorf("failed to check %s existence: %w", piMainName, err)
	}

	updateExists, err := utils.Exists(piUpdatePath)
	if err != nil {
		return false, fmt.Errorf("failed to check %s existence: %w", piUpdateName, err)
	}

	versionExists, err := utils.Exists(versionPath)
	if err != nil {
		return false, fmt.Errorf("failed to check version.json existence: %w", err)
	}

	if !dirExists || !mainExists || !updateExists || !versionExists {
		common.Log.Infof("Creating directory %s...\n", targetDir)
		utils.PrintInfoN("Pi init")
		err := os.MkdirAll(targetDir, 0755)
		if err != nil {
			return false, fmt.Errorf("failed to create directory: %w", err)
		}

		// Extract pi_main
		common.Log.Infof("Extracting %s...\n", piMainName)
		piMainData, err := resources.ReadFile("resources/" + piMainName)
		if err != nil {
			return false, fmt.Errorf("failed to read pi_main: %w", err)
		}
		piMainPath := filepath.Join(targetDir, piMainName)
		err = os.WriteFile(piMainPath, piMainData, 0755)
		if err != nil {
			return false, fmt.Errorf("failed to write %s: %w", piMainName, err)
		}

		// Extract pi_update
		common.Log.Infof("Extracting %s...\n", piUpdateName)
		piUpdateData, err := resources.ReadFile("resources/" + piUpdateName)
		if err != nil {
			return false, fmt.Errorf("failed to read pi_update: %w", err)
		}
		piUpdatePath := filepath.Join(targetDir, piUpdateName)
		err = os.WriteFile(piUpdatePath, piUpdateData, 0755)
		if err != nil {
			return false, fmt.Errorf("failed to write %s: %w", piUpdateName, err)
		}

		// Extract version.json
		common.Log.Infof("Extracting version.json...\n")
		versionData, err := resources.ReadFile("resources/version.json")
		if err != nil {
			return false, fmt.Errorf("failed to read version.json: %w", err)
		}
		versionPath := filepath.Join(targetDir, "version.json")
		err = os.WriteFile(versionPath, versionData, 0644)
		if err != nil {
			return false, fmt.Errorf("failed to write version.json: %w", err)
		}
		return true, nil
	}
	return false, nil
}
