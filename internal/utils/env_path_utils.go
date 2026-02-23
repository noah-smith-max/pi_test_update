package utils

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"pi/internal/common"
)

// IsPathInSystemPath checks if a path is in the system or user-level PATH (excluding temporary process-level PATH)
func IsPathInSystemPath(path string) bool {
	return IsValueInEnvironmentVariable("PATH", path)
}

// IsValueInEnvironmentVariable checks if a value is in the system or user-level specified environment variable
// key: Environment variable key
// value: Value to check
func IsValueInEnvironmentVariable(key, value string) bool {
	var values []string

	if runtime.GOOS == "windows" {
		// On Windows, read system and user-level environment variables from registry
		values = GetWindowsEnvironmentVariableValues(key)
	} else {
		// On Linux/macOS, read system and user-level environment variables from configuration files
		values = GetUnixEnvironmentVariableValues(key)
	}

	// For PATH variable, special handling is needed (split into paths)
	if key == "PATH" {
		// Normalize target path
		normalizedValue, err := filepath.Abs(value)
		if err != nil {
			normalizedValue = value
		}

		// Check if path is in system or user-level PATH
		for _, v := range values {
			if v == "" {
				continue
			}
			normalizedV, err := filepath.Abs(v)
			if err != nil {
				normalizedV = v
			}
			if normalizedV == normalizedValue {
				return true
			}
		}
	} else {
		// For other environment variables, directly check if value matches
		for _, v := range values {
			if v == value {
				return true
			}
		}
	}

	return false
}

// GetWindowsSystemPaths gets system and user-level PATH from Windows registry
func GetWindowsSystemPaths() []string {
	return GetWindowsEnvironmentVariableValues("PATH")
}

// GetWindowsEnvironmentVariableValues gets system and user-level specified environment variable values from Windows registry
func GetWindowsEnvironmentVariableValues(key string) []string {
	var values []string

	// Use PowerShell command to read system and user-level environment variables
	psScript := fmt.Sprintf(`
	# Get system-level %s
	$systemValue = [System.Environment]::GetEnvironmentVariable('%s', 'Machine')
	# Get user-level %s
	$userValue = [System.Environment]::GetEnvironmentVariable('%s', 'User')
	
	# Merge and return
	if ($systemValue) { $systemValue }
	if ($userValue) { $userValue }
	`, key, key, key, key)

	cmd := exec.Command("powershell.exe", "-Command", psScript)
	output, err := cmd.Output()
	if err != nil {
		common.Log.Errorf("Failed to get Windows environment variable %s: %v\n", key, err)
		return values
	}

	// Parse output
	outputStr := strings.TrimSpace(string(output))
	if outputStr != "" {
		// For PATH variable, split into paths
		if key == "PATH" {
			pathDelimiter := ";"
			for _, value := range strings.Split(outputStr, pathDelimiter) {
				if value != "" {
					values = append(values, strings.TrimSpace(value))
				}
			}
		} else {
			// For other variables, directly add value
			values = append(values, outputStr)
		}
	}

	return values
}

// GetUnixSystemPaths gets system and user-level PATH from Unix system configuration files
func GetUnixSystemPaths() []string {
	return GetUnixEnvironmentVariableValues("PATH")
}

