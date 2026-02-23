package utils

import (
	"fmt"
	"time"
)

// ProgressDisplay progress display struct
type ProgressDisplay struct {
	done chan bool
}

// NewProgressDisplay creates a new progress display instance
func NewProgressDisplay() *ProgressDisplay {
	return &ProgressDisplay{
		done: make(chan bool),
	}
}

// StartUnzipProgress starts unzip progress display
func (pd *ProgressDisplay) StartUnzipProgress(processedFiles *int, totalFiles int) {
	SafeGo(func() {
		for {
			select {
			case <-pd.done:
				// Print final progress before stopping
				return
			default:
				if totalFiles > 1 {
					// Print unzip progress
					PrintDownloadInfo("Unzipping", fmt.Sprintf("%d", *processedFiles), fmt.Sprintf("%d files", totalFiles), "")
				}
				time.Sleep(1 * time.Second)
			}
		}
	})
}

// Stop stops the progress display
func (pd *ProgressDisplay) Stop() {
	close(pd.done)
}
