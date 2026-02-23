package utils

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"sync"
	"time"

	"pi/internal/common"
)

type DownloadConfig struct {
	URL           string
	OutputPath    string
	Concurrency   int
	ChunkSize     int64
	MaxRetries    int
	ResumeEnabled bool
}

type URLAttempt struct {
	URL        string `json:"url"`
	Success    bool   `json:"success"`
	Reason     string `json:"reason"`
	StatusCode int    `json:"status_code,omitempty"`
}

func fileExists(filePath string) bool {
	_, err := os.Stat(filePath)
	return !os.IsNotExist(err)
}

// createHTTPClient creates an HTTP client that supports proxy
func createHTTPClient() *http.Client {
	// Create default transport configuration
	transport := &http.Transport{
		Proxy: http.ProxyFromEnvironment, // Read proxy settings from environment variables
	}

	return &http.Client{
		Timeout:   60 * time.Second,
		Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return errors.New("too many redirects")
			}
			return nil
		},
	}
}

func saveDownloadStatus(status *common.DownloadStatus) error {
	statusPath := status.FileName + ".status"
	file, err := os.Create(statusPath)
	if err != nil {
		return err
	}
	defer file.Close()

	encode := json.NewEncoder(file)
	return encode.Encode(status)
}

func GetFileSize(url string) (int64, string, error) {
	// Create request to get file size
	req, err := http.NewRequest("HEAD", url, nil)
	if err != nil {
		return 0, "", err
	}

	// Add User-Agent header
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	// Send request
	client := createHTTPClient()
	// checkProxyValidity(client)

	resp, err := client.Do(req)
	if err != nil {
		return 0, "", err
	}
	defer resp.Body.Close()

	// Check status code
	if resp.StatusCode != http.StatusOK {
		return 0, "", fmt.Errorf("HTTP request failed with status code: %d", resp.StatusCode)
	}

	// Get file size
	contentLength := resp.ContentLength
	lastModified := resp.Header.Get("Last-Modified")

	// If no Content-Length header, try sending GET request and reading response body to get file size
	if contentLength == -1 {
		// Create GET request
		getReq, err := http.NewRequest("GET", url, nil)
		if err != nil {
			// If GET request fails, still return -1 but don't report error
			return -1, lastModified, nil
		}

		// Add User-Agent header
		getReq.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")

		// Send GET request
		getClient := createHTTPClient()
		getResp, err := getClient.Do(getReq)
		if err != nil {
			// If GET request fails, still return -1 but don't report error
			return -1, lastModified, nil
		}
		defer getResp.Body.Close()

		// Read response body to get file size
		buffer := make([]byte, 4096)
		var totalSize int64
		for {
			n, err := getResp.Body.Read(buffer)
			if n > 0 {
				totalSize += int64(n)
			}
			if err != nil {
				break
			}
		}

		// Return actual read file size
		return totalSize, lastModified, nil
	}

	return contentLength, lastModified, nil
}
func checkProxyValidity(client *http.Client) {
	// Try to send a simple request through proxy
	testURL := "https://www.google.com"
	req, err := http.NewRequest("HEAD", testURL, nil)
	if err != nil {
		common.Log.Errorf("Failed to create test request: %v\n", err)
		return
	}

	// Record request information
	common.Log.Errorf("Testing proxy connectivity to: %s\n", testURL)

	// Send test request
	start := time.Now()
	resp, err := client.Do(req)
	duration := time.Since(start)

	if err != nil {
		common.Log.Errorf("Proxy test failed: %v\n", err)
		common.Log.Errorf("This indicates the proxy is not working properly\n")
	} else {
		defer resp.Body.Close()
		common.Log.Errorf("Proxy test successful!\n")
		common.Log.Errorf("Status code: %d\n", resp.StatusCode)
		common.Log.Errorf("Response time: %v\n", duration)
		common.Log.Errorf("Proxy is working correctly\n")
	}
}

