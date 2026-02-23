package java_main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"pi/internal/common"
	"pi/internal/utils"
)

// No need to define separate struct, directly use JavaConfigStatus from common package

// JavaInstallationStatus represents Java installation status struct (only used for return value)
type JavaInstallationStatus struct {
	IsConfigured      bool   `json:"is_configured"`
	ConfigPath        string `json:"config_path,omitempty"`
	NeededJavaBinPath string `json:"needed_java_bin_path,omitempty"`
	JavaHome          string `json:"java_home,omitempty"`
	NeedGradleCof     bool   `json:"need_gradle_conf,omitempty"`
}

// CheckJavaInstallation checks Java installation status
// Accepts JavaInfo parameter, returns installation status and possible error
// Checks if there is an available Java command in the system and infers version from installation directory
func checkSystemJavaCommand(javaVersion string) (string, string, error) {
	common.Log.Infof("Checking Java command in system and inferring version from installation directory\n")

	// Try to get installation path from JAVA_HOME
	javaHome := os.Getenv("JAVA_HOME")
	var javaPath string

	if javaHome == "" {
		// If JAVA_HOME is not set, try to find java executable from PATH and deduce
		common.Log.Infof("JAVA_HOME not set, trying to find java executable from PATH\n")
		path, err := exec.LookPath("java")
		if err != nil {
			return "", "", err
		}
		javaPath = path
		// Usually java executable is in bin directory, so two levels up is Java root directory
		javaHome = filepath.Dir(filepath.Dir(path))
	} else {
		// If JAVA_HOME is set, use it
		common.Log.Infof("Using JAVA_HOME: %s\n", javaHome)
		// Build path to java executable
		javaPath = filepath.Join(javaHome, "bin", "java")
		// Add .exe extension on Windows
		if strings.Contains(strings.ToLower(os.Getenv("OS")), "windows") {
			javaPath = javaPath + ".exe"
		}
		// Verify java executable exists
		if _, err := os.Stat(javaPath); os.IsNotExist(err) {
			return "", "", err
		}
	}
	common.Log.Infof("Found Java installation path: %s\n", javaHome)
	return checkJavaInstallationAtPath(javaHome, javaVersion)
}

func CheckJavaInstallation(javaVersion string, rootDir string) (*JavaInstallationStatus, error) {
	// Default return unconfigured status
	status := &JavaInstallationStatus{
		IsConfigured:  false,
		ConfigPath:    "",
		NeedGradleCof: false,
	}
	// New check: Find org.gradle.java.home configuration in gradle.properties file
	common.Log.Infof("check gradle.properties file...\n")
	gradleJavaHome := findJavaHomeInGradleProperties(rootDir)
	if gradleJavaHome != "" {
		common.Log.Infof("gradle.properties find java conf: %s\n", gradleJavaHome)
		// Check if this path meets Java version requirements
		if _, installedVersion, err := checkJavaInstallationAtPath(gradleJavaHome, javaVersion); err == nil && installedVersion != "" {
			common.Log.Infof("gradle.properties find java conf: %s\n", gradleJavaHome)
			status.IsConfigured = true
			status.ConfigPath = gradleJavaHome
			utils.AddJavaHomeToCmdExtra(gradleJavaHome)
			status.JavaHome = gradleJavaHome
			status.NeededJavaBinPath = filepath.Join(gradleJavaHome, "bin")
			return status, nil
		} else {
			status.NeedGradleCof = true
			common.Log.Infof("gradle.properties find java conf: %s, not match java version: %s\n", gradleJavaHome, javaVersion)
		}
	} else {
		status.NeedGradleCof = true
	}
	common.Log.Infof("check Java command\n")
	path, installedVersion, _ := checkSystemJavaCommand(javaVersion)

	if installedVersion != "" {
		common.Log.Infof("exist java command: %s\n", path)
		status.IsConfigured = true
		utils.AddJavaHomeToCmdExtra(path)
		status.JavaHome = path
		status.NeededJavaBinPath = filepath.Join(path, "bin")
		return status, nil
	}

	// Step 2: If no suitable Java version in system, scan standard installation paths
	common.Log.Infof("start scan standard java install path...\n")
	javaPaths := getStandardJavaPaths()

	// Check each possible installation path
	for _, path := range javaPaths {
		// First check if the path itself is a valid Java installation
		if path, installedVersion, err := checkJavaInstallationAtPath(path, javaVersion); err == nil && installedVersion != "" {
			common.Log.Infof("find java install: %s\n", path)
			status.IsConfigured = true
			status.ConfigPath = path
			javaBinPath := filepath.Join(path, "bin")
			if err != nil {
				common.Log.Errorf("set java env failed: %v, but find valid install\n", err)
				// Even if setting environment variable fails, still return found installation path
			}
			utils.AddJavaHomeToCmdExtra(path)
			status.JavaHome = path
			status.NeededJavaBinPath = javaBinPath
			return status, nil
		}
	}

	common.Log.Infof("not find java install: %s\n", javaVersion)
	return status, nil
}

