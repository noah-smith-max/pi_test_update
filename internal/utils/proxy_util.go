package utils

import (
	"fmt"
	"net"
	"os"
	"os/exec"
	"pi/internal/common"
	"runtime"
	"strings"
	"time"
)

var UsingProxy bool

// DetectProxy detects if a proxy is running on the current system
func DetectProxy() (*common.ProxyInfo, error) {
	// Choose different detection methods based on the operating system
	var proxyInfo *common.ProxyInfo
	var err error

	switch runtime.GOOS {
	case "windows":
		proxyInfo, err = detectWindowsProxy()
	case "darwin": // macOS
		proxyInfo, err = detectMacProxy()
	default:
		proxyInfo = &common.ProxyInfo{IsActive: false}
		err = fmt.Errorf("unsupported operating system: %s", runtime.GOOS)
	}

	// Store detection result to global variable
	if proxyInfo != nil {
		common.GlobalProxyInfo = *proxyInfo
	}

	return proxyInfo, err
}

// SetProxyEnv sets proxy environment variables
func SetProxyEnv(proxyAddr string) error {
	UsingProxy = true
	// Set http_proxy and https_proxy environment variables
	os.Setenv("HTTP_PROXY", proxyAddr)
	os.Setenv("HTTPS_PROXY", proxyAddr)
	os.Setenv("http_proxy", proxyAddr)
	os.Setenv("https_proxy", proxyAddr)
	// TODO Add ALL_PROXY environment variable
	return nil
}

// ClearProxyEnv clears proxy environment variables
func ClearProxyEnv() error {
	UsingProxy = false
	// Clear http_proxy and https_proxy environment variables
	os.Unsetenv("HTTP_PROXY")
	os.Unsetenv("HTTPS_PROXY")
	os.Unsetenv("http_proxy")
	os.Unsetenv("https_proxy")
	// Clear ALL_PROXY environment variable
	return nil
}

// SetGlobalProxy sets global proxy (using detected proxy information)
func SetGlobalProxy() error {
	if common.GlobalProxyInfo.IsActive {
		return SetProxyEnv(common.GlobalProxyInfo.Address)
	}
	return fmt.Errorf("no active proxy detected")
}

// detectWindowsProxy detects proxy settings on Windows systems
func detectWindowsProxy() (*common.ProxyInfo, error) {
	// Execute registry query command
	cmd := exec.Command("reg", "query", `HKEY_CURRENT_USER\Software\Microsoft\Windows\CurrentVersion\Internet Settings`, "/v", "ProxyServer")

	output, err := cmd.CombinedOutput()
	if err != nil {
		// If the command fails, there might be no proxy settings
		return &common.ProxyInfo{IsActive: false}, nil
	}

	s := string(output)
	fields := strings.Fields(s)

	// Parse output to find proxy address
	for i, f := range fields {
		if f == "REG_SZ" && i+1 < len(fields) {
			proxyAddress := fields[i+1]
			// If proxy address is not empty, proxy is enabled
			if proxyAddress != "" {
				// Check if proxy is actually running
				if isProxyRunning(proxyAddress) {
					return &common.ProxyInfo{Address: proxyAddress, IsActive: true}, nil
				}
			}
		}
	}

	return &common.ProxyInfo{IsActive: false}, nil
}

// detectMacProxy detects proxy settings on macOS systems
func detectMacProxy() (*common.ProxyInfo, error) {
	// Use networksetup command to query HTTP proxy settings
	cmd := exec.Command("networksetup", "-getwebproxy", "Wi-Fi")

	output, err := cmd.CombinedOutput()
	if err != nil {
		return &common.ProxyInfo{IsActive: false}, fmt.Errorf("failed to query proxy settings: %v", err)
	}

	s := string(output)

	// Check if proxy is enabled
	if !strings.Contains(s, "Enabled: Yes") {
		return &common.ProxyInfo{IsActive: false}, nil
	}

	// Extract proxy address and port
	proxyAddress := ""
	proxyPort := ""

	lines := strings.Split(s, "\n")
	for _, line := range lines {
		if strings.HasPrefix(line, "Server:") {
			proxyAddress = strings.TrimSpace(strings.TrimPrefix(line, "Server:"))
		} else if strings.HasPrefix(line, "Port:") {
			proxyPort = strings.TrimSpace(strings.TrimPrefix(line, "Port:"))
		}
	}

	if proxyAddress != "" && proxyPort != "" {
		fullAddress := fmt.Sprintf("http://%s:%s", proxyAddress, proxyPort)
		// Check if proxy is actually running
		if isProxyRunning(fullAddress) {
			return &common.ProxyInfo{Address: fullAddress, IsActive: true}, nil
		}
	}

	return &common.ProxyInfo{IsActive: false}, nil
}

// isProxyRunning checks if the proxy server is actually running
func isProxyRunning(proxyAddr string) bool {
	// Parse proxy address, extract host and port
	// If proxy address format is http://host:port, remove protocol header first
	proxyAddr = strings.TrimPrefix(proxyAddr, "http://")
	proxyAddr = strings.TrimPrefix(proxyAddr, "https://")

	// Check if port is already included
	if !strings.Contains(proxyAddr, ":") {
		proxyAddr += ":8080" // Default to port 8080
	}

	// Try to establish TCP connection
	conn, err := net.DialTimeout("tcp", proxyAddr, 2*time.Second)
	if err != nil {
		return false
	}
	defer conn.Close()

	return true
}

// ExampleProxyUsage shows how to use the proxy package
/*
Example usage:

import (
	"fmt"
	"d:/panda/sum_all/src/proxy"
)

func main() {
	// Detect system proxy
	proxyInfo, err := proxy.DetectProxy()
	if err != nil {
		fmt.Printf("Failed to detect proxy: %v\n", err)
		return
	}

	if proxyInfo.IsActive {
		fmt.Printf("Detected proxy: %s\n", proxyInfo.Address)

		// Set proxy environment variables
		err = proxy.SetGlobalProxy()
		if err != nil {
			fmt.Printf("Failed to set global proxy: %v\n", err)
			return
		}
		fmt.Println("Proxy environment variables set")

		// All child processes will now use this proxy
		// For example: downloading files, executing external commands, etc.

		// You can clear proxy environment variables when done
		// proxy.ClearProxyEnv()
	} else {
		fmt.Println("No active proxy detected")
		return
	}
}
*/
func ExampleProxyUsage() {}