// GetUnixEnvironmentVariableValues gets system and user-level specified environment variable values from Unix system configuration files
func GetUnixEnvironmentVariableValues(key string) []string {
	var values []string

	// Check system-level configuration files
	systemConfigFiles := []string{"/etc/environment", "/etc/profile", "/etc/bashrc", "/etc/zshrc"}
	for _, file := range systemConfigFiles {
		if _, err := os.Stat(file); err == nil {
			if content, err := os.ReadFile(file); err == nil {
				// Parse environment variable lines
				lines := strings.Split(string(content), "\n")
				for _, line := range lines {
					if strings.HasPrefix(strings.TrimSpace(line), key+"=") {
						// Extract environment variable value
						varValue := strings.TrimPrefix(strings.TrimSpace(line), key+"=")
						// Remove quotes
						varValue = strings.Trim(varValue, `"'`)
						// For PATH variable, split into paths
						if key == "PATH" {
							pathDelimiter := ":"
							for _, v := range strings.Split(varValue, pathDelimiter) {
								if v != "" {
									values = append(values, strings.TrimSpace(v))
								}
							}
						} else {
							// For other variables, directly add value
							values = append(values, strings.TrimSpace(varValue))
						}
					}
				}
			}
		}
	}

	// Check user-level configuration files
	userHome, err := os.UserHomeDir()
	if err == nil {
		userConfigFiles := []string{".bashrc", ".bash_profile", ".zshrc", ".profile"}
		for _, file := range userConfigFiles {
			filePath := filepath.Join(userHome, file)
			if _, err := os.Stat(filePath); err == nil {
				if content, err := os.ReadFile(filePath); err == nil {
					// Parse environment variable lines
					lines := strings.Split(string(content), "\n")
					for _, line := range lines {
						if strings.HasPrefix(strings.TrimSpace(line), key+"=") {
							// Extract environment variable value
							varValue := strings.TrimPrefix(strings.TrimSpace(line), key+"=")
							// Remove quotes
							varValue = strings.Trim(varValue, `"'`)
							// For PATH variable, split into paths
							if key == "PATH" {
								pathDelimiter := ":"
								for _, v := range strings.Split(varValue, pathDelimiter) {
									if v != "" {
										values = append(values, strings.TrimSpace(v))
									}
								}
							} else {
								// For other variables, directly add value
								values = append(values, strings.TrimSpace(varValue))
							}
						}
					}
				}
			}
		}
	}

	return values
}

// AddPathToSystem adds path to system PATH
func AddPathToSystem(path string) {
	AddEnvironmentVariable("PATH", path)
}

// AddEnvironmentVariable adds value to specified environment variable
// key: Environment variable key
// value: Value to add
// isPath: Whether it's a PATH variable (requires special handling for path separators)
func AddEnvironmentVariable(key, value string) {
	// First add to current process environment variables
	currentValue := os.Getenv(key)
	isPath := key == "PATH"
	if isPath {
		pathDelimiter := ";"
		if runtime.GOOS == "linux" || runtime.GOOS == "darwin" {
			pathDelimiter = ":"
		}
		newValue := value + pathDelimiter + currentValue
		os.Setenv(key, newValue)
	} else {
		os.Setenv(key, value)
	}

	// Permanently add to user environment variables
	if runtime.GOOS == "windows" {
		// On Windows, use PowerShell command to add value to user-level environment variables
		if err := AddWindowsUserEnvironmentVariable(key, value, isPath); err != nil {
			common.Log.Errorf("Failed to add %s to Windows user environment variables: %v\n", key, err)
			common.Log.Infof("Please manually add the following %s to your user environment variables:\n%s\n", key, value)
		} else {
			common.Log.Infof("Successfully added %s to Windows user environment variables: %s\n", key, value)
		}
	} else {
		// On Linux/macOS, modify user configuration files
		if err := AddUnixUserEnvironmentVariable(key, value, isPath); err != nil {
			common.Log.Errorf("Failed to add %s to Unix user environment variables: %v\n", key, err)
			common.Log.Infof("Please manually add the following %s to your shell configuration file:\n%s\n", key, value)
		} else {
			common.Log.Infof("Successfully added %s to Unix user environment variables: %s\n", key, value)
		}
	}
}

// AddWindowsUserPath adds path to user-level environment variables on Windows
func AddWindowsUserPath(path string) error {
	return AddWindowsUserEnvironmentVariable("PATH", path, true)
}