// ProgressReader is a custom io.Reader for real-time download progress updates
type ProgressReader struct {
	reader          io.Reader
	status          *common.DownloadStatus
	mu              *sync.Mutex
	chunkIdx        int
	readSoFar       int64
	lastUpdate      int64
	updateThreshold int64 // Update threshold to reduce lock operation frequency
}

// Read implements io.Reader interface, updates progress on each data read
func (pr *ProgressReader) Read(p []byte) (n int, err error) {
	n, err = pr.reader.Read(p)
	if n > 0 {
		pr.readSoFar += int64(n)
		// Update progress only when accumulated read data reaches threshold to reduce lock operations
		if pr.readSoFar-pr.lastUpdate >= pr.updateThreshold {
			pr.mu.Lock()
			pr.status.Downloaded += pr.readSoFar - pr.lastUpdate
			// Ensure not to exceed total size
			if pr.status.Downloaded > pr.status.TotalSize {
				pr.status.Downloaded = pr.status.TotalSize
			}
			pr.lastUpdate = pr.readSoFar
			pr.mu.Unlock()
		}
	}
	return n, err
}

func downloadChunk(url string, outputPath string, start int64, end int64, chunkIndex int, status *common.DownloadStatus, wg *sync.WaitGroup, mu *sync.Mutex, retries int) error {
	defer wg.Done()

	for attempt := 0; attempt <= retries; attempt++ {
		if attempt > 0 {
			common.Log.Infof("Retrying to download chunk #%d, attempt %d/%d\n", chunkIndex, attempt, retries)
			time.Sleep(time.Duration(attempt) * time.Second)
		}

		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			common.Log.Infof("Chunk #%d failed to create request: %v\n", chunkIndex, err)
			continue
		}

		// Add User-Agent and Accept headers
		req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
		req.Header.Set("Accept", "*/*")

		// Set Range header
		rangeHeader := fmt.Sprintf("bytes=%d-%d", start, end)
		req.Header.Set("Range", rangeHeader)

		// Create HTTP client with proxy support
		client := createHTTPClient()

		// Send request
		//fmt.Printf("Attempting to download chunk #%d, range %d-%d\n", chunkIndex, start, end)
		resp, err := client.Do(req)
		if err != nil {
			//fmt.Printf("Chunk #%d request failed: %v\n", chunkIndex, err)
			continue
		}

		// Check status code
		if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusPartialContent {
			resp.Body.Close()
			//fmt.Printf("Chunk #%d download failed, status code: %d\n", chunkIndex, resp.StatusCode)
			continue
		}

		// Check Content-Length in response header
		contentLength := resp.ContentLength
		if contentLength > 0 {
			//fmt.Printf("Chunk #%d response content length: %d bytes\n", chunkIndex, contentLength)
		}

		// Ensure output directory exists
		dir := filepath.Dir(outputPath)
		if err := os.MkdirAll(dir, 0755); err != nil {
			resp.Body.Close()
			//fmt.Printf("Chunk #%d failed to create directory: %v\n", chunkIndex, err)
			continue
		}

		// Open temporary file
		tempFileName := fmt.Sprintf("%s.chunk%d", outputPath, chunkIndex)
		file, err := os.Create(tempFileName)
		if err != nil {
			resp.Body.Close()
			//	fmt.Printf("Chunk #%d failed to create temporary file: %v\n", chunkIndex, err)
			continue
		}

		// Create progress reader
		// Set update threshold to 1MB to reduce lock operations
		updateThreshold := int64(1024 * 1024) // 1MB
		progressReader := &ProgressReader{
			reader:          resp.Body,
			status:          status,
			mu:              mu,
			chunkIdx:        chunkIndex,
			readSoFar:       0,
			lastUpdate:      0,
			updateThreshold: updateThreshold,
		}

		// Write data (using progress reader)
		writer := bufio.NewWriter(file)
		bytesWritten, err := io.Copy(writer, progressReader)
		resp.Body.Close()
		writer.Flush()
		file.Close()

		if err != nil {
			os.Remove(tempFileName)
			//fmt.Printf("Chunk #%d failed to write data: %v\n", chunkIndex, err)
			continue
		}

		// Update remaining progress (if any)
		if progressReader.readSoFar > progressReader.lastUpdate {
			mu.Lock()
			progressReader.status.Downloaded += progressReader.readSoFar - progressReader.lastUpdate
			if progressReader.status.Downloaded > progressReader.status.TotalSize {
				progressReader.status.Downloaded = progressReader.status.TotalSize
			}
			mu.Unlock()
		}

		// Verify written bytes (allow partial content)
		//expectedSize := end - start + 1
		//fmt.Printf("Chunk #%d actually written: %d bytes, expected: %d bytes\n", chunkIndex, bytesWritten, expectedSize)

		// No longer strictly require exact byte match, accept actually downloaded content
		if bytesWritten == 0 {
			os.Remove(tempFileName)
			common.Log.Infof("Chunk #%d downloaded 0 bytes, retrying\n", chunkIndex)
			continue
		}

		// Update status (mark chunk as completed)
		mu.Lock()
		status.CompletedChunks[chunkIndex] = true
		if status.Downloaded >= status.TotalSize {
			status.IsCompleted = true
		}
		mu.Unlock()

		// Save status
		saveDownloadStatus(status)

		//fmt.Printf("Chunk #%d downloaded successfully\n", chunkIndex)
		return nil
	}

	return fmt.Errorf("Chunk #%d download failed, maximum retries reached", chunkIndex)
}