// getDirectSubdirectories gets all direct subdirectories under a directory, including symlink directories
func getDirectSubdirectories(dirPath string) []string {
	var subdirs []string

	// Check if directory exists
	info, err := os.Stat(dirPath)
	if err != nil || !info.IsDir() {
		return subdirs
	}

	// Read directory contents
	dirEntries, err := os.ReadDir(dirPath)
	if err != nil {
		return subdirs
	}

	for _, entry := range dirEntries {
		entryPath := filepath.Join(dirPath, entry.Name())

		// Check if it's a regular directory
		if entry.IsDir() {
			subdirs = append(subdirs, entryPath)
		} else if utils.IsSymlinkFile(entryPath) {
			// Check if it's a symlink and links to a directory
			targetInfo, err := os.Stat(entryPath)
			if err == nil && targetInfo.IsDir() {
				subdirs = append(subdirs, entryPath)
			}
		}
	}
	return subdirs
}

func findJavaHomeInGradleProperties(rootDir string) string {
	return utils.FindUsefulFileProperties(rootDir, "gradle.properties", "org.gradle.java.home")
}

func getStandardJavaPaths() []string {
	var paths []string

	// 获取操作系统类型
	isWindows := strings.Contains(strings.ToLower(os.Getenv("OS")), "windows")
	if isWindows {
		userProfile := os.Getenv("USERPROFILE")
		if userProfile != "" {
			jdksPath := filepath.Join(userProfile, ".jdks")
			paths = append(paths, getDirectSubdirectories(jdksPath)...)
		}
	} else {
		// Unix/Linux/Mac系统标准路径
		paths = append(paths,
			"/usr/lib/jvm",
			"/Library/Java/JavaVirtualMachines",
			"/opt/java",
			"/usr/local/java",
		)

		// 添加用户目录下的JDK安装路径
		userHome := os.Getenv("HOME")
		if userHome != "" {
			jdksPath := filepath.Join(userHome, ".jdks")
			paths = append(paths, getDirectSubdirectories(jdksPath)...)
			paths = append(paths, getDirectSubdirectories("/usr/lib/jvm")...)
			paths = append(paths, getDirectSubdirectories("/Library/Java/JavaVirtualMachines")...)
		}
	}
	// 获取下载目录下的Java目录
	ownPath := getDirectSubdirectories(
		utils.GetDownloadDirectory("java"))

	// 在Mac系统上，需要对下载目录中的Java路径添加Contents/Home处理
	if utils.GetSystemType() == utils.Darwin {
		var processedPaths []string
		for _, path := range ownPath {
			// Check是否已经包含Contents/Home
			if !strings.Contains(strings.ToLower(path), "contents/home") {
				// 尝试添加Contents/Home并检查是否存在
				macPath := filepath.Join(path, "Contents", "Home")
				if _, err := os.Stat(macPath); err == nil {
					processedPaths = append(processedPaths, macPath)
				} else {
					processedPaths = append(processedPaths, path)
				}
			} else {
				processedPaths = append(processedPaths, path)
			}
		}
		paths = append(paths, processedPaths...)
	} else {
		paths = append(paths, ownPath...)
	}
	return paths
}

// checkJavaInstallationAtPath checks if a valid Java installation exists at the specified path, supports version range check
func checkJavaInstallationAtPath(path string, version string) (string, string, error) {
	// Check if path exists
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return "", "", nil // Path does not exist, not an error
	} else if err != nil {
		return "", "", err // Other errors
	}

	// Validate Java directory structure
	dirValid, err := checkJavaDirStructure(path)
	if err != nil || !dirValid {
		return "", "", err
	}

	// Get actual installed Java version
	installedVersion, _ := GetJavaVersionFromPath(path)

	// Validate if version is within specified range
	if installedVersion == version {
		common.Log.Infof("java version check pass: installed %s version\n", installedVersion)
		return path, installedVersion, nil
	}

	common.Log.Debugf("java version check fail: installed %s, need %s version\n", installedVersion, version)
	return "", "", nil
}

