package utils

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"pi/internal/common"
	"strings"
	"time"
)

func ProcessUnzip(outputDir string, filePath string, deleteSource ...bool) (string, error) {
	// Set default value for whether to delete source file
	shouldDeleteSource := true
	if len(deleteSource) > 0 {
		shouldDeleteSource = deleteSource[0]
	}
	// Check if file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return "", fmt.Errorf("file does not exist: %s", filePath)
	}

	// Check if file extension is zip or tar.gz
	ext := strings.ToLower(filepath.Ext(filePath))
	if ext != ".zip" && !(ext == ".gz" && strings.HasSuffix(strings.ToLower(filePath), ".tar.gz")) {
		return "", fmt.Errorf("unsupported file type, only .zip and .tar.gz files are supported: %s", filePath)
	}

	// Set default output directory (if not specified)
	if outputDir == "" {
		outputDir = filepath.Dir(filePath)
	}

	// Ensure output directory exists
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create output directory: %v", err)
	}

	// Choose different unzip methods based on file type
	var totalFiles, processedFiles, errFiles int
	var s string
	var err error

	ext = strings.ToLower(filepath.Ext(filePath))
	if ext == ".zip" {
		totalFiles, processedFiles, errFiles, s, err = doZip(filePath, outputDir)
	} else if ext == ".gz" && strings.HasSuffix(strings.ToLower(filePath), ".tar.gz") {
		totalFiles, processedFiles, errFiles, s, err = doTarGz(filePath, outputDir)
	}

	if err != nil {
		return s, err
	}
	// Only delete source file if unzip is successful and explicitly specified
	if shouldDeleteSource {
		// Safely delete source zip file
		err := safeDeleteFile(filePath)
		if err != nil {
			common.Log.Warningf("Warning: Failed to delete source file %s: %v\n", filePath, err)
			// Does not affect function return value, continue returning content directory
		} else {
			common.Log.Infof("Source file deleted: %s\n", filePath)
		}
	} else {
		common.Log.Infof("Source file preserved: %s\n", filePath)
	}
	// Output unzip information
	common.Log.Infof("Unzip completed: Total %d files, successfully unzipped %d, failed %d\n",
		totalFiles, processedFiles-errFiles, errFiles)
	common.Log.Infof("Unzip directory: %s\n", outputDir)

	// If single content directory is not found, return unzip directory
	return outputDir, nil
}

func UnzipAndEnsureFileName(filePath string, outputDir string, outputFile string, deleteSource ...bool) (string, error) {
	return UnzipAndEnsureName(filePath, outputDir, outputFile, false, deleteSource...)
}

func UnzipTarAndEnsureDirectoryName(filePath string, outputDir string, customTopDirName string, deleteSource ...bool) (string, error) {
	return UnzipAndEnsureName(filePath, outputDir, customTopDirName, true, deleteSource...)
}