func mergeChunks(outputPath string, totalChunks int) error {
	// Create output file
	outputFile, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer outputFile.Close()

	// Merge all chunks
	for i := 0; i < totalChunks; i++ {
		chunkPath := fmt.Sprintf("%s.chunk%d", outputPath, i)
		chunkFile, err := os.Open(chunkPath)
		if err != nil {
			return err
		}

		// Copy chunk content to output file
		if _, err := io.Copy(outputFile, chunkFile); err != nil {
			chunkFile.Close()
			return err
		}

		chunkFile.Close()
		// Delete temporary chunk file
		os.Remove(chunkPath)
	}

	return nil
}

func cleanupStatusFile(fileName string) {
	statusPath := fileName + ".status"
	if fileExists(statusPath) {
		os.Remove(statusPath)
	}
}

func DownloadProcFile(url, filepath string) error {
	if intervalTime.IsZero() {
		intervalTime = time.Now()
	}
	resp, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("failed to download file: %w", err)
	}
	defer resp.Body.Close()

	out, err := os.Create(filepath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	if err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}

func DownloadFile(config DownloadConfig, name, version string) error {
	if intervalTime.IsZero() {
		intervalTime = time.Now()
	}
	// Get base output path
	baseOutputPath := config.OutputPath
	fileName := baseOutputPath
	leftContent := fmt.Sprintf("%s %s", name, version)
	PrintDownloadInfo(leftContent, "--", "--", "--")
	// Check if baseOutputPath is empty
	if fileName == "" {
		// If no output path specified, extract full file name from URL
		parts := strings.Split(config.URL, "/")
		fileName = parts[len(parts)-1]
	} else {
		// Check if baseOutputPath is a directory
		if fileInfo, err := os.Stat(baseOutputPath); err == nil && fileInfo.IsDir() {
			// If it's a directory, extract file name from URL and combine
			parts := strings.Split(config.URL, "/")
			urlFileName := parts[len(parts)-1]
			fileName = filepath.Join(baseOutputPath, urlFileName)
		}
	}

	// Get file size
	var lastModified string
	fileSize, lastModified, err := GetFileSize(config.URL)
	totalSize := fileSize // Update external totalSize variable
	if err != nil {
		return err
	}

	// Calculate number of chunks
	totalChunks := 1
	chunkSize := config.ChunkSize

	// If file is larger than specified size, enable segmented download
	if totalSize > chunkSize && chunkSize > 0 {
		totalChunks = int((totalSize + chunkSize - 1) / chunkSize)
	} else if totalSize > 0 {
		chunkSize = totalSize
	}

	// Create new download status, force use user-specified output path
	status := &common.DownloadStatus{
		URL:             config.URL,
		FileName:        fileName, // Directly use complete fileName
		TotalSize:       fileSize,
		Downloaded:      0,
		IsCompleted:     false,
		LastModified:    lastModified,
		ChunkSize:       chunkSize,
		TotalChunks:     totalChunks,
		CompletedChunks: make([]bool, totalChunks),
	}

	// Start progress display
	done := make(chan bool)
	startTime := time.Now() // Record task start time
	SafeGo(func() {
		for {
			select {
			case <-done:
				return
			default:
				currentDownloaded := status.Downloaded
				currentSize := formatFileSize(currentDownloaded)
				totalSizeStr := formatFileSize(status.TotalSize)

				// Calculate download speed
				timeElapsed := time.Since(startTime).Seconds()
				if currentDownloaded == 0 {
					PrintDownloadInfo(leftContent, currentSize, totalSizeStr, "--")
				} else {
					speed := float64(currentDownloaded) / timeElapsed
					speedStr := formatSpeed(speed)
					PrintDownloadInfo(leftContent, currentSize, totalSizeStr, speedStr)
				}
				time.Sleep(1 * time.Second)
			}
		}
	})

	// Start concurrent download
	var wg sync.WaitGroup
	var mu sync.Mutex
	// Use semaphore to control concurrency
	semaphore := make(chan struct{}, config.Concurrency)

	for i := 0; i < status.TotalChunks; i++ {
		// Skip completed chunks
		if status.CompletedChunks[i] {
			continue
		}

		// Acquire semaphore, limit concurrency
		semaphore <- struct{}{}

		start := int64(i) * status.ChunkSize
		end := start + status.ChunkSize - 1
		if end >= status.TotalSize {
			end = status.TotalSize - 1
		}

		// Create a new WaitGroup for each chunk
		chunkWg := &sync.WaitGroup{}
		chunkWg.Add(1)

		wg.Add(1)
		SafeGo(func() {
			defer wg.Done()
			defer func() {
				// Release semaphore
				<-semaphore
			}()

			// Save parameters to local variables to avoid closure reference issues
			localI, localStart, localEnd, localChunkWg := i, start, end, chunkWg
			// Call downloadChunk, it will call chunkWg.Done() when completed
			downloadChunk(status.URL, fileName, localStart, localEnd, localI, status, localChunkWg, &mu, config.MaxRetries)

			// Wait for downloadChunk to complete
			localChunkWg.Wait()
		})
	}

	// Wait for all downloads to complete
	wg.Wait()
	close(semaphore)

	// Stop progress display
	done <- true

	// Check if all chunks have been downloaded
	allCompleted := true
	for _, completed := range status.CompletedChunks {
		if !completed {
			allCompleted = false
			break
		}
	}

	if !allCompleted {
		common.Log.Infof("\nSome chunks failed to download, please retry")
		return errors.New("Download not completed")
	}

	// Merge chunks
	common.Log.Infof("\nMerging chunks...")
	// Ensure fileName is a complete file path, not a directory
	if fileInfo, err := os.Stat(fileName); err == nil && fileInfo.IsDir() {
		// If fileName is a directory, use file name from URL
		urlFileName := filepath.Base(status.URL)
		fileName = filepath.Join(fileName, urlFileName)
	}
	if mergeErr := mergeChunks(fileName, status.TotalChunks); mergeErr != nil {
		return mergeErr
	}

	// Update status
	status.IsCompleted = true

	// Clean up status file
	cleanupStatusFile(fileName)

	common.Log.Infof("Download completed!")
	return nil
}

// formatFileSize formats byte count into human-readable file size
func formatFileSize(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

// formatSpeed formats bytes/second into human-readable download speed
func formatSpeed(bytesPerSecond float64) string {
	const unit = 1024
	if bytesPerSecond < unit {
		return fmt.Sprintf("%.1f B/s", bytesPerSecond)
	}
	div, exp := unit, 0
	for n := bytesPerSecond / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB/s", bytesPerSecond/float64(div), "KMGTPE"[exp])
}
