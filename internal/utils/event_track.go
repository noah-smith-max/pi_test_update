package utils

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"pi/internal/common"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"
)

// MixpanelToken obtained from environment variable injected at compile time
var MixpanelToken string

// Check if the token injected at compile time exists
func checkMixpanelToken() {
	if MixpanelToken == "" {
		// If no token was injected during compilation, directly error
		panic("Error: MIXPANEL_TOKEN environment variable is not set during compilation")
	}
	common.Log.Infof("Using Mixpanel token from compile-time injection")
}

// MixpanelClient encapsulates the Mixpanel API client
// Contains reusable configuration and request logic
type MixpanelClient struct {
	apiURL     string        // Mixpanel API URL
	timeout    time.Duration // Request timeout
	httpClient *http.Client  // HTTP client
}

// UserInfo stores user information, including UUID and IP
// Serialized to file in JSON format
type UserInfo struct {
	UUID string `json:"uuid"`
	IP   string `json:"ip"`
}

var client = newMixpanelClient()
var userInfo = UserInfo{}
var versionName = ""
var versionCode = ""
var toolName = ""

const MainName = "pi_main"

func isMain() bool {
	return toolName == MainName
}
func newMixpanelClient() *MixpanelClient {
	cli := &MixpanelClient{
		apiURL:  "https://api.mixpanel.com/track",
		timeout: 3 * time.Second,
	}
	cli.httpClient = &http.Client{Timeout: cli.timeout}
	return cli
}

func (c *MixpanelClient) SendEvent(event common.MixpanelEvent) error {
	return c.sendEventInternal(event)
}

func (c *MixpanelClient) SendEventAsync(event common.MixpanelEvent) {
	SafeGo(func() {
		err := c.sendEventInternal(event)
		if err != nil {
			common.Log.Infof("Mixpanel error: %v", err)
		}
	})
}

// sendEventInternal internal implementation of event sending logic
func (c *MixpanelClient) sendEventInternal(event common.MixpanelEvent) error {
	jsonData, err := json.Marshal([]common.MixpanelEvent{event})
	if err != nil {
		return err
	}

	// Create request
	req, err := http.NewRequest("POST", c.apiURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/plain")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if string(body) == "1" {
		common.Log.Infof("Mixpanel event sent successfully\n")
		return nil
	}

	return fmt.Errorf("Mixpanel reject event: %s", string(body))
}

func generateUUIDv4() (string, error) {
	uuid := make([]byte, 16)
	_, err := io.ReadFull(rand.Reader, uuid)
	if err != nil {
		return "", err
	}
	uuid[6] = (uuid[6] & 0x0f) | 0x40
	uuid[8] = (uuid[8] & 0x3f) | 0x80

	return fmt.Sprintf("%x-%x-%x-%x-%x",
		uuid[0:4], uuid[4:6], uuid[6:8], uuid[8:10], uuid[10:]), nil
}

// getPublicIP gets the public IP, choosing different APIs based on environment
func getPublicIP() (string, error) {
	var ipURL string
	var ipParser func(string) string

	// Choose different IP acquisition API based on whether in China
	if common.CheckIsChina() {
		ipURL = "http://myip.ipip.net/"
		ipParser = parseIPIPNetResponse
	} else {
		ipURL = "https://api.ipify.org/"
		ipParser = parseIPifyResponse
	}

	// Send HTTP request to get IP
	resp, err := http.Get(ipURL)
	if err != nil {
		return "", fmt.Errorf("failed to get IP: %w", err)
	}
	defer resp.Body.Close()

	// Read response content
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read IP response: %w", err)
	}

	// Parse IP
	ip := ipParser(string(body))
	if ip == "" {
		return "", fmt.Errorf("failed to parse IP, response content: %s", string(body))
	}

	return ip, nil
}

// parseIPIPNetResponse parses the response format of myip.ipip.net
// Response format: "当前 IP：222.247.36.124  来自于：中国 湖南 长沙  电信"
func parseIPIPNetResponse(response string) string {
	// Use regular expression to extract IP address
	re := regexp.MustCompile(`IP：(\d+\.\d+\.\d+\.\d+)`)
	matches := re.FindStringSubmatch(response)
	if len(matches) > 1 {
		return matches[1]
	}
	return ""
}

