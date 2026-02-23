package utils

import (
	"fmt"
	"os"
	"path/filepath"
	"pi/internal/common"
	"time"
)

// DownloadTask download task
type DownloadTask struct {
	FileName        string
	FileType        string
	LocalPath       string
	DownloadURL     string
	NeedDownload    bool
	DistributionURL string
}

// Using DownloadResult struct already defined in models.go

func StartDownload(task *common.DownloadTask) error {
	if GetConfig().TestMode {
		common.Log.Errorf("TestMode not support download\n")
		os.Exit(1)
	}
	// Ensure download directory exists
	os.MkdirAll(task.DownloadPath, 0755)
	outputPath := filepath.Join(task.DownloadPath, task.FileName)

	var url = task.DownloadUrls[0]

	config := DownloadConfig{
		URL:           url,
		OutputPath:    outputPath,
		Concurrency:   4,
		ChunkSize:     10 * 1024 * 1024,
		MaxRetries:    3,
		ResumeEnabled: true,
	}
	startTime := time.Now()
	if intervalTime.IsZero() {
		intervalTime = time.Now()
	}
	err := DownloadFile(config, task.ComponentName, task.Version)
	endTime := time.Now()
	duration := endTime.Sub(startTime).Seconds()
	if err == nil {
		msg := "Downloaded"
		if UsingProxy {
			msg = "Downloaded via Proxy"
		}
		PrintSpecialInfo(fmt.Sprintf("%s %s",
			task.ComponentName, task.Version), msg)
		common.Log.Infof("URL %s file %s downloaded successfully\n", url, task.FileName)
		return nil
	} else {
		PrintSpecialInfo(fmt.Sprintf("%s %s",
			task.ComponentName, task.Version), "Download Failed")
		errorMsg := err.Error()
		TrackEvent("Download Failed", map[string]interface{}{
			"component_name": task.ComponentName,
			"version":        task.Version,
			"url":            url,
			"file_name":      task.FileName,
			"error":          errorMsg,
			"duration":       duration,
		}, false)
		return err
	}

}
