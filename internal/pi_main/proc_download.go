package pi_main

import (
	"os"
	"path/filepath"
	"pi/internal/common"
	"pi/internal/utils"
)

type ProcDownload struct {
	localVersion  *common.VersionInfo
	remoteVersion *common.VersionInfo
}

func (p *ProcDownload) CheckUpdate(proc Proc) error {
	currentDir, err := os.Executable()
	currentDir = filepath.Dir(currentDir)

	if (p.localVersion == nil) || (p.remoteVersion == nil) {
		if err != nil {
			common.Log.Infof("Failed to get executable path: %v\n", err)
			return err
		}

		p.localVersion, err = utils.GetLocalVersion(currentDir)
		if err != nil {
			common.Log.Infof("Failed to get local version: %v\n", err)
			return err
		}

		p.remoteVersion, err = utils.GetRemoteVersion(currentDir)
		if err != nil {
			common.Log.Infof("Failed to get remote version: %v\n", err)
			return err
		}
	}
	_, err = checkAndDownload(currentDir, p.localVersion,
		p.remoteVersion, proc)
	if err != nil {
		common.Log.Infof("%v\n", err)
		return err
	}
	return nil
}