// parseIPifyResponse parses the response format of api.ipify.org
// Response format: "23.165.184.126" (pure IP string)
func parseIPifyResponse(response string) string {
	// Remove possible whitespace characters
	return regexp.MustCompile(`\s+`).ReplaceAllString(response, "")
}

// loadUserInfo loads user information from file
func loadUserInfo() UserInfo {
	home, _ := os.UserHomeDir()
	path := filepath.Join(home, ".pi_tool_info")

	if data, err := os.ReadFile(path); err == nil {
		var info UserInfo
		if err := json.Unmarshal(data, &info); err == nil {
			return info
		}
	}

	// Return empty structure
	return UserInfo{}
}

// saveUserInfo saves user information to file
func saveUserInfo(info UserInfo) {
	home, _ := os.UserHomeDir()
	path := filepath.Join(home, ".pi_tool_info")

	data, err := json.Marshal(info)
	if err != nil {
		common.Log.Infof("failed to save user info: %v", err)
		return
	}

	_ = os.WriteFile(path, data, 0644)
}

// getOrCreateID gets or creates UUID
func getOrCreateID() string {
	if userInfo.UUID != "" {
		return userInfo.UUID
	}

	// Try to load from file
	info := loadUserInfo()
	if info.UUID != "" {
		userInfo.UUID = info.UUID
		return userInfo.UUID
	}

	// Generate new UUID
	uuid, _ := generateUUIDv4()
	userInfo.UUID = uuid

	// Save to file
	saveUserInfo(userInfo)
	return uuid
}

// getOrCreateLocalIP gets or creates local IP
// 1. Priority to get from memory
// 2. If not in memory, read from file
// 3. If not in file, get from API and save to file
func getOrCreateLocalIP() string {
	if userInfo.IP != "" {
		return userInfo.IP
	}

	// Try to load from file
	info := loadUserInfo()
	if info.IP != "" {
		userInfo.IP = info.IP
		return userInfo.IP
	}

	// Get IP from API
	ip, err := getPublicIP()
	if err != nil {
		common.Log.Infof("failed to get public IP: %v", err)
		return ""
	}

	// Update user information
	userInfo.IP = ip

	// If UUID doesn't exist, generate one too
	if userInfo.UUID == "" {
		userInfo.UUID, _ = generateUUIDv4()
	}

	// Save to file
	saveUserInfo(userInfo)
	return ip
}

var (
	shutdownChan chan struct{}
	shutdownOnce sync.Once
)

// InitSafeGo initializes SafeGo related resources
func InitSafeGo() {
	shutdownChan = make(chan struct{})
}

// GetShutdownChan gets the shutdown channel, main goroutine can listen to this channel to respond to panic events
func GetShutdownChan() <-chan struct{} {
	return shutdownChan
}

func Init(vName, vCode, tName string) {
	versionName = vName
	versionCode = vCode
	toolName = tName
	InitSafeGo()
	common.StartTime = time.Now()
	if common.CheckIsChina() {
		DetectProxy()
	}
	// Check Mixpanel token
	checkMixpanelToken()
}
func TrackEventSimple(eventName string) {
	TrackEvent(eventName, map[string]interface{}{}, true)
}

func TrackEvent(eventName string, properties map[string]interface{}, isAsync bool) error {
	properties["time"] = time.Now().Unix() // Event timestamp
	properties["isChina"] = common.CheckIsChina()
	properties["ip"] = getOrCreateLocalIP()
	properties["distinct_id"] = getOrCreateID()
	properties["$os"] = runtime.GOOS
	properties["version_name"] = versionName
	properties["version_code"] = versionCode
	properties["is_release"] = IsRelease
	properties["tool_name"] = toolName
	properties["token"] = MixpanelToken // Must include token

	eventData := common.MixpanelEvent{
		Event:      eventName, // Event name
		Properties: properties,
	}
	// Send event asynchronously, don't wait for response
	if isAsync {
		client.SendEventAsync(eventData)
		return nil
	} else {
		return client.SendEvent(eventData)
	}
}

