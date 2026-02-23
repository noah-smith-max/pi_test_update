package main

import (
	"os"
	"path/filepath"
	"pi/internal/common"
	"pi/internal/update"
	"pi/internal/utils"
)

// Version version information
var Version string

// VersionCode version code
var VersionCode string

// main main function to allow module to run independently
func main() {
	common.Log.Infof("Version: %s, VersionCode: %s\n", Version, VersionCode)
	utils.Init(Version, VersionCode, "Update Tool")
	// Get current executable directory
	currentDir, err := os.Executable()
	if err != nil {
		common.Log.Infof("Failed to get executable path: %v\n", err)
		return
	}
	currentDir = filepath.Dir(currentDir)

	localVersion, err := utils.GetLocalVersion(currentDir)
	if err != nil {
		common.Log.Infof("Failed to get local version: %v\n", err)
		return
	}

	remoteVersion, err := utils.GetRemoteVersion(currentDir)
	if err != nil {
		common.Log.Infof("Failed to get remote version: %v\n", err)
		return
	}

	_, err = update.CheckAndDownload(currentDir, localVersion, remoteVersion)
	if err != nil {
		common.Log.Infof("%v\n", err)
		return
	}
}