// checkJavaDirStructure validates if Java directory structure is complete
func checkJavaDirStructure(javaHome string) (bool, error) {
	common.Log.Infof("check java dir structure: %s\n", javaHome)

	// Check basic directory structure
	directories := []string{
		filepath.Join(javaHome, "bin"),
		filepath.Join(javaHome, "lib"),
		filepath.Join(javaHome, "jre"), // Some JDK versions include jre directory
	}

	// Check all required directories
	for _, dir := range directories {
		info, err := os.Stat(dir)
		if err != nil {
			// jre directory is not required for all JDK versions
			if !strings.Contains(dir, "jre") {
				common.Log.Debugf("java dir structure check fail: missing required dir: %s\n", dir)
				return false, fmt.Errorf("java dir structure check fail: missing required dir: %s", dir)
			}
			continue
		}
		if !info.IsDir() {
			common.Log.Debugf("java dir structure check fail: path is not dir: %s\n", dir)
			return false, fmt.Errorf("java dir structure check fail: path is not dir: %s", dir)
		}
	}

	// Check key executables
	executables := []string{
		filepath.Join(javaHome, "bin", "java"),
		filepath.Join(javaHome, "bin", "java.exe"),
		filepath.Join(javaHome, "bin", "javac"),
		filepath.Join(javaHome, "bin", "javac.exe"),
		filepath.Join(javaHome, "bin", "jar"),
		filepath.Join(javaHome, "bin", "jar.exe"),
	}

	// Check if at least one java and javac executable exists
	hasJavaExecutable := false

	for _, exec := range executables {
		fileInfo, err := os.Stat(exec)
		if err != nil {
			continue
		}

		// Check if file is executable (on Unix systems)
		if !strings.HasSuffix(exec, ".exe") {
			if fileInfo.Mode()&0111 == 0 {
				common.Log.Debugf("java dir structure check fail: file is not executable: %s\n", exec)
				continue
			}
		}

		// Mark found executables
		if strings.Contains(exec, "java") && !strings.Contains(exec, "javac") {
			hasJavaExecutable = true
		}
	}

	// Validate key executables exist
	if !hasJavaExecutable {
		common.Log.Debugf("java dir structure check fail: not found java executable file\n")
		return false, fmt.Errorf("java dir structure check fail: not found java executable file")
	}

	// javac may not exist in JRE but should exist in JDK
	// We don't强制要求 javac here because user may only have JRE installed

	// Check key library files
	libFiles := []string{
		filepath.Join(javaHome, "lib", "rt.jar"), // Java runtime library (older versions)
		filepath.Join(javaHome, "jmods"),         // JDK 9+ modular JMOD files directory
	}

	// Check if at least one key library file or directory exists
	hasLibFiles := false
	for _, lib := range libFiles {
		if _, err := os.Stat(lib); err == nil {
			hasLibFiles = true
			break
		}
	}

	// Check release file (JDK 9+)
	releaseFile := filepath.Join(javaHome, "release")
	if _, err := os.Stat(releaseFile); err == nil {
		hasLibFiles = true
	}

	if !hasLibFiles {
		common.Log.Debugf("java dir structure check fail: not found required lib file\n")
		// Don't return error as it might be some special Java distribution
	}

	common.Log.Infof("java dir structure check pass: %s\n", javaHome)
	return true, nil
}

// CheckFileExists checks if file exists
func CheckFileExists(filePath string) bool {
	_, err := os.Stat(filePath)
	return err == nil
}

// CreateDownloadDirectory creates download directory
func CreateDownloadDirectory(downloadPath string) error {
	common.Log.Infof("create download dir: %s\n", downloadPath)

	// Ensure directory exists
	if err := os.MkdirAll(downloadPath, 0755); err != nil {
		common.Log.Errorf("create download dir fail: %v\n", err)
		return fmt.Errorf("create download dir fail: %w", err)
	}

	common.Log.Infof("download dir create success: %s\n", downloadPath)
	return nil
}

// GetJavaVersionFromPath gets Java version from Java installation path
func GetJavaVersionFromPath(javaHome string) (string, error) {
	// First try to read from release file (JDK 9+)
	releaseFile := filepath.Join(javaHome, "release")
	if CheckFileExists(releaseFile) {
		content, err := os.ReadFile(releaseFile)
		if err == nil {
			contentStr := string(content)
			// Try to match JAVA_VERSION line
			javaVersionRegex := regexp.MustCompile(`JAVA_VERSION=\"(\d+(?:\.\d+)*)\"`)
			matches := javaVersionRegex.FindStringSubmatch(contentStr)
			if len(matches) > 1 {
				version := matches[1]
				// Only extract major version number
				versionParts := strings.Split(version, ".")
				if len(versionParts) > 0 {
					return versionParts[0], nil
				}
				return version, nil
			}
		}
	}

	// If unable to get releaseFile, directly determine as Java 8 version
	common.Log.Debugf("java dir structure check fail: not found release file, default java version is 8\n")
	return "8", nil
}

// CleanupInvalidPaths cleans up invalid paths
func CleanupInvalidPaths(paths []string) []string {
	var validPaths []string

	for _, path := range paths {
		// Skip empty paths
		if strings.TrimSpace(path) == "" {
			continue
		}

		// Check if path exists
		if _, err := os.Stat(path); err == nil {
			validPaths = append(validPaths, path)
		}
	}

	return validPaths
}
