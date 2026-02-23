package utils

import (
	"os"
	"path/filepath"
	"pi/internal/common"
	"strings"
)

func SearchMainGo(projectPath string) string {
	goWorkPath := filepath.Join(projectPath, "go.work")
	if _, err := os.Stat(goWorkPath); err == nil {
		content, err := os.ReadFile(goWorkPath)
		if err == nil {
			importPaths := parseGoWork(content, projectPath)
			for _, importPath := range importPaths {
				if mainGo := FindSubFile(importPath, "main.go"); mainGo != "" {
					common.Log.Errorf("Found main.go file: %v \n", mainGo)
					return mainGo
				}
			}
		}
	}

	foundMainGo := FindExampleFile(projectPath, "main.go")

	return foundMainGo
}

func FindExampleFile(projectPath string, fileName string) string {
	searchPaths := []string{
		filepath.Join(projectPath, "examples"),
		filepath.Join(projectPath, "sample"),
		filepath.Join(projectPath, "tests"),
		filepath.Join(projectPath, "cmd"),
		filepath.Join(projectPath, common.CreatedDefaultDirName),
		// projectPath,
	}

	featureDirs := []string{
		"helloworld",
		"hello-world",
	}

	var foundTarget string
	for _, searchPath := range searchPaths {
		if _, err := os.Stat(searchPath); os.IsNotExist(err) {
			continue
		}

		mainGoPath := filepath.Join(searchPath, fileName)
		if _, err := os.Stat(mainGoPath); err == nil {
			foundTarget = mainGoPath
			break
		}

		for _, featureDir := range featureDirs {
			featurePath := filepath.Join(searchPath, featureDir)
			if _, err := os.Stat(featurePath); os.IsNotExist(err) {
				continue
			}

			if mainGo := FindFile(featurePath, fileName); mainGo != "" {
				foundTarget = mainGo
				break
			}
		}

		// Check if there are directories starting with 01
		if foundTarget == "" {
			if mainGo := findIn01Directories(searchPath, fileName); mainGo != "" {
				foundTarget = mainGo
				break
			}
		}

		if foundTarget == "" {
			if mainGo := FindFile(searchPath, fileName); mainGo != "" {
				foundTarget = mainGo
				break
			}
		}

		if foundTarget != "" {
			break
		}
	}

	return foundTarget
}

// findIn01Directories searches for directories starting with 01
func findIn01Directories(searchPath, fileName string) string {
	entries, err := os.ReadDir(searchPath)
	if err != nil {
		return ""
	}

	for _, entry := range entries {
		if entry.IsDir() && len(entry.Name()) >= 2 && entry.Name()[:2] == "01" {
			dirPath := filepath.Join(searchPath, entry.Name())
			if mainGo := FindFile(dirPath, fileName); mainGo != "" {
				return mainGo
			}
		}
	}

	return ""
}

// findInOtherDirectories searches other directories under project root as fallback
func findInOtherDirectories(projectPath, fileName string, searchedPaths, ignoreDirs []string) string {
	// Merge searched directories and ignored directories into a single set
	var skipDirs = make(map[string]bool)
	for _, path := range searchedPaths {
		skipDirs[path] = true
	}
	for _, path := range ignoreDirs {
		skipDirs[path] = true
	}

	// Read all entries under project root directory
	entries, err := os.ReadDir(projectPath)
	if err != nil {
		return ""
	}

	// Traverse all entries
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		dirPath := filepath.Join(projectPath, entry.Name())

		// Skip already searched directories and ignored directories
		if skipDirs[dirPath] {
			continue
		}

		// Check if directory directly contains target file
		filePath := filepath.Join(dirPath, fileName)
		if _, err := os.Stat(filePath); err == nil {
			return filePath
		}

		// Recursively search this directory
		if mainGo := FindFile(dirPath, fileName); mainGo != "" {
			return mainGo
		}
	}

	return ""
}

// parseGoWork parses go.work file and returns all sub-project paths
func parseGoWork(content []byte, projectPath string) []string {
	var importPaths []string
	lines := strings.Split(string(content), "\n")
	inUseBlock := false

	for _, line := range lines {
		line = strings.TrimSpace(line)

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "//") || strings.HasPrefix(line, "#") {
			continue
		}

		// Skip go version and toolchain lines
		if strings.HasPrefix(line, "go ") || strings.HasPrefix(line, "toolchain ") {
			continue
		}

		// Check for use block start
		if strings.HasPrefix(line, "use (") {
			inUseBlock = true
			continue
		}

		// Check for use block end
		if inUseBlock && strings.Contains(line, ")") {
			inUseBlock = false
			continue
		}

		// Handle single-line use directive
		if strings.HasPrefix(line, "use ") && !strings.Contains(line, "(") {
			path := strings.TrimPrefix(line, "use ")
			path = strings.Trim(path, `"' `)
			path = resolvePath(path, projectPath)
			if path != "" {
				importPaths = append(importPaths, path)
			}
			continue
		}

		// Handle paths inside use block
		if inUseBlock {
			path := strings.Trim(line, `"' `)
			path = resolvePath(path, projectPath)
			if path != "" {
				importPaths = append(importPaths, path)
			}
		}
	}

	return importPaths
}

// resolvePath resolves relative path to absolute path
func resolvePath(path string, projectPath string) string {
	if path == "" {
		return ""
	}

	// Handle current directory
	if path == "." {
		return projectPath
	}

	// Handle relative paths
	if strings.HasPrefix(path, "./") || strings.HasPrefix(path, ".\\") {
		return filepath.Join(projectPath, path[2:])
	}

	// Handle absolute paths
	if filepath.IsAbs(path) {
		return path
	}

	// Default: treat as relative path
	return filepath.Join(projectPath, path)
}