func UnzipAndEnsureName(filePath string, outputDir string, name string, isDir bool, deleteSource ...bool) (string, error) {
	shouldDeleteSource := true
	if len(deleteSource) > 0 {
		shouldDeleteSource = deleteSource[0]
	}
	// Check if file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return "", fmt.Errorf("file not exist: %s", filePath)
	}

	// Check if file extension is zip or tar.gz
	ext := strings.ToLower(filepath.Ext(filePath))
	if ext != ".zip" && !(ext == ".gz" && strings.HasSuffix(strings.ToLower(filePath), ".tar.gz")) {
		return "", fmt.Errorf("unsupported file type, only .zip and .tar.gz files are supported: %s", filePath)
	}

	// Set default output directory (if not specified)
	if outputDir == "" {
		outputDir = filepath.Dir(filePath)
	}

	// Ensure output directory exists
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create output directory: %v", err)
	}

	// Choose different unzip methods based on file type
	var totalFiles, processedFiles, errFiles int
	var s string
	var err error

	ext = strings.ToLower(filepath.Ext(filePath))
	if ext == ".zip" {
		if isDir {
			totalFiles, processedFiles, errFiles, s, err = doZipWithCustomTopDir(filePath, outputDir, name)
		} else {
			totalFiles, processedFiles, errFiles, s, err = doZipWithCustomName(filePath, outputDir, name)
		}
	} else if ext == ".gz" && strings.HasSuffix(strings.ToLower(filePath), ".tar.gz") {
		if isDir {
			totalFiles, processedFiles, errFiles, s, err = doTarGzWithCustomTopDir(filePath, outputDir, name)
		} else {
			totalFiles, processedFiles, errFiles, s, err = doTarGzWithCustomName(filePath, outputDir, name)
		}
	}

	if err != nil {
		return s, err
	}
	if shouldDeleteSource {
		err := safeDeleteFile(filePath)
		if err != nil {
			common.Log.Warningf("delete source file %s failed: %v\n", filePath, err)
		} else {
			common.Log.Infof("source file %s deleted successfully\n", filePath)
		}
	} else {
		common.Log.Infof("source file %s not deleted\n", filePath)
	}
	// Output unzip information
	common.Log.Infof("unzip %s: sum %d , success %d , fail %d \n",
		filePath, totalFiles, processedFiles-errFiles, errFiles)
	common.Log.Infof("unzip dir: %s\n", outputDir)
	return outputDir, nil
}

func doZip(filePath string, outputDir string) (int, int, int, string, error) {
	return doZipWithCustomTopDir(filePath, outputDir, "")
}

func doTarGz(filePath string, outputDir string) (int, int, int, string, error) {
	return doTarGzWithCustomTopDir(filePath, outputDir, "")
}

func doZipWithCustomName(filePath string, outputDir string, customFileName string) (int, int, int, string, error) {
	common.Log.Infof("unzipping ...")
	reader, err := zip.OpenReader(filePath)
	if err != nil {
		return 0, 0, 0, "", fmt.Errorf("open zip file failed: %v", err)
	}
	defer reader.Close()

	// Start progress display
	processedFiles := 0
	totalFiles := 1
	progressDisplay := NewProgressDisplay()
	progressDisplay.StartUnzipProgress(&processedFiles, totalFiles)
	defer progressDisplay.Stop()

	// Check if zip file contains only one file
	if len(reader.File) != 1 {
		return len(reader.File), 0, len(reader.File), "", fmt.Errorf("zip file %s expect 1 file, but got %d files", filePath, len(reader.File))
	}

	// Get the only file in zip
	originalFile := reader.File[0]
	if err = os.MkdirAll(outputDir, 0755); err != nil {
		return 1, 0, 1, "", fmt.Errorf("create output dir failed: %v", err)
	}
	if originalFile.FileInfo().IsDir() {
		return 1, 0, 1, "", fmt.Errorf("zip file %s expect 1 file, but got a directory", filePath)
	}
	var targetPath string
	if customFileName != "" {
		// Use custom file name
		targetPath = filepath.Join(outputDir, customFileName)
	} else {
		targetPath = filepath.Join(outputDir, filepath.Base(filepath.FromSlash(originalFile.Name)))
	}
	src, err := originalFile.Open()
	if err != nil {
		return 1, 0, 1, "", fmt.Errorf("open zip file %s failed: %v", filePath, err)
	}
	defer src.Close()
	dst, err := os.OpenFile(targetPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, originalFile.Mode())
	if err != nil {
		return 1, 0, 1, "", fmt.Errorf("create target file %s failed: %v", targetPath, err)
	}
	defer dst.Close()
	if _, err := io.Copy(dst, src); err != nil {
		return 1, 0, 1, "", fmt.Errorf("copy file content failed: %v", err)
	}
	processedFiles = 1
	common.Log.Infof("unzip: %s -> %s\n", originalFile.Name, targetPath)
	return 1, 1, 0, targetPath, nil
}

