package utils

import (
	"fmt"
	"os"
	"path/filepath"
	"pi/internal/common"
	"strings"
)

func AddMirror(androidDir string) error {
	gradleFiles := []string{
		filepath.Join(androidDir, "build.gradle"),
		filepath.Join(androidDir, "settings.gradle"),
		filepath.Join(androidDir, "build.gradle.kts"),
		filepath.Join(androidDir, "settings.gradle.kts"),
	}
	isChange := false
	for _, filePath := range gradleFiles {
		changed, err := ProcessAddMirror(filePath)
		if err != nil {
			return fmt.Errorf("failed to process file %s: %v", filePath, err)
		}
		if changed {
			isChange = true
		}
	}
	PrintConfig("Local Gradle Rep Mirror", isChange)
	return nil
}

func ProcessAddMirror(filePath string) (bool, error) {
	// Check if file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return false, nil
	}
	// First check if the file already contains all required mirrors
	hasMirrors, err := IsGradleFileWithMirrors(filePath)
	if err != nil {
		return false, nil
	}

	if hasMirrors {
		return false, nil
	}
	content, err := os.ReadFile(filePath)
	if err != nil {
		return false, fmt.Errorf("failed to read file: %v", err)
	}
	changed := false
	contentStr := string(content)
	if strings.HasSuffix(strings.ToLower(filePath), ".gradle.kts") {
		changed, contentStr = processKotlinGradleFile(contentStr)
	} else {
		changed, contentStr = processGroovyGradleFile(contentStr)
	}
	if changed {
		err = os.WriteFile(filePath, []byte(contentStr), 0644)
		if err != nil {
			return false, fmt.Errorf("failed to write file: %v", err)
		}
	}
	return changed, nil
}

func ConfigRepToken(androidDir string) error {
	gradleFiles := []string{
		filepath.Join(androidDir, "settings.gradle"),
		filepath.Join(androidDir, "settings.gradle.kts"),
	}
	for _, filePath := range gradleFiles {
		_, err := ProcessRepToken(filePath)
		if err != nil {
			return fmt.Errorf("failed to process file %s: %v", filePath, err)
		}
	}
	return nil
}

func ProcessRepToken(filePath string) (bool, error) {
	// Check if file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return false, nil
	}

	// Read file content
	content, err := os.ReadFile(filePath)
	if err != nil {
		return false, fmt.Errorf("failed to read file: %v", err)
	}

	contentStr := string(content)

	// Check if https://maven.pkg.github.com exists
	if !strings.Contains(contentStr, "https://maven.pkg.github.com") {
		return false, nil
	}

	// Check system variable GITHUB_TOKEN
	githubToken := os.Getenv("GITHUB_TOKEN")
	if githubToken != "" {
		PrintConfig("GITHUB_TOKEN", false)
		return false, nil
	}

	// Prompt user to create new token
	PrintInfoN("Add GITHUB_TOKEN environment variable")
	PrintInfoAction("Please visit https://github.com/settings/tokens to create a new token")
	PrintInfoAction("Only 'read:packages' permission is required")
	// Create a channel for receiving user input
	inputChan := make(chan string)
	inputKey := "github_token_" + filePath

	// Register channel
	inputMutex.Lock()
	inputChans[inputKey] = inputChan
	inputMutex.Unlock()
	inputRequest := map[string]string{
		common.InputReqKey: inputKey,
	}
	SendMessage(common.MessageTypeInput, "Please enter your GitHub token: ",
		common.MessageCommandConfig, inputRequest)

	// Wait for user input response
	// Read user input from channel
	input := <-inputChan // Block until data is received
	token := input

	// Clean up channel
	inputMutex.Lock()
	delete(inputChans, inputKey)
	inputMutex.Unlock()
	close(inputChan)
	err = os.Setenv("GITHUB_TOKEN", token)
	if err != nil {
		return false, fmt.Errorf("set environment variable failed: %v", err)
	}
	// Execute setx command to set global environment variable
	_, err = ExecuteCommandQuietly("setx", []string{"GITHUB_TOKEN", token}, ".")
	if err != nil {
		return false, fmt.Errorf("set global environment variable failed (may require admin privileges): %v", err)
	}
	PrintConfig("GITHUB_TOKEN2", true)
	return true, nil
}
