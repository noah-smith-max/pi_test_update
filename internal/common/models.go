package common

// DownloadStatus download status information
type DownloadStatus struct {
	URL             string `json:"url"`
	FileName        string `json:"filename"`
	TotalSize       int64  `json:"total_size"`
	Downloaded      int64  `json:"downloaded"`
	IsCompleted     bool   `json:"is_completed"`
	LastModified    string `json:"last_modified"`
	ChunkSize       int64  `json:"chunk_size"`
	TotalChunks     int    `json:"total_chunks"`
	CompletedChunks []bool `json:"completed_chunks"`
}

// FileDownloadInfo file download information
type FileDownloadInfo struct {
	FileName     string `json:"filename"`
	URL          string `json:"url"`
	Size         int64  `json:"size,omitempty"`
	DownloadPath string `json:"download_path,omitempty"`
}

// DownloadResult download result
type DownloadResult struct {
	FileName      string  `json:"filename"`
	URL           string  `json:"url"`
	Error         string  `json:"error,omitempty"`
	Duration      float64 `json:"duration_seconds,omitempty"` // Download duration in seconds
	ProcessResult string  `json:"process_result,omitempty"`   // Processing result
}

// DownloadProgress download progress callback function type
type DownloadProgress func(filename string, percentage float64, downloaded, total int64, speed float64)
