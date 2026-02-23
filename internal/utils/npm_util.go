package utils

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"pi/internal/common"
	"runtime"
	"strings"
)

// NPMUtil provides npm-related utility functions

// EnsureInstallPackageManager installs package manager
// packageManager: Package manager name (npm, yarn, pnpm)
// version: Version number ("latest" means latest version)
// dir: Project directory
// returns: Possible error
func EnsureInstallPackageManager(packageManager, version, dir string) (bool, error) {
	// Check if package manager is already installed
	installedVersion, err := GetPackageManagerVersion(packageManager, dir)
	if err == nil && (installedVersion == version || version == common.LatestVersion) {
		packageManagerName := CapitalizeFirstLetter(packageManager)
		PrintInstall(packageManagerName, installedVersion)
		return false, nil
	}
	if version == common.LatestVersion {
		err = npmInstallG(packageManager)
		if err != nil {
			return false, err
		}
		installedVersion, err := GetPackageManagerVersion(packageManager, dir)
		if err != nil {
			return false, err
		} else {
			PrintJustInstall(packageManager, installedVersion)
		}
	} else {
		// Install specified version of package manager using corepack (project level)
		err = installPackageManagerWithCorepack(packageManager, version, dir)
		if err != nil {
			return false, err
		} else {
			PrintJustInstall(packageManager, version)
		}
	}
	return true, nil
}

// installPackageManagerWithCorepack installs specified version of package manager using corepack (project level)
func installPackageManagerWithCorepack(packageManager string, version string, dir string) error {
	return installWithCorepack(packageManager, version, dir)
}

// ExtractLibNameFromScopedPackage extracts library name from scoped package name, e.g., extracts "next" from "@next/mdx"
func ExtractLibNameFromScopedPackage(packageName string) string {
	if strings.HasPrefix(packageName, "@") {
		if parts := strings.SplitN(packageName, "/", 2); len(parts) > 0 {
			return strings.TrimPrefix(parts[0], "@")
		}
	}
	return packageName
}

func npmInstallG(packageManager string) error {
	// Choose appropriate global directory based on system type
	globalDir := getGlobalCorepackDir()
	return installWithCorepack(packageManager, common.LatestVersion, globalDir)
}

// getGlobalCorepackDir returns appropriate global corepack directory based on system type
func getGlobalCorepackDir() string {
	switch runtime.GOOS {
	case "windows":
		// Windows system uses user home directory
		if homeDir := os.Getenv("USERPROFILE"); homeDir != "" {
			return homeDir
		}
	case "linux", "darwin":
		// Linux and macOS systems use user home directory
		if homeDir := os.Getenv("HOME"); homeDir != "" {
			return homeDir
		}
	}
	// Default to current directory
	return "."
}

// installWithCorepack is a generic function to install package managers using corepack
func installWithCorepack(packageManager string, version string, dir string) error {
	// For pnpm and yarn, install using corepack
	if packageManager == common.PNPM || packageManager == common.YARN {
		if version == common.LatestVersion {
			common.Log.Infof("Installing %s using corepack\n", packageManager)
		} else {
			common.Log.Infof("Installing %s@%s using corepack\n", packageManager, version)
		}

		_, err := ExecuteCommandWithRealtimeOutput("npm", []string{"install", "-g", "corepack"}, dir)
		if err != nil {
			common.Log.Warningf("Failed to install corepack: %v, trying to use corepack command directly\n", err)
		}

		versionStr := version

		var installCmd []string
		installCmd = []string{"prepare", packageManager + "@" + versionStr, "--activate"}
		_, err = ExecuteCommandWithRealtimeOutput("corepack", installCmd, dir)
		if err != nil {
			common.Log.Errorf("Failed to install using corepack command: %v, trying to install directly with npm\n", err)
			return installWithNPM(packageManager, version)
		}
		return nil
	}

	// Other package managers use npm installation
	return errors.New("unexpected package manager")
}

// installWithNPM installs package manager using npm
// packageManager: Package manager name
// version: Version number
// returns: Possible error
func installWithNPM(packageManager, version string) error {
	installCmd := []string{"install", "-g", packageManager}
	if version != common.LatestVersion {
		installCmd = append(installCmd, "@"+version)
	}
	_, err := ExecuteCommandWithRealtimeOutput("npm", installCmd, ".")
	if err != nil {
		return fmt.Errorf("failed to install %s: %v", packageManager, err)
	}
	return nil
}

