package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
)

// removeJSONComments removes comments from JSON string
// Supports single-line comments (//) and multi-line comments (/* */)
// Note: This function removes all comments, including those in strings (though JSON strings shouldn't have comments)
func removeJSONComments(content []byte) []byte {
	// Remove multi-line comments /* */
	reMultiLine := regexp.MustCompile(`/\*.*?\*/`)
	content = reMultiLine.ReplaceAll(content, []byte{})

	// Remove single-line comments //
	// Need to be careful to avoid removing // within strings
	lines := bytes.Split(content, []byte("\n"))
	var result [][]byte
	for _, line := range lines {
		trimmed := bytes.TrimSpace(line)
		// Skip if line starts with //
		if bytes.HasPrefix(trimmed, []byte("//")) {
			continue
		}
		// Find // comments in line
		if idx := bytes.Index(trimmed, []byte("//")); idx != -1 {
			// Check if // is within a string
			inString := false
			escape := false
			for i := 0; i < idx; i++ {
				c := trimmed[i]
				if escape {
					escape = false
					continue
				}
				if c == '\\' {
					escape = true
				} else if c == '"' {
					inString = !inString
				}
			}
			if !inString {
				// Not in string, truncate content after //
				line = line[:bytes.Index(line, []byte("//"))]
			}
		}
		result = append(result, line)
	}

	// Merge results
	cleanContent := bytes.Join(result, []byte("\n"))

	// Remove trailing commas
	// Remove: , followed by } or ] or newline+whitespace+} or newline+whitespace+]
	reTrailingComma := regexp.MustCompile(`,\s*([}\]])`)
	cleanContent = reTrailingComma.ReplaceAll(cleanContent, []byte("$1"))

	return cleanContent
}

// EnsureJSONKeyExists ensures that a specified key and value exist in the JSON file
// If the file doesn't exist, creates the file and adds the key-value
// If the key doesn't exist, adds the key-value
// If the key exists but the value is different, modifies it to the new value
// If the key exists and the value is the same, returns false indicating no modification
func EnsureJSONKeyExists(filePath string, key string, value interface{}) (bool, error) {
	// Call EnsureJSONKeysExists function to handle single key-value
	keys := map[string]interface{}{key: value}
	return EnsureJSONKeysExists(filePath, keys)
}

// EnsureJSONKeysExists ensures that multiple specified key-value pairs exist in the JSON file
// If the file doesn't exist, creates the file and adds all key-values
// If a key doesn't exist, adds the key-value
// If a key exists but the value is different, modifies it to the new value
// If all keys exist and their values are the same, returns false indicating no modification
// Supports JSON files with comments
func EnsureJSONKeysExists(filePath string, keys map[string]interface{}) (bool, error) {
	// Check if file exists
	var settings map[string]interface{}
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		// If file doesn't exist, initialize an empty map
		settings = make(map[string]interface{})
	} else {
		// If file exists, read and parse as JSON
		content, err := os.ReadFile(filePath)
		if err != nil {
			return false, fmt.Errorf("Failed to read JSON file: %v", err)
		}

		// First try direct parsing
		err = json.Unmarshal(content, &settings)
		if err != nil {
			// If parsing fails, try removing comments and reparse
			cleanContent := removeJSONComments(content)
			err = json.Unmarshal(cleanContent, &settings)
			if err != nil {
				return false, fmt.Errorf("Failed to parse JSON file: %v", err)
			}
		}
	}

	// Check if modification is needed
	modified := false
	for key, value := range keys {
		if existingValue, ok := settings[key]; ok {
			if existingValue != value {
				// Key exists but value is different, need to modify
				settings[key] = value
				modified = true
			}
		} else {
			// Key doesn't exist, need to add
			settings[key] = value
			modified = true
		}
	}

	// If no modification, return false
	if !modified {
		return false, nil
	}

	// Write modified content back to JSON file
	content, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return false, fmt.Errorf("Failed to serialize JSON content: %v", err)
	}

	// Ensure directory exists
	dir := filepath.Dir(filePath)
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		err := os.MkdirAll(dir, 0755)
		if err != nil {
			return false, fmt.Errorf("Failed to create directory: %v", err)
		}
	}

	err = os.WriteFile(filePath, content, 0644)
	if err != nil {
		return false, fmt.Errorf("Failed to write JSON file: %v", err)
	}

	return true, nil
}
