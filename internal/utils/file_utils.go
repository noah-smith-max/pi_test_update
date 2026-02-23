package utils

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"pi/internal/common"
	"strings"
)

// FindFile traverses directory to find main.go file
func FindFile(startPath, fileName string) string {
	var foundMainGo string

	err := filepath.Walk(startPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && filepath.Base(path) == fileName {
			foundMainGo = path
			return filepath.SkipDir
		}
		return nil
	})

	if err != nil {
		return ""
	}

	return foundMainGo
}

// FindSubFile only checks if the directory directly contains the specified file (not recursive into subdirectories)
// dirPath: directory path
// fileName: file name to find
// returns: returns the full path of the file if found, otherwise returns empty string
func FindSubFile(dirPath, fileName string) string {
	filePath := filepath.Join(dirPath, fileName)
	if _, err := os.Stat(filePath); err == nil {
		return filePath
	}
	return ""
}

// ProcessFileWithLineHandler processes each line of a file and generates a new file
// filePath: original file path
// lineHandler: function to process each line, returns the processed line
// returns: temporary file path containing updated content, and possible error
func ProcessFileWithLineHandler(filePath string, lineHandler func(line string) (string, bool, error)) (string, error) {
	// Open original file for reading
	file, err := os.Open(filePath)
	if err != nil {
		return "", fmt.Errorf("Failed to open file: %w", err)
	}
	defer file.Close()

	// Create a temporary file to write updated content
	tempFile, err := os.CreateTemp(filepath.Dir(filePath), "temp_*")
	if err != nil {
		return "", fmt.Errorf("Failed to create temporary file: %w", err)
	}
	tempFilePath := tempFile.Name()
	defer tempFile.Close()

	// Process file content line by line
	scanner := bufio.NewScanner(file)
	foundAndUpdated := false

	for scanner.Scan() {
		line := scanner.Text()
		newLine, updated, err := lineHandler(line)
		if err != nil {
			return "", err
		}
		if updated {
			foundAndUpdated = true
		}
		tempFile.WriteString(newLine + "\n")
	}

	// Check if there was an error during scanning
	if err := scanner.Err(); err != nil {
		return "", fmt.Errorf("Error reading file: %w", err)
	}

	// Check if any updates were made
	if !foundAndUpdated {
		return "", fmt.Errorf("No content to update found in the file")
	}

	return tempFilePath, nil
}

// ReplaceFile replaces a file, including backup functionality for the original file
// originalPath: original file path
// newFilePath: temporary file path containing updated content
// returns: possible error
func ReplaceFile(originalPath string, newFilePath string) error {
	// Backup original file
	backupPath := originalPath + ".backup"
	if err := os.Rename(originalPath, backupPath); err != nil {
		return fmt.Errorf("Failed to backup original file: %w", err)
	}

	// Rename temporary file to original file name
	if err := os.Rename(newFilePath, originalPath); err != nil {
		// If rename fails, try to restore original file
		os.Rename(backupPath, originalPath)
		return fmt.Errorf("Failed to write updated content to original file: %w", err)
	}

	// Delete backup file
	os.Remove(backupPath)

	return nil
}

// CreateTempFileWithContent creates a temporary file with specified content
// directory: directory for the temporary file
// prefix: prefix for the temporary file
// content: file content
// returns: temporary file path, and possible error
func CreateTempFileWithContent(directory string, prefix string, content string) (string, error) {
	tempFile, err := os.CreateTemp(directory, prefix)
	if err != nil {
		return "", fmt.Errorf("Failed to create temporary file: %w", err)
	}
	defer tempFile.Close()

	if _, err := tempFile.WriteString(content); err != nil {
		return "", fmt.Errorf("Failed to write to temporary file: %w", err)
	}

	return tempFile.Name(), nil
}

// FileExists checks if a file exists
// filePath: file path to check
// returns: whether the file exists
func FileExists(filePath string) bool {
	_, err := os.Stat(filePath)
	return !os.IsNotExist(err)
}

// CreateEmptyFile creates an empty file
// filePath: file path to create
// returns: possible error
func CreateEmptyFile(filePath string) error {
	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()
	return nil
}

// CreateGradleLockFiles creates .lck and .ok files in the specified Gradle extraction directory
// extractDir: Gradle extraction directory path
// returns: no return value, errors will be logged as warnings
func CreateGradleLockFiles(extractDir string) {
	// Get parent directory name of extractDir
	parentDirName := filepath.Base(filepath.Dir(extractDir))
	lckFilePath := filepath.Join(extractDir, parentDirName+".zip.lck")
	okFilePath := filepath.Join(extractDir, parentDirName+".zip.ok")

	// Create .lck file
	if err := CreateEmptyFile(lckFilePath); err != nil {
		common.Log.Warningf("Warning: Failed to create .lck file: %v\n", err)
	}

	// Create .ok file
	if err := CreateEmptyFile(okFilePath); err != nil {
		common.Log.Warningf("Warning: Failed to create .ok file: %v\n", err)
	}
}

