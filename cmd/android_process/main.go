package main

import (
	"os"
	"pi/internal/android_process/android_main"
	"pi/internal/common"
	"pi/internal/utils"
)

var (
	Version     string = "unknown"
	VersionCode string = "unknown"
)

func main() {
	defer utils.RecoverFromPanic()
	common.Log.Infof("Android Plugin Process %s %s\n", Version, VersionCode)
	utils.Init(Version, VersionCode, "Android Plugin")
	handler := func(msg common.CommonMessage) {
		switch msg.Command {
		case common.MessageCommandDetect:
			common.Log.Infof("Android Received detect command, detecting...\n")
			utils.SetConfig(&msg.GlobalConfig)
			dir := msg.Dir
			if msg.ExtraInfo != nil && msg.ExtraInfo[string(common.AndroidDir)] != "" {
				dir = msg.ExtraInfo[string(common.AndroidDir)]
			}
			_, err := android_main.AndroidDetect(dir, msg.ExtraInfo)
			if err != nil {
				utils.HandleErrResult(err, "Detect Android error", common.MessageCommandDetect)
				return
			}
			extraInfo := map[string]string{
				string(common.AGPVersion):  common.OutputProject.Android.AGPVersion,
				string(common.JavaVersion): common.OutputProject.Android.JavaVersion,
			}
			extraInfo[string(common.JavaDir)] = dir
			utils.SendMessage(common.MessageTypeEvent,
				common.End, common.MessageCommandDetect, extraInfo)
		case common.MessageCommandProcess:
			result, err := android_main.AndroidProcess(msg.Dir, msg.ExtraInfo)
			if err != nil {
				utils.HandleErrResult(err, "Process Android error", common.MessageCommandProcess)
				return
			}
			var msg = common.ProMessage{
				Message: common.Message{
					Type:      common.MessageTypeEvent,
					Content:   common.End,
					Command:   common.MessageCommandProcess,
					ExtraInfo: &result.ExtraInfo,
				},
				Paths:    &result.Paths,
				CmdExtra: common.CmdExtra,
			}
			utils.SendProMessage(msg)
		case common.MessageCommandConfig:
			handleConfig(msg)
		case common.MessageCommandBuild:
			handleBuild(msg)
		}
	}
	quit := make(chan bool)
	utils.StartListener(handler, quit)
	select {
	case <-quit:
	case <-utils.GetShutdownChan():
		os.Exit(1)
	}
}

func handleBuild(msg common.CommonMessage) {
	_, err := android_main.BuildAndroidApp(msg.Dir)
	utils.HandleResult(err, "Build Android App Error", common.MessageCommandBuild)
}

func handleConfig(msg common.CommonMessage) {
	// Execute in a goroutine to avoid blocking the message thread
	go func() {
		dir := msg.Dir
		if msg.ExtraInfo != nil && msg.ExtraInfo[string(common.AndroidDir)] != "" {
			dir = msg.ExtraInfo[string(common.AndroidDir)]
		}
		err := android_main.AndroidConfig(dir, msg.ExtraInfo)
		utils.HandleResult(err, "Android Config Error", common.MessageCommandConfig)
	}()
}
