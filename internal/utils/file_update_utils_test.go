package utils

import (
	"os"
	"path/filepath"
	"testing"
)

// TestUpdateFilePropertiesNewFile tests the case of creating a new file
func TestUpdateFilePropertiesNewFile(t *testing.T) {
	testDir := t.TempDir()
	fileName := "test.properties"
	key := "test.key"
	value := "test/value"

	modified, err := UpdateFileProperties(testDir, fileName, key, value)
	if err != nil {
		t.Errorf("Failed to create new file: %v", err)
	}
	if !modified {
		t.Errorf("Expected modified=true, but got false")
	}

	filePath := filepath.Join(testDir, fileName)
	content, err := os.ReadFile(filePath)
	if err != nil {
		t.Errorf("Failed to read file: %v", err)
	}

	contentStr := string(content)
	expectedKey := key + "=" + value
	if !containsLine(contentStr, expectedKey) {
		t.Errorf("File content does not contain expected configuration: %s", expectedKey)
	}
}

// TestUpdateFilePropertiesUpdateExisting tests updating an existing configuration item
func TestUpdateFilePropertiesUpdateExisting(t *testing.T) {
	testDir := t.TempDir()
	fileName := "test.properties"
	key := "test.key"
	oldValue := "old/value"
	newValue := "new/value"

	filePath := filepath.Join(testDir, fileName)
	initialContent := key + "=" + oldValue
	err := os.WriteFile(filePath, []byte(initialContent), 0644)
	if err != nil {
		t.Fatalf("Failed to create initial file: %v", err)
	}

	modified, err := UpdateFileProperties(testDir, fileName, key, newValue)
	if err != nil {
		t.Errorf("Failed to update file: %v", err)
	}
	if !modified {
		t.Errorf("Expected modified=true, but got false")
	}

	content, err := os.ReadFile(filePath)
	if err != nil {
		t.Errorf("Failed to read file: %v", err)
	}

	contentStr := string(content)
	expectedKey := key + "=" + newValue
	if !containsLine(contentStr, expectedKey) {
		t.Errorf("File content does not contain expected configuration: %s", expectedKey)
	}

	oldKey := key + "=" + oldValue
	if containsLine(contentStr, oldKey) {
		t.Errorf("File content still contains old configuration: %s", oldKey)
	}
}

// TestUpdateFilePropertiesSameValue tests the case where configuration value is the same
func TestUpdateFilePropertiesSameValue(t *testing.T) {
	testDir := t.TempDir()
	fileName := "test.properties"
	key := "test.key"
	value := "test/value"

	filePath := filepath.Join(testDir, fileName)
	initialContent := key + "=" + value
	err := os.WriteFile(filePath, []byte(initialContent), 0644)
	if err != nil {
		t.Fatalf("Failed to create initial file: %v", err)
	}

	modified, err := UpdateFileProperties(testDir, fileName, key, value)
	if err != nil {
		t.Errorf("Failed to update file: %v", err)
	}
	if modified {
		t.Errorf("Expected modified=false, but got true")
	}

	content, err := os.ReadFile(filePath)
	if err != nil {
		t.Errorf("Failed to read file: %v", err)
	}

	contentStr := string(content)
	expectedKey := key + "=" + value
	if !containsLine(contentStr, expectedKey) {
		t.Errorf("File content does not contain expected configuration: %s", expectedKey)
	}
}

// TestUpdateFilePropertiesAddNewKey tests adding a new configuration item
func TestUpdateFilePropertiesAddNewKey(t *testing.T) {
	testDir := t.TempDir()
	fileName := "test.properties"
	existingKey := "existing.key"
	existingValue := "existing/value"
	newKey := "new.key"
	newValue := "new/value"

	filePath := filepath.Join(testDir, fileName)
	initialContent := existingKey + "=" + existingValue
	err := os.WriteFile(filePath, []byte(initialContent), 0644)
	if err != nil {
		t.Fatalf("Failed to create initial file: %v", err)
	}

	modified, err := UpdateFileProperties(testDir, fileName, newKey, newValue)
	if err != nil {
		t.Errorf("Failed to update file: %v", err)
	}
	if !modified {
		t.Errorf("Expected modified=true, but got false")
	}

	content, err := os.ReadFile(filePath)
	if err != nil {
		t.Errorf("Failed to read file: %v", err)
	}

	contentStr := string(content)
	newConfig := newKey + "=" + newValue
	if !containsLine(contentStr, newConfig) {
		t.Errorf("File content does not contain new configuration: %s", newConfig)
	}

	existingConfig := existingKey + "=" + existingValue
	if !containsLine(contentStr, existingConfig) {
		t.Errorf("File content does not contain existing configuration: %s", existingConfig)
	}
}

// containsLine checks if a string contains a specific line
func containsLine(content, line string) bool {
	lines := splitLines(content)
	for _, l := range lines {
		if l == line {
			return true
		}
	}
	return false
}

// splitLines splits a string by lines
func splitLines(content string) []string {
	var lines []string
	start := 0
	for i := 0; i < len(content); i++ {
		if content[i] == '\n' {
			lines = append(lines, content[start:i])
			start = i + 1
		}
	}
	if start < len(content) {
		lines = append(lines, content[start:])
	}
	return lines
}