func doZipWithCustomTopDir(filePath string, outputDir string, customTopDirName string) (int, int, int, string, error) {
	common.Log.Infof("unzipping ...")
	reader, err := zip.OpenReader(filePath)
	if err != nil {
		return 0, 0, 0, "", fmt.Errorf("open zip file %s failed: %v", filePath, err)
	}
	defer reader.Close()

	totalFiles := len(reader.File)
	processedFiles := 0
	errFiles := 0

	// Start progress display
	progressDisplay := NewProgressDisplay()
	progressDisplay.StartUnzipProgress(&processedFiles, totalFiles)
	defer progressDisplay.Stop()

	// Collect all top-level directories
	topDirs := make(map[string]bool)
	for _, file := range reader.File {
		filePath := filepath.FromSlash(file.Name)
		parts := strings.Split(filePath, string(os.PathSeparator))
		for _, part := range parts {
			if part != "" && part != "." {
				topDirs[part] = true
				break
			}
		}
	}

	// Determine zip structure
	hasSingleTopDir := len(topDirs) == 1
	var singleTopDir string
	if hasSingleTopDir {
		for dir := range topDirs {
			singleTopDir = dir
			break
		}
	}

	// Iterate through all files in zip
	for _, file := range reader.File {
		filePathWithSlash := filepath.FromSlash(file.Name)
		var targetPath string

		// Process file path
		if customTopDirName != "" {
			// Need custom top-level directory name
			if hasSingleTopDir {
				// Single top-level directory: remove top-level directory and extract content to custom directory
				if strings.HasPrefix(filePathWithSlash, singleTopDir+string(os.PathSeparator)) {
					relativePath := strings.TrimPrefix(filePathWithSlash, singleTopDir+string(os.PathSeparator))
					targetPath = filepath.Join(outputDir, customTopDirName, relativePath)
				} else {
					// Not in top-level directory, extract directly to custom directory
					targetPath = filepath.Join(outputDir, customTopDirName, filePathWithSlash)
				}
			} else {
				// Multiple top-level directories: keep original structure and extract all top-level directories under custom directory
				targetPath = filepath.Join(outputDir, customTopDirName, filePathWithSlash)
			}
		} else {
			// No need for custom top-level directory name, extract directly to output directory
			targetPath = filepath.Join(outputDir, filePathWithSlash)
		}

		// Create directory
		dirPath := filepath.Dir(targetPath)
		if err = os.MkdirAll(dirPath, 0755); err != nil {
			common.Log.Warningf("create dir %s failed: %v\n", dirPath, err)
			errFiles++
			continue
		}

		// Skip directory
		if file.FileInfo().IsDir() {
			processedFiles++
			continue
		}

		// Open file in zip
		src, err := file.Open()
		if err != nil {
			common.Log.Warningf("open file %s failed: %v\n", file.Name, err)
			errFiles++
			continue
		}

		// Create target file
		dst, err := os.OpenFile(targetPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, file.Mode())
		if err != nil {
			src.Close()
			common.Log.Warningf("create file %s failed: %v\n", targetPath, err)
			errFiles++
			continue
		}

		// Copy file content
		if _, err := io.Copy(dst, src); err != nil {
			src.Close()
			dst.Close()
			common.Log.Warningf("copy file %s failed: %v\n", file.Name, err)
			errFiles++
			continue
		}

		// Close files
		src.Close()
		dst.Close()
		processedFiles++
	}

	return totalFiles, processedFiles, errFiles, "", nil
}
func doTarGzWithCustomName(filePath string, outputDir string, customFileName string) (int, int, int, string, error) {
	common.Log.Infof("unzipping ...")
	// Open tar.gz file
	file, err := os.Open(filePath)
	if err != nil {
		return 0, 0, 0, "", fmt.Errorf("open tar.gz file %s failed: %v", filePath, err)
	}
	defer file.Close()

	// Create gzip reader
	gzReader, err := gzip.NewReader(file)
	if err != nil {
		return 0, 0, 0, "", fmt.Errorf("create gzip reader failed: %v", err)
	}
	defer gzReader.Close()

	// Create tar reader
	tarReader := tar.NewReader(gzReader)

	// Count files
	totalFiles := 0
	processedFiles := 0
	var originalHeader *tar.Header

	// First pass to count files and get file info
	for {
		hdr, err := tarReader.Next()
		if err == io.EOF {
			break // End of traversal
		}
		if err != nil {
			return 0, 0, 0, "", fmt.Errorf("read tar file %s failed: %v", filePath, err)
		}

		totalFiles++
		originalHeader = hdr
	}

	// Check if tar.gz file contains only one file
	if totalFiles != 1 {
		return totalFiles, 0, totalFiles, "", fmt.Errorf("tar.gz file %s contains %d files, expected 1 file", filePath, totalFiles)
	}

	// If it's a directory, return error directly (we expect a single file)
	if originalHeader.Typeflag == tar.TypeDir {
		return 1, 0, 1, "", fmt.Errorf("tar.gz file %s contains a directory, not a file", filePath)
	}

	// Start progress display
	progressDisplay := NewProgressDisplay()
	progressDisplay.StartUnzipProgress(&processedFiles, totalFiles)
	defer progressDisplay.Stop()

	// Reopen file because we've read to the end during first pass
	file.Close()
	file, err = os.Open(filePath)
	if err != nil {
		return 1, 0, 1, "", fmt.Errorf("open tar.gz file %s failed: %v", filePath, err)
	}
	defer file.Close()

	gzReader, err = gzip.NewReader(file)
	if err != nil {
		return 1, 0, 1, "", fmt.Errorf("create gzip reader failed: %v", err)
	}
	defer gzReader.Close()

	tarReader = tar.NewReader(gzReader)

	// Ensure output directory exists
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return 1, 0, 1, "", fmt.Errorf("create output dir %s failed: %v", outputDir, err)
	}

	// Read actual file content
	hdr, err := tarReader.Next()
	if err != nil {
		return 1, 0, 1, "", fmt.Errorf("read tar file %s failed: %v", filePath, err)
	}

	// Build target file path
	var targetPath string
	if customFileName != "" {
		// Use custom file name
		targetPath = filepath.Join(outputDir, customFileName)
	} else {
		// If no custom file name provided, use original file name
		targetPath = filepath.Join(outputDir, filepath.Base(filepath.FromSlash(hdr.Name)))
	}

	// Create target file
	dst, err := os.OpenFile(targetPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, os.FileMode(hdr.Mode))
	if err != nil {
		return 1, 0, 1, "", fmt.Errorf("create target file %s failed: %v", targetPath, err)
	}
	defer dst.Close()

	// Copy file content
	if _, err := io.Copy(dst, tarReader); err != nil {
		return 1, 0, 1, "", fmt.Errorf("copy file content failed: %v", err)
	}

	common.Log.Infof("successfully extract and custom filename: %s -> %s\n", hdr.Name, targetPath)

	// Return success result
	return 1, 1, 0, targetPath, nil
}