// GetPackageManagerVersion gets package manager version
// packageManager: Package manager name
// returns: Version number and possible error
func GetPackageManagerVersion(packageManager string, dir string) (string, error) {
	versionOutput, err := ExecuteCommandQuietly(packageManager, []string{"--version"}, dir)
	if err != nil {
		return "", err
	}

	// If there are multiple lines of output, get the last non-empty line
	lines := strings.Split(versionOutput, "\n")
	var lastNonEmptyLine string
	for i := len(lines) - 1; i >= 0; i-- {
		trimmedLine := strings.TrimSpace(lines[i])
		if trimmedLine != "" {
			lastNonEmptyLine = trimmedLine
			break
		}
	}

	// If no non-empty line is found, use the original output
	if lastNonEmptyLine == "" {
		lastNonEmptyLine = strings.TrimSpace(versionOutput)
	}

	version := lastNonEmptyLine
	version = strings.TrimPrefix(version, "v") // 移除可能的 'v' 前缀
	return version, nil
}

// SetupChinaMirrors sets up mirrors for users in China
// packageManager: Package manager name
// projectDir: Project directory
func SetupChinaMirrors(packageManager, projectDir string) bool {
	registry := "https://registry.npmmirror.com"
	currentRegistry := GetPackageManagerConfig(packageManager, "registry", projectDir)
	if currentRegistry == registry {
		common.Log.Infof("%s mirror is already configured as: %s\n", packageManager, registry)
		return false
	}

	if packageManager == "npm" {
		ExecuteCommandQuietly("npm", []string{"config", "set", "registry", registry, "--location=project"}, projectDir)
		// ExecuteCommandQuietly("npm", []string{"config", "set", "sass_binary_site", "https://npmmirror.com/mirrors/node-sass/", "--location=project"}, ".")
		// ExecuteCommandQuietly("npm", []string{"config", "set", "phantomjs_cdnurl", "https://npmmirror.com/mirrors/phantomjs/", "--location=project"}, ".")
		// ExecuteCommandQuietly("npm", []string{"config", "set", "electron_mirror", "https://npmmirror.com/mirrors/electron/", "--location=project"}, ".")
		// ExecuteCommandQuietly("npm", []string{"config", "set", "chromedriver_cdnurl", "https://npmmirror.com/mirrors/chromedriver/", "--location=project"}, ".")
		// ExecuteCommandQuietly("npm", []string{"config", "set", "cypress_binary_install_alternative_mirror", "https://npmmirror.com/mirrors/cypress/", "--location=project"}, ".")
	} else if packageManager == "yarn" {
		// Set yarn mirror
		ExecuteCommandQuietly("yarn", []string{"config", "set", "registry", registry}, projectDir)
	} else if packageManager == "pnpm" {
		// Set pnpm mirror
		ExecuteCommandQuietly("pnpm", []string{"config", "set", "registry", registry}, projectDir)
	}

	common.Log.Infof("Set up %s mirror for users in China: %s\n", packageManager, registry)
	return true
}

// GetPackageManagerConfig gets package manager configuration value
// packageManager: Package manager name
// key: Configuration key
// projectDir: Project directory
// returns: Configuration value (if multiple lines of output, only returns the last non-empty line)
func GetPackageManagerConfig(packageManager, key, projectDir string) string {
	var output string
	if packageManager == "npm" {
		output, _ = ExecuteCommandQuietly("npm", []string{"config", "get", key, "--location=project"}, projectDir)
	} else if packageManager == "yarn" {
		output, _ = ExecuteCommandQuietly("yarn", []string{"config", "get", key}, projectDir)
	} else if packageManager == "pnpm" {
		output, _ = ExecuteCommandQuietly("pnpm", []string{"config", "get", key}, projectDir)
	} else {
		return ""
	}

	// If there are multiple lines of output, only get the last non-empty line
	lines := strings.Split(output, "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		trimmedLine := strings.TrimSpace(lines[i])
		if trimmedLine != "" {
			return trimmedLine
		}
	}

	return strings.TrimSpace(output)
}

