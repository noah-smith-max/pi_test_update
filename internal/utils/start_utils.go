package utils

import (
	"os"
	"path/filepath"
	"time"
)

// exists checks if a file or directory exists
func Exists(path string) (bool, error) {
	_, err := os.Stat(path)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}

// GetRunLogPath gets the path to the run log file
func GetRunLogPath(commandPath string) string {
	return filepath.Join(commandPath, "pi_update_run.log")
}

// HasCheckedForUpdatesToday checks if updates have been checked today
func HasCheckedForUpdatesToday(commandPath string) bool {
	runLogPath := GetRunLogPath(commandPath)
	today := time.Now().Format("2006-01-02")

	if data, err := os.ReadFile(runLogPath); err == nil {
		if string(data) == today {
			return true
		}
	}
	return false
}