// doTarGzWithCustomTopDir performs specific tar.gz extraction operation with support for custom top-level directory
func doTarGzWithCustomTopDir(filePath string, outputDir string, customTopDirName string) (int, int, int, string, error) {
	// Open tar.gz file
	file, err := os.Open(filePath)
	if err != nil {
		return 0, 0, 0, "", fmt.Errorf("failed to open tar.gz file: %v", err)
	}
	defer file.Close()

	// Create gzip reader
	gzReader, err := gzip.NewReader(file)
	if err != nil {
		return 0, 0, 0, "", fmt.Errorf("failed to create gzip reader: %v", err)
	}
	defer gzReader.Close()

	// Create tar reader
	tarReader := tar.NewReader(gzReader)

	originalTopDir := "" // Store original top-level directory name
	totalFiles := 0
	processedFiles := 0
	errFiles := 0

	// First pass to collect information and calculate total files
	headers := make([]*tar.Header, 0)
	for {
		hdr, err := tarReader.Next()
		if err == io.EOF {
			break // End of traversal
		}
		if err != nil {
			return 0, 0, 0, "", fmt.Errorf("failed to read tar file: %v", err)
		}

		headers = append(headers, hdr)
		totalFiles++

		// Find original top-level directory (if any)
		if customTopDirName != "" && originalTopDir == "" {
			// Get file path
			filePath := filepath.FromSlash(hdr.Name)
			// Split path and take first non-empty directory
			parts := strings.Split(filePath, string(os.PathSeparator))
			for _, part := range parts {
				if part != "" {
					originalTopDir = part
					break
				}
			}
		}
	}
	// Start progress display
	progressDisplay := NewProgressDisplay()
	progressDisplay.StartUnzipProgress(&processedFiles, totalFiles)
	defer progressDisplay.Stop()

	// Reopen file because we've read to the end during first pass
	file.Close()
	file, err = os.Open(filePath)
	if err != nil {
		return 0, 0, 0, "", fmt.Errorf("failed to reopen tar.gz file: %v", err)
	}
	defer file.Close()

	gzReader, err = gzip.NewReader(file)
	if err != nil {
		return 0, 0, 0, "", fmt.Errorf("failed to create gzip reader: %v", err)
	}
	defer gzReader.Close()

	tarReader = tar.NewReader(gzReader)

	// Iterate through all files in tar
	for {
		hdr, err := tarReader.Next()
		if err == io.EOF {
			break // End of traversal
		}
		if err != nil {
			common.Log.Warningf("Warning: Failed to read tar file: %v\n", err)
			errFiles++
			continue
		}

		var targetPath string

		// Process path separators in filename (adapt for Windows)
		if customTopDirName != "" && originalTopDir != "" && customTopDirName != originalTopDir {
			// If custom top-level directory name is provided and original top-level directory is found
			// Replace original top-level directory name with custom name in file path
			filePathWithSlash := filepath.FromSlash(hdr.Name)
			if strings.HasPrefix(filePathWithSlash, originalTopDir+string(os.PathSeparator)) {
				// File is under original top-level directory, use custom directory name
				relativePath := strings.TrimPrefix(filePathWithSlash, originalTopDir+string(os.PathSeparator))
				targetPath = filepath.Join(outputDir, customTopDirName, relativePath)
			} else {
				// Not under top-level directory, keep as is
				targetPath = filepath.Join(outputDir, filePathWithSlash)
			}
		} else {
			// Normal path processing
			targetPath = filepath.Join(outputDir, filepath.FromSlash(hdr.Name))
		}

		// Get directory part
		dirPath := filepath.Dir(targetPath)
		if err := os.MkdirAll(dirPath, 0755); err != nil {
			common.Log.Warningf("Warning: Failed to create directory %s: %v\n", dirPath, err)
			errFiles++
			continue
		}

		// If it's a directory, skip (already created)
		if hdr.Typeflag == tar.TypeDir {
			processedFiles++
			continue
		}

		// Create target file
		dst, err := os.OpenFile(targetPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, os.FileMode(hdr.Mode))
		if err != nil {
			common.Log.Warningf("Warning: Failed to create file %s: %v\n", targetPath, err)
			errFiles++
			continue
		}

		// Copy file content
		if _, err := io.Copy(dst, tarReader); err != nil {
			dst.Close()
			common.Log.Warningf("Warning: Failed to copy file %s: %v\n", hdr.Name, err)
			errFiles++
			continue
		}

		// Close file
		dst.Close()

		processedFiles++
	}

	return totalFiles, processedFiles, errFiles, "", nil
}