// UpdateExampleDependencies updates example project dependencies, replacing remote dependencies with local dependencies
// exampleDir: Example project directory
// packagesDir: Local package directory
// returns: Possible error
// GetScopedLibNames extracts all library names starting with @ and their corresponding folders from packagesDir
func GetScopedLibNames(packagesDir string) (map[string]string, error) {
	scopedLibs := make(map[string]string)

	// Read all first-level directories in packages directory
	entries, err := os.ReadDir(packagesDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read packages directory: %v", err)
	}

	// Traverse each first-level directory
	for _, entry := range entries {
		if entry.IsDir() {
			// Build package.json path
			packageJsonPath := filepath.Join(packagesDir, entry.Name(), "package.json")
			if FileExists(packageJsonPath) {
				// Read package.json content
				content, err := os.ReadFile(packageJsonPath)
				if err == nil {
					var packageJson map[string]interface{}
					if err := json.Unmarshal(content, &packageJson); err == nil {
						// Extract name field
						if name, ok := packageJson["name"].(string); ok {
							// Check if starts with @
							if strings.HasPrefix(name, "@") {
								scopedLibs[name] = filepath.Join(packagesDir, entry.Name())
							}
						}
					}
				}
			}
		}
	}
	if len(scopedLibs) == 0 {
		return nil, fmt.Errorf("no scoped libs found in packages directory: %s", packagesDir)
	}

	// Extract library name from first element
	var firstLibName string
	for libName := range scopedLibs {
		firstLibName = libName
		break
	}
	var packageName = ExtractLibNameFromScopedPackage(firstLibName)
	for _, entry := range entries {
		if entry.IsDir() {
			// Build package.json path
			packageJsonPath := filepath.Join(packagesDir, entry.Name(), "package.json")
			if FileExists(packageJsonPath) {
				// Read package.json content
				content, err := os.ReadFile(packageJsonPath)
				if err == nil {
					var packageJson map[string]interface{}
					if err := json.Unmarshal(content, &packageJson); err == nil {
						// Extract name field
						if name, ok := packageJson["name"].(string); ok {
							// Check if starts with @
							if name == packageName {
								scopedLibs[name] = filepath.Join(packagesDir, entry.Name())
								break
							}
						}
					}
				}
			}
		}
	}

	return scopedLibs, nil
}

func UpdateExampleDependencies(exampleDir, packagesDir string) (bool, error) {
	// Extract all library names starting with @ and their corresponding folders from packagesDir
	scopedLibs, err := GetScopedLibNames(packagesDir)
	if err != nil {
		common.Log.Warningf("Failed to get scoped lib names: %v\n", err)
	}
	common.Log.Infof("Found scoped libs: %v\n", scopedLibs)

	// Read package.json file of example project
	packageJsonPath := filepath.Join(exampleDir, "package.json")
	if !FileExists(packageJsonPath) {
		return false, fmt.Errorf("package.json not found in example directory: %s", exampleDir)
	}

	// Read package.json content
	content, err := os.ReadFile(packageJsonPath)
	if err != nil {
		return false, fmt.Errorf("failed to read package.json: %v", err)
	}

	// Parse package.json
	var packageJson map[string]interface{}
	if err := json.Unmarshal(content, &packageJson); err != nil {
		return false, fmt.Errorf("failed to parse package.json: %v", err)
	}

	// Check and update dependencies
	if dependencies, ok := packageJson["dependencies"].(map[string]interface{}); ok {
		updated := updateDependencies(dependencies, exampleDir, scopedLibs)
		if updated {
			// Write back updated package.json
			updatedContent, err := json.MarshalIndent(packageJson, "", "  ")
			if err != nil {
				return false, fmt.Errorf("failed to marshal updated package.json: %v", err)
			}
			if err := os.WriteFile(packageJsonPath, updatedContent, 0644); err != nil {
				return false, fmt.Errorf("failed to write updated package.json: %v", err)
			}
			common.Log.Infof("Updated dependencies in package.json\n")
			return true, nil
		}
	}

	return false, nil
}

