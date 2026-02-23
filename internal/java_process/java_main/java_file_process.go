package java_main

import (
	"fmt"
	"os"
	"path/filepath"
	"pi/internal/common"
	"pi/internal/utils"
	"strings"
	"time"
)

// JavaProcessLog Java processing log struct
type JavaProcessLog struct {
	FileName         string    `json:"file_name"`
	FilePath         string    `json:"file_path"`
	ExtractDir       string    `json:"extract_dir"`
	JavaVersion      string    `json:"java_version"`
	Success          bool      `json:"success"`
	Error            string    `json:"error,omitempty"`
	UnzipDir         string    `json:"unzipDir,omitempty"`
	ProcessStartTime time.Time `json:"process_start_time"`
	ProcessEndTime   time.Time `json:"process_end_time"`
	ProcessDuration  float64   `json:"process_duration_seconds"`
}

// GetJavaDownloadURL gets Java download URL and downloads if needed
func DownloadJava(versionStr string) (string, error) {
	// Get default mirror configuration
	mirrorConfig := common.GetDefaultMirrorConfig()

	systemType := utils.GetSystemType()
	mirrorKey := fmt.Sprintf("java%s_%s", versionStr, systemType)
	downloadUrls := mirrorConfig.GetMirrorURLs(mirrorKey)

	// If no download URLs found, return error
	if len(downloadUrls) == 0 {
		return "", fmt.Errorf("no download URLs found for Java version: %s", versionStr)
	}

	// Get download directory
	downloadDir := utils.GetDownloadDirectory("java")

	// Build file name
	var javaFileName string
	switch systemType {
	case utils.Windows:
		javaFileName = fmt.Sprintf("jdk-%s_windows-x86_bin.zip", versionStr)
	default:
		javaFileName = fmt.Sprintf("jdk-%s_x64_linux.tar.gz", versionStr)
	}

	// Build download task
	downloadTask := &common.DownloadTask{
		FileName:      javaFileName,
		DownloadPath:  downloadDir,
		DownloadUrls:  downloadUrls,
		ComponentName: "JDK",
		Version:       versionStr,
	}

	// Save DownloadTask to JSON file
	_, err := utils.SaveToJSONFile(downloadTask, utils.LogTypeDownloadPrepare)
	if err != nil {
		common.Log.Errorf("save DownloadTask failed: %v\n", err)
	}

	common.Log.Infof("prepare download: %s\n", javaFileName)
	common.Log.Infof("download path: %s\n", downloadDir)
	common.Log.Infof("available download urls: %d\n", len(downloadUrls))

	// Call download module to download
	err = utils.StartDownload(downloadTask)
	if err != nil {
		common.Log.Errorf("download java failed: %v\n", err)
		return "", err
	}

	// Post-download processing
	processLog, err := ProcessWithJavaFile(downloadDir, javaFileName, versionStr)
	if err != nil {
		common.Log.Errorf("deal download file failed: %v\n", err)
		return "", err
	}

	common.Log.Infof("deal download file success: %+v\n", processLog)
	javaHome := processLog.UnzipDir

	// On Mac systems, need to add Contents/Home two levels of directories
	if systemType == utils.Darwin {
		javaHome = filepath.Join(javaHome, "Contents", "Home")
	}
	return javaHome, nil
}

// ProcessWithJavaFile processes Java download file
func ProcessWithJavaFile(filePath string, fileName string,
	versionStr string) (*JavaProcessLog, error) {
	fullFilePath := filepath.Join(filePath, fileName)

	// Create log record
	log := &JavaProcessLog{
		FileName:         fileName,
		FilePath:         fullFilePath,
		ProcessStartTime: time.Now(),
	}

	// Deferred log saving
	defer func() {
		log.ProcessEndTime = time.Now()
		log.ProcessDuration = log.ProcessEndTime.Sub(log.ProcessStartTime).Seconds()
		// Save log to JSON file
		_, saveErr := utils.SaveToJSONFile(log, utils.LogTypeJavaAnalysis)
		if saveErr != nil {
			common.Log.Warningf("Warning: Failed to save Java processing log: %v\n", saveErr)
		}
	}()

	// Check if file exists
	if _, err := os.Stat(fullFilePath); os.IsNotExist(err) {
		errorMsg := fmt.Sprintf("Java file does not exist: %s", fullFilePath)
		log.Success = false
		log.Error = errorMsg
		return log, fmt.Errorf("%s", errorMsg)
	}

	// Check if file extension is zip or tar.gz
	extension := strings.ToLower(filepath.Ext(fullFilePath))
	if extension != ".zip" && !strings.HasSuffix(fullFilePath, ".tar.gz") {
		errorMsg := fmt.Sprintf("unsupported file type, only .zip and .tar.gz formats are supported: %s", fullFilePath)
		log.Success = false
		log.Error = errorMsg
		return log, fmt.Errorf("%s", errorMsg)
	}

	// Get Java version
	javaVersion := versionStr
	log.JavaVersion = javaVersion

	// Set extraction directory (in the same directory as the original file)
	extractDir := filePath
	log.ExtractDir = extractDir

	// Ensure extraction directory exists
	if err := os.MkdirAll(extractDir, 0755); err != nil {
		errorMsg := fmt.Sprintf("Failed to create Java extraction directory: %v", err)
		log.Success = false
		log.Error = errorMsg
		return log, fmt.Errorf("%s", errorMsg)
	}

	// Use UnzipProcessor to extract files (only supports zip format)

	var err error
	if extension == ".zip" || (extension == ".gz" && strings.HasSuffix(strings.ToLower(fullFilePath), ".tar.gz")) {
		_, err = utils.UnzipTarAndEnsureDirectoryName(fullFilePath, extractDir,
			"jdk-"+javaVersion, true)

		if err != nil {
			errorMsg := fmt.Sprintf("Failed to extract Java file: %v", err)
			log.Success = false
			log.Error = errorMsg
			return log, fmt.Errorf("%s", errorMsg)
		} else {
			log.UnzipDir = filepath.Join(extractDir, "jdk-"+javaVersion)
		}
	} else {
		// For tar.gz format, processing logic can be added here
		// Currently only implements zip format extraction
		errorMsg := fmt.Sprintf("tar.gz format extraction not yet implemented: %s", fullFilePath)
		log.Success = false
		log.Error = errorMsg
		return log, fmt.Errorf("%s", errorMsg)
	}

	log.Success = true
	return log, nil
}