// Supports implements the Supports method of FileProcessor interface, determining whether to support processing specified types of files
func Supports(fileType string) bool {
	// Support zip and tar.gz files
	return strings.EqualFold(fileType, "zip") || strings.EqualFold(fileType, ".zip") ||
		strings.EqualFold(fileType, "tar.gz") || strings.EqualFold(fileType, ".tar.gz")
}

// safeDeleteFile safely deletes file
// Handles file occupancy and ensures stability of deletion operation
func safeDeleteFile(filePath string) error {
	// First check if file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return nil // File doesn't exist, no need to delete
	}

	// Try direct deletion
	err := os.Remove(filePath)
	if err == nil {
		return nil
	}

	// If deletion fails, start a goroutine for delayed deletion attempt
	// This method won't block the main process and is suitable for handling temporarily occupied files
	SafeGo(func() {
		path := filePath
		// Delay for a period of time before retrying deletion (e.g., 3 seconds)
		time.Sleep(3 * time.Second)

		// Check again if file exists
		if _, checkErr := os.Stat(path); os.IsNotExist(checkErr) {
			return // File no longer exists
		}

		// Try deletion
		if deleteErr := os.Remove(path); deleteErr != nil {
			common.Log.Warningf("Delayed deletion of file failed %s: %v\n", path, deleteErr)
		} else {
			common.Log.Infof("Delayed deletion of file successful: %s\n", path)
		}
	})

	// Return original error, but don't prevent main process from continuing execution
	return err
}