// updateDependencies updates dependencies, replacing remote dependencies with local dependencies
// dependencies: Dependency mapping
// exampleDir: Example project directory
// packagesDir: Local package directory
// scope: Main project scope
// scopedLibNames: Library names starting with @ extracted from packagesDir
// returns: Whether there are updates
func updateDependencies(dependencies map[string]interface{}, exampleDir string, scopedLibNames map[string]string) bool {
	updated := false
	for depName, depVersion := range dependencies {
		common.Log.Errorf("Checking dependency: %s, version: %v\n", depName, depVersion)
		// Check if it's a remote dependency (not a local path)
		if versionStr, ok := depVersion.(string); ok {
			if !strings.HasPrefix(versionStr, "./") &&
				!strings.HasPrefix(versionStr, "../") &&
				!strings.HasPrefix(versionStr, "/") {
				// Check if the dependency is in scopedLibNames
				for libName, dirName := range scopedLibNames {
					if depName == libName {
						// Calculate relative path
						relPath, err := filepath.Rel(exampleDir, dirName)
						if err != nil {
							common.Log.Warningf("Failed to calculate relative path: %v\n", err)
							continue
						}
						// Convert path to use forward slashes (npm expected format)
						relPath = strings.ReplaceAll(relPath, "\\", "/")
						// Update dependency to local path
						dependencies[depName] = relPath
						updated = true
						common.Log.Infof("Updated dependency %s to local path: %s\n", depName, relPath)
						break
					}
				}
			}
		}
	}
	return updated
}

// GuessRunUrl guesses run URL based on run command
// runCommand: Run command
// returns: Guessed run URL
func GuessRunUrl(runCommand string) string {
	// Default port
	defaultPort := "3000"

	// Check default ports for common frameworks
	switch {
	case strings.Contains(runCommand, "angular") || strings.Contains(runCommand, "ng serve"):
		return "http://localhost:4200"
	case strings.Contains(runCommand, "vue") || strings.Contains(runCommand, "vite"):
		return "http://localhost:5173"
	case strings.Contains(runCommand, "react") || strings.Contains(runCommand, "create-react-app"):
		return "http://localhost:3000"
	case strings.Contains(runCommand, "next"):
		return "http://localhost:3000"
	case strings.Contains(runCommand, "nest"):
		return "http://localhost:3000"
	case strings.Contains(runCommand, "express"):
		return "http://localhost:3000"
	case strings.Contains(runCommand, "svelte"):
		return "http://localhost:5173"
	case strings.Contains(runCommand, "solid"):
		return "http://localhost:3000"
	default:
		return "http://localhost:" + defaultPort
	}
}

// GetRunScript gets appropriate run script command from package.json
// projectDir: Project directory
// returns: Script command name (e.g., "start", "dev", etc.)
func GetRunScript(projectDir string) string {
	packageJsonPath := filepath.Join(projectDir, "package.json")
	if !FileExists(packageJsonPath) {
		return "start" // Default to start
	}

	content, err := os.ReadFile(packageJsonPath)
	if err != nil {
		return "start" // Return default value on read failure
	}

	var packageJson map[string]interface{}
	if err := json.Unmarshal(content, &packageJson); err != nil {
		return "start" // Return default value on parse failure
	}

	if scripts, ok := packageJson["scripts"].(map[string]interface{}); ok {
		// Priority order for script commands to check
		priorityScripts := []string{
			"start",
			"dev",
			"serve",
			"develop",
			"run",
		}

		for _, scriptName := range priorityScripts {
			if _, exists := scripts[scriptName]; exists {
				return scriptName
			}
		}
	}

	return "start" // Return default value when no suitable script found
}

// BuildRunCommand builds cross-platform run command
// dir: Run directory
// cmd: Command (e.g., npm, yarn, pnpm)
// script: Script name (e.g., start, dev)
// returns: Cross-platform run command
func BuildRunCommand(dir, cmd, script string) string {
	if dir == "" {
		return cmd + " run " + script
	}

	// Build different commands based on operating system
	if runtime.GOOS == "windows" {
		// Windows command format
		return "cd \"" + dir + "\" ; " + cmd + " run " + script
	} else {
		// Unix-like system command format
		return "cd \"" + dir + "\" && " + cmd + " run " + script
	}
}
