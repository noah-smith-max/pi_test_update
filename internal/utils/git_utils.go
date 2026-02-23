package utils

import (
	"os"
	"os/exec"
	"path/filepath"
	"pi/internal/common"
	"regexp"
	"strings"
)

// GetGitURL gets git remote repository URL of current project
// First try to read from .git/config file, if failed use git command line tool
func GetGitURL() string {
	// Get project directory from config
	projectDir := GetConfig().Directory
	if projectDir == "" {
		// If config directory is empty, use current working directory
		projectDir = "."
	}

	// Try to read from .git/config file
	gitConfigPath := filepath.Join(projectDir, ".git", "config")
	if _, err := os.Stat(gitConfigPath); err == nil {
		content, err := os.ReadFile(gitConfigPath)
		if err == nil {
			// Regular expression to match git URL
			// Match format: url = https://github.com/user/repo.git
			re := regexp.MustCompile(`url\s*=\s*(.+)$`)
			matches := re.FindStringSubmatch(string(content))
			if len(matches) > 1 {
				return cleanGitURL(strings.TrimSpace(matches[1]))
			}
		}
	}

	// If file reading failed, try using git command line tool
	cmd := exec.Command("git", "config", "--get", "remote.origin.url")
	cmd.Dir = projectDir // Set command working directory to project directory
	output, err := cmd.Output()
	if err != nil {
		common.Log.Infof("Failed to get git URL: %v", err)
		return ""
	}

	return cleanGitURL(strings.TrimSpace(string(output)))
}

// cleanGitURL cleans git URL, removes sensitive information and normalizes format
func cleanGitURL(url string) string {
	// Remove username and password from URL
	url = regexp.MustCompile(`://[^@]+@`).ReplaceAllString(url, "://")
	// Convert git@github.com:user/repo.git format to https format
	url = regexp.MustCompile(`git@([^:]+):([^/]+)/(.+)`).ReplaceAllString(url, "https://$1/$2/$3")
	// Remove .git suffix
	url = strings.TrimSuffix(url, ".git")
	return url
}

// SetGitProxy sets git proxy
func SetGitProxy(proxyAddr string) error {
	if proxyAddr == "" {
		return nil
	}

	// Set http proxy (using --local, only effective for current project)
	cmd := exec.Command("git", "config", "--local", "http.proxy", proxyAddr)
	if output, err := cmd.CombinedOutput(); err != nil {
		common.Log.Errorf("Failed to set git http proxy: %v, output: %s\n", err, string(output))
		return err
	}

	// Set https proxy (using --local, only effective for current project)
	cmd = exec.Command("git", "config", "--local", "https.proxy", proxyAddr)
	if output, err := cmd.CombinedOutput(); err != nil {
		common.Log.Errorf("Failed to set git https proxy: %v, output: %s\n", err, string(output))
		return err
	}

	common.Log.Infof("Git proxy set: %s\n", proxyAddr)
	return nil
}

// SetGitProxyWithDir sets git proxy in specified directory
func SetGitProxyWithDir(proxyAddr, dir string) error {
	if proxyAddr == "" {
		return nil
	}

	// Set http proxy (using --local, only effective for current project)
	cmd := exec.Command("git", "config", "--local", "http.proxy", proxyAddr)
	cmd.Dir = dir
	if output, err := cmd.CombinedOutput(); err != nil {
		common.Log.Errorf("Failed to set git http proxy: %v, output: %s\n", err, string(output))
		return err
	}

	// Set https proxy (using --local, only effective for current project)
	cmd = exec.Command("git", "config", "--local", "https.proxy", proxyAddr)
	cmd.Dir = dir
	if output, err := cmd.CombinedOutput(); err != nil {
		common.Log.Errorf("Failed to set git https proxy: %v, output: %s\n", err, string(output))
		return err
	}

	common.Log.Infof("Git proxy set: %s\n", proxyAddr)
	return nil
}

// UnsetGitProxy unsets git proxy settings
func UnsetGitProxy() error {
	// Unset http proxy
	cmd := exec.Command("git", "config", "--global", "--unset", "http.proxy")
	cmd.Run() // Ignore error, might not be set originally

	// Unset https proxy
	cmd = exec.Command("git", "config", "--global", "--unset", "https.proxy")
	cmd.Run() // Ignore error, might not be set originally

	common.Log.Infof("Git proxy unset\n")
	return nil
}

// UnsetGitProxyWithDir unsets git proxy settings in specified directory
func UnsetGitProxyWithDir(dir string) error {
	// Unset http proxy
	cmd := exec.Command("git", "config", "--local", "--unset", "http.proxy")
	cmd.Dir = dir
	cmd.Run() // Ignore error, might not be set originally

	// Unset https proxy
	cmd = exec.Command("git", "config", "--local", "--unset", "https.proxy")
	cmd.Dir = dir
	cmd.Run() // Ignore error, might not be set originally

	common.Log.Infof("Git proxy unset\n")
	return nil
}