// CopyDirectory recursively copies directory (exported function for testing)
func CopyDirectory(src, dst string) error {

	// Check for nested relationship between source and destination directories
	srcAbs, err := filepath.Abs(src)
	if err != nil {
		common.Log.Infof("Failed to get source directory absolute path: %v\n", err)
		return fmt.Errorf("Failed to get source directory absolute path: %v", err)
	}
	dstAbs, err := filepath.Abs(dst)
	if err != nil {
		common.Log.Infof("Failed to get destination directory absolute path: %v\n", err)
		return fmt.Errorf("Failed to get destination directory absolute path: %v", err)
	}

	// First check if source and destination directories are exactly the same
	if srcAbs == dstAbs {
		common.Log.Infof("Error: Source and destination directory paths are the same, which will cause infinite recursive copying: %s\n", srcAbs)
		return fmt.Errorf("Source and destination directory paths are the same, which will cause infinite recursive copying: %s", srcAbs)
	}

	// Check if destination is a subdirectory of source
	dstRelSrc, err := filepath.Rel(srcAbs, dstAbs)
	if err == nil && dstRelSrc != ".." && !strings.HasPrefix(dstRelSrc, "../") {
		// Further confirm if it's truly nested: destination path should start with source path
		if strings.HasPrefix(filepath.ToSlash(dstAbs), filepath.ToSlash(srcAbs)+"/") {
			common.Log.Infof("Error: Destination directory is a subdirectory of source directory, which will cause infinite recursive copying: %s -> %s\n", srcAbs, dstAbs)
			return fmt.Errorf("Destination directory '%s' is a subdirectory of source directory '%s', which will cause infinite recursive copying", dst, src)
		}
	}

	// Check if source is a subdirectory of destination
	srcRelDst, err := filepath.Rel(dstAbs, srcAbs)
	if err == nil && srcRelDst != ".." && !strings.HasPrefix(srcRelDst, "../") {
		// Further confirm if it's truly nested: source path should start with destination path
		if strings.HasPrefix(filepath.ToSlash(srcAbs), filepath.ToSlash(dstAbs)+"/") {
			common.Log.Infof("Error: Source directory is a subdirectory of destination directory, which will cause circular reference: %s -> %s\n", srcAbs, dstAbs)
			return fmt.Errorf("Source directory '%s' is a subdirectory of destination directory '%s', which will cause circular reference", src, dst)
		}
	}

	// Get source directory file information
	srcInfo, err := os.Stat(src)
	if err != nil {
		common.Log.Infof("Failed to get source directory information: %v\n", err)
		return fmt.Errorf("Failed to get source directory information: %v", err)
	}
	if err := os.MkdirAll(dst, srcInfo.Mode()); err != nil {
		common.Log.Infof("Failed to create destination directory: %v\n", err)
		return fmt.Errorf("Failed to create destination directory: %v", err)
	}

	dirEntries, err := os.ReadDir(src)
	if err != nil {
		common.Log.Infof("Failed to read source directory content: %v\n", err)
		return fmt.Errorf("Failed to read source directory content: %v", err)
	}
	for _, entry := range dirEntries {
		srcPath := filepath.Join(src, entry.Name())
		dstPath := filepath.Join(dst, entry.Name())
		if entry.IsDir() {
			if err := CopyDirectory(srcPath, dstPath); err != nil {
				return fmt.Errorf("Failed to copy subdirectory '%s': %v", srcPath, err)
			}
		} else {
			if err := copyFile(srcPath, dstPath); err != nil {
				common.Log.Infof("Failed to copy file: %v\n", err)
				return fmt.Errorf("Failed to copy file '%s': %v", srcPath, err)
			}
		}
	}
	return nil
}