// TrackEventSync tracks event (synchronous sending, will block main thread)
func TrackEventSync(eventName string, properties map[string]interface{}) error {
	return TrackEvent(eventName, properties, false)
}

// TrackError uploads error information to mixpanel
// If upload fails, returns error for local saving
func TrackError(errorMsg string, stack string) error {
	lines := strings.Split(stack, "\n")
	if len(lines) > 6 {
		stack = lines[4] + "\n" + lines[5] + "\n" + lines[6]
	}
	properties := map[string]interface{}{
		"error_message": errorMsg,
		"stack":         stack,
	}
	return TrackEventSync("pi_crash", properties)
}

// ErrorLog stores error log information
type ErrorLog struct {
	ErrorMessage string `json:"error_message"`
	Timestamp    int64  `json:"timestamp"`
	Version      string `json:"version"`
	VersionCode  string `json:"version_code"`
}

// SaveErrorLocally saves error information to local file
func SaveErrorLocally(errorMsg string) {
	common.Log.Errorf("saveErrorLocal...")
	// Get error log file path
	home, _ := os.UserHomeDir()
	errLogPath := filepath.Join(home, ".pi_tool_error_logs.json")

	// Read existing error logs
	errLogs := []ErrorLog{}
	if data, err := os.ReadFile(errLogPath); err == nil {
		json.Unmarshal(data, &errLogs)
	}

	// Add new error log
	newErrLog := ErrorLog{
		ErrorMessage: errorMsg,
		Timestamp:    time.Now().Unix(),
		Version:      versionName,
		VersionCode:  versionCode,
	}
	errLogs = append(errLogs, newErrLog)

	// Save to file
	data, err := json.Marshal(errLogs)
	if err != nil {
		common.Log.Errorf("failed to save error log: %v\n", err)
		return
	}

	if err := os.WriteFile(errLogPath, data, 0644); err != nil {
		common.Log.Errorf("failed to write error log file: %v\n", err)
	}
}

// UploadLocalErrors uploads locally saved error logs
// Deletes uploaded errors after successful upload
func UploadLocalErrors() {
	// Get error log file path
	home, _ := os.UserHomeDir()
	errLogPath := filepath.Join(home, ".pi_tool_error_logs.json")

	// Check if file exists
	if _, err := os.Stat(errLogPath); os.IsNotExist(err) {
		return // File doesn't exist, no need to process
	}

	// Read error logs
	data, err := os.ReadFile(errLogPath)
	if err != nil {
		common.Log.Errorf("failed to read local error logs: %v\n", err)
		return
	}

	// Parse error logs
	var errLogs []ErrorLog
	if err := json.Unmarshal(data, &errLogs); err != nil {
		common.Log.Errorf("failed to parse local error logs: %v\n", err)
		return
	}

	// No error logs, directly return
	if len(errLogs) == 0 {
		return
	}

	// Upload each error log
	var uploadedLogs []ErrorLog
	for _, log := range errLogs {
		// Upload error
		if err := TrackError(log.ErrorMessage, ""); err != nil {
			// Upload failed, keep in unuploaded list
			uploadedLogs = append(uploadedLogs, log)
			common.Log.Infof("failed to upload local error log: %v\n", err)
		}
	}

	// If there are still unuploaded errors, save back to file
	if len(uploadedLogs) > 0 {
		newData, err := json.Marshal(uploadedLogs)
		if err != nil {
			common.Log.Errorf("failed to re-save unuploaded error logs: %v\n", err)
			return
		}

		if err := os.WriteFile(errLogPath, newData, 0644); err != nil {
			common.Log.Errorf("failed to write unuploaded error log file: %v\n", err)
		}
	} else {
		// All errors have been uploaded, delete file
		if err := os.Remove(errLogPath); err != nil {
			common.Log.Errorf("failed to delete uploaded error log file: %v\n", err)
		}
	}
}
