package utils

import (
	"bufio"
	"fmt"
	"os"
	"pi/internal/common"
	"regexp"
	"strings"
)

// Common method: Extract content from file
// TODO Try to process a file only once
func ExtractValuesFromFileByKeyAndPatterns(filePath string, items []common.ExtractItem) (map[string]string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("open %s error: %v \n", filePath, err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	results := make(map[string]string)
	foundKeys := make(map[string]bool)
	expectedKeys := len(items)

	for scanner.Scan() {
		line := scanner.Text()

		for _, item := range items {
			// If this key is already found, skip
			if foundKeys[item.Key] {
				continue
			}

			// Apply all regular expressions
			for _, pattern := range item.Patterns {
				if pattern.MatchString(line) {
					matchResult := pattern.FindStringSubmatch(line)
					if len(matchResult) > 1 {
						value := strings.TrimSpace(matchResult[1])
						results[item.Key] = value
						foundKeys[item.Key] = true
						expectedKeys--

						// If all keys are found, exit early
						if expectedKeys == 0 {
							return results, nil
						}
						// One match is enough, break current item's pattern loop
						break
					}
				}
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read %s error: %v \n", filePath, err)
	}

	return results, nil
}

// ExtractAllKeyValuePairs extracts all key-value pairs from a file
// Uses a single regular expression to extract both the left-side key and right-side value
// regex: Regular expression that should contain two capture groups, first for key, second for value
func ExtractAllKeyValuePairs(filePath string, regex *regexp.Regexp) (map[string]string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("open %s error: %v \n", filePath, err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	results := make(map[string]string)

	for scanner.Scan() {
		line := scanner.Text()
		// Skip empty lines and comment lines
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Apply regular expression
		if regex.MatchString(line) {
			matchResult := regex.FindStringSubmatch(line)
			if len(matchResult) >= 3 {
				key := strings.TrimSpace(matchResult[1])
				value := strings.TrimSpace(matchResult[2])
				results[key] = value
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read %s error: %v \n", filePath, err)
	}

	return results, nil
}