// AddWindowsUserEnvironmentVariable adds value to user-level environment variables on Windows
func AddWindowsUserEnvironmentVariable(key, value string, isPath bool) error {
	var psScript string

	if isPath && key == "PATH" {
		// Special handling for PATH variable
		psScript = fmt.Sprintf(`
		# Get current user-level %s
		$currentValue = [System.Environment]::GetEnvironmentVariable('%s', 'User')
		
		# Check if value already exists
		if ($currentValue -notlike '*%s*') {
			# Add new value
			$newValue = '%s;' + $currentValue
			# Set user-level %s
			[System.Environment]::SetEnvironmentVariable('%s', $newValue, 'User')
			# Also update current process %s
			[System.Environment]::SetEnvironmentVariable('%s', $newValue, 'Process')
			Write-Output '%s added successfully'
		} else {
			Write-Output '%s already exists'
		}
		`, key, key, value, value, key, key, key, key, key, key)
	} else {
		// Handling for other environment variables
		psScript = fmt.Sprintf(`
		# Set user-level %s
		[System.Environment]::SetEnvironmentVariable('%s', '%s', 'User')
		# Also update current process %s
		[System.Environment]::SetEnvironmentVariable('%s', '%s', 'Process')
		Write-Output '%s set successfully'
		`, key, key, value, key, key, value, key)
	}

	cmd := exec.Command("powershell.exe", "-Command", psScript)
	_, err := cmd.Output()
	return err
}

// AddUnixUserPath adds path to user-level environment variables on Linux/macOS
func AddUnixUserPath(path string) error {
	return AddUnixUserEnvironmentVariable("PATH", path, true)
}

// AddUnixUserEnvironmentVariable adds value to user-level environment variables on Linux/macOS
func AddUnixUserEnvironmentVariable(key, value string, isPath bool) error {
	// Get user home directory
	userHome, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	// Determine which configuration file to use
	configFiles := []string{".bashrc", ".bash_profile", ".zshrc", ".profile"}
	var targetFile string

	for _, file := range configFiles {
		filePath := filepath.Join(userHome, file)
		if _, err := os.Stat(filePath); err == nil {
			targetFile = filePath
			break
		}
	}

	// If no configuration file is found, use .bashrc
	if targetFile == "" {
		targetFile = filepath.Join(userHome, ".bashrc")
	}

	// Read configuration file content
	content, err := os.ReadFile(targetFile)
	if err != nil {
		return err
	}

	// Check if value already exists
	contentStr := string(content)
	var envLine string

	if isPath && key == "PATH" {
		envLine = fmt.Sprintf("export PATH=\"%s:$PATH\"", value)
	} else {
		envLine = fmt.Sprintf("export %s=\"%s\"", key, value)
	}

	if strings.Contains(contentStr, envLine) {
		return nil // Value already exists
	}

	// Add value to configuration file
	newContent := contentStr + "\n" + envLine + "\n"

	// Write to configuration file
	return os.WriteFile(targetFile, []byte(newContent), 0644)
}

// RemovePathFromSystemPath removes specified path from system PATH
// path: Path to remove
// returns: Possible error
func RemovePathFromSystemPath(path string) error {
	if runtime.GOOS == "windows" {
		return RemoveWindowsUserEnvironmentVariable("PATH", path)
	} else {
		// For Unix-like systems, we'd need to implement shell config file editing
		// This is more complex and may require different approaches for different shells
		common.Log.Warningf("Removing path from system PATH is not fully implemented for non-Windows systems\n")
		return nil
	}
}

// RemoveWindowsUserEnvironmentVariable removes specified value from Windows user environment variables
// key: Environment variable key
// value: Value to remove
// returns: Possible error
func RemoveWindowsUserEnvironmentVariable(key, value string) error {
	// Get current environment variable values
	currentValue := GetWindowsEnvironmentVariableValues(key)

	// Filter out the value to remove
	var newValue []string
	for _, v := range currentValue {
		if v != value {
			newValue = append(newValue, v)
		}
	}

	// If value hasn't changed, return directly
	if len(newValue) == len(currentValue) {
		return nil
	}

	// Set new environment variable value
	return AddWindowsUserEnvironmentVariable(key, strings.Join(newValue, ";"), false)
}