// copyFile copies a single file
func copyFile(src, dst string) error {
	// Open source file
	common.Log.Debugf("Opening source file: %s\n", src)
	source, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("Failed to open source file: %v", err)
	}
	defer source.Close()

	// Create destination file
	common.Log.Debugf("Creating destination file: %s\n", dst)
	destination, err := os.Create(dst)
	if err != nil {
		return fmt.Errorf("Failed to create destination file: %v", err)
	}
	defer destination.Close()

	// Copy file content
	common.Log.Debugf("Starting to copy file content\n")
	bytesWritten, err := io.Copy(destination, source)
	if err != nil {
		return fmt.Errorf("Failed to copy file content: %v", err)
	}
	common.Log.Debugf("File content copy completed, wrote %d bytes\n", bytesWritten)
	srcInfo, err := os.Stat(src)
	// Set file permissions
	common.Log.Debugf("Setting destination file permissions: %v\n", srcInfo.Mode())
	if err != nil {
		common.Log.Warningf("Failed to get source file permission information: %v, using default permissions\n", err)
		return nil // Do not block copy process, only log warning
	}

	if err := destination.Chmod(srcInfo.Mode()); err != nil {
		common.Log.Warningf("Failed to set destination file permissions: %v, but file was copied successfully\n", err)
		return nil // Do not block copy process, only log warning
	}

	return nil
}

// VerifyGradleInstallation verifies Gradle installation
// Checks the extracted directory structure and key files
func VerifyGradleInstallation(gradleDir string) (bool, string, error) {
	// Check if gradle directory exists
	if _, err := os.Stat(gradleDir); os.IsNotExist(err) {
		return false, "", fmt.Errorf("Gradle directory does not exist: %s", gradleDir)
	}

	// Check bin directory and gradle script
	gradleScript := filepath.Join(gradleDir, "bin", "gradle")
	gradleScriptWindows := filepath.Join(gradleDir, "bin", "gradle.bat")

	hasScript := false
	if _, err := os.Stat(gradleScript); err == nil {
		hasScript = true
	} else if _, err := os.Stat(gradleScriptWindows); err == nil {
		hasScript = true
	}

	if !hasScript {
		return false, "", fmt.Errorf("gradle execution script not found")
	}

	// Check lib directory and gradle-wrapper.jar
	libDir := filepath.Join(gradleDir, "lib")
	if _, err := os.Stat(libDir); os.IsNotExist(err) {
		return false, "", fmt.Errorf("lib directory does not exist: %s", libDir)
	}

	// List extracted directory structure summary
	files, err := os.ReadDir(gradleDir)
	if err != nil {
		return false, "", fmt.Errorf("failed to read directory: %v", err)
	}

	var dirSummary []string
	for _, file := range files {
		if file.IsDir() {
			dirSummary = append(dirSummary, "Directory: "+file.Name())
		} else if file.Name() == "gradle-wrapper.jar" || strings.HasPrefix(file.Name(), "gradle-") {
			dirSummary = append(dirSummary, "File: "+file.Name())
		}
	}

	summary := fmt.Sprintf("Gradle installation verification passed\nDirectory structure:\n%s", strings.Join(dirSummary, "\n"))
	return true, summary, nil
}