// DeleteFile deletes a file or directory
// filePath: file or directory path to delete
// returns: possible error
func DeleteFile(filePath string) error {
	if !FileExists(filePath) {
		common.Log.Infof("File does not exist: %s\n", filePath)
		return nil
	}

	err := os.RemoveAll(filePath)
	if err != nil {
		common.Log.Errorf("Failed to delete file: %v\n", err)
		return err
	}

	common.Log.Infof("Successfully deleted file: %s\n", filePath)
	return nil
}

// CopyFile copies file from source directory to target directory
// sourceDir: Source directory path
// targetDir: Target directory path
// fileName: File name to copy
// appName: Application name (for logging)
// returns: Possible error
func CopyFile(sourceDir, targetDir, fileName, appName string) error {
	sourcePath := filepath.Join(sourceDir, fileName)
	targetPath := filepath.Join(targetDir, fileName)

	// Check if source file exists
	if !FileExists(sourcePath) {
		common.Log.Errorf("Source file does not exist: %s\n", sourcePath)
		return fmt.Errorf("source file does not exist: %s", sourcePath)
	}

	// Check if target file already exists
	if FileExists(targetPath) {
		common.Log.Infof("File %s already exists at %s\n", fileName, targetPath)
		PrintInfo(appName, "Already Configured")
		return nil
	}

	// Read source file content
	sourceContent, err := os.ReadFile(sourcePath)
	if err != nil {
		common.Log.Errorf("Failed to read source file: %v\n", err)
		return fmt.Errorf("failed to read source file: %w", err)
	}

	// Write target file
	if err := os.WriteFile(targetPath, sourceContent, 0644); err != nil {
		common.Log.Errorf("Failed to write target file: %v\n", err)
		return fmt.Errorf("failed to write target file: %w", err)
	}

	common.Log.Infof("Successfully copied %s from %s to %s\n", fileName, sourcePath, targetPath)
	PrintInfo(appName, "Just Configured")

	return nil
}

func CopyFileSi(sourceFile, targetFile string) error {
	// Check if source file exists
	if !FileExists(sourceFile) {
		common.Log.Errorf("Source file does not exist: %s\n", sourceFile)
		return fmt.Errorf("source file does not exist: %s", sourceFile)
	}

	// Check if target file already exists
	if FileExists(targetFile) {
		common.Log.Infof("File %s already exists\n", targetFile)
		return nil
	}

	// Read source file content
	sourceContent, err := os.ReadFile(sourceFile)
	if err != nil {
		common.Log.Errorf("Failed to read source file: %v\n", err)
		return fmt.Errorf("failed to read source file: %w", err)
	}

	// Write target file
	if err := os.WriteFile(targetFile, sourceContent, 0644); err != nil {
		common.Log.Errorf("Failed to write target file: %v\n", err)
		return fmt.Errorf("failed to write target file: %w", err)
	}
	return nil
}

// EnsureFileContainsLine ensures file exists and contains specified line
// filePath: File path
// line: Line to ensure exists
// marker: Marker string, add after marker line if not exists (add to end if empty)
// returns: Whether line was added, possible error
func EnsureFileContainsLine(filePath, key, splitMarker, value, marker string) (bool, error) {
	var content string
	line := fmt.Sprintf("%s%s%s", key, splitMarker, value)
	subLine := fmt.Sprintf("%s%s", key, splitMarker)
	// Check if file exists
	if FileExists(filePath) {
		// Read file content
		fileContent, err := os.ReadFile(filePath)
		if err != nil {
			common.Log.Errorf("Failed to read file: %v\n", err)
			return false, fmt.Errorf("failed to read file: %w", err)
		}
		content = string(fileContent)
	}

	// Check if line already exists
	if strings.Contains(content, line) {
		common.Log.Infof("Line already exists in file: %s\n", filePath)
		return false, nil
	}

	if strings.Contains(content, subLine) {
		// Key exists but value is different, need to replace
		common.Log.Infof("Key exists with different value in file: %s\n", filePath)
		// Replace existing line
		lines := strings.Split(content, "\n")
		newLines := []string{}
		for _, l := range lines {
			if strings.Contains(l, subLine) {
				// Replace with new line
				newLines = append(newLines, line)
			} else {
				newLines = append(newLines, l)
			}
		}
		content = strings.Join(newLines, "\n")
	} else if marker != "" && strings.Contains(content, marker) {
		// Add after marker line
		lines := strings.Split(content, "\n")
		newLines := []string{}
		for _, l := range lines {
			newLines = append(newLines, l)
			if strings.TrimSpace(l) == strings.TrimSpace(marker) {
				newLines = append(newLines, line)
			}
		}
		content = strings.Join(newLines, "\n")
	} else {
		// Add to end of file
		if content != "" && !strings.HasSuffix(content, "\n") {
			content += "\n"
		}
		content += line + "\n"
	}

	// Ensure directory exists
	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		common.Log.Errorf("Failed to create directory: %v\n", err)
		return false, fmt.Errorf("failed to create directory: %w", err)
	}

	// Write file
	if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
		common.Log.Errorf("Failed to write file: %v\n", err)
		return false, fmt.Errorf("failed to write file: %w", err)
	}

	common.Log.Infof("Successfully added line to file: %s\n", filePath)
	return true, nil
}
