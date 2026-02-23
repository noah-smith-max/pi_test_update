package main

import (
	"os"
	"path/filepath"
	"pi/internal/common"
	"pi/internal/flutter_process/flutter_main"
	"pi/internal/utils"
)

var (
	Version     string = "unknown"
	VersionCode string = "unknown"
)

func main() {
	defer utils.RecoverFromPanic()
	common.Log.Infof("Flutter Plugin Process %s %s\n", Version, VersionCode)
	utils.Init(Version, VersionCode, "Flutter Plugin")
	handler := func(msg common.CommonMessage) {
		switch msg.Command {
		case common.MessageCommandDetect:
			common.Log.Infof("Flutter Received detect command, detecting...\n")
			utils.SetConfig(&msg.GlobalConfig)
			result, err := flutter_main.FlutterDetect(msg.Dir)
			if err != nil {
				utils.HandleResult(err, "Flutter Detect Error", common.MessageCommandDetect)
				return
			}
			if common.OutputProject.Flutter.IsLibrary {
				result.ExtraInfo[string(common.AndroidDir)] = filepath.Join(common.OutputProject.Flutter.Dir, "android")
			} else {
				result.ExtraInfo[string(common.AndroidDir)] = filepath.Join(msg.Dir, "android")
			}
			result.ExtraInfo[string(common.FlutterVersion)] = common.OutputProject.Flutter.FlutterVersion
			utils.SendMessage(common.MessageTypeEvent, common.End,
				common.MessageCommandDetect, result.ExtraInfo)
		case common.MessageCommandProcess:
			common.Log.Infof("Flutter Received check command, checking...\n")
			dir := common.OutputProject.Flutter.Dir
			utils.PrintSubStepInfo("Flutter")
			result, err := flutter_main.FlutterProcess(dir)
			if err != nil {
				utils.HandleResult(err, "Flutter Process Error", common.MessageCommandProcess)
				return
			}
			var msg = common.ProMessage{
				Message: common.Message{
					Type:    common.MessageTypeEvent,
					Content: common.End,
					Command: common.MessageCommandProcess,
				},
				Paths:     &result.Paths,
				CmdExtra:  common.CmdExtra,
				ExtraInfo: common.ExtraInfo,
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

func handleConfig(msg common.CommonMessage) {
	dir := common.OutputProject.Flutter.Dir
	err := flutter_main.FlutterConfig(dir, msg.ExtraInfo)
	utils.HandleResult(err, "Flutter Config Error", common.MessageCommandConfig)
}

func handleBuild(_ common.CommonMessage) {
	dir := common.OutputProject.Flutter.Dir
	_, err := flutter_main.BuildFlutterApp(dir, common.OutputProject.Flutter.AndroidDir != "")
	utils.HandleResult(err, "Flutter Build Error", common.MessageCommandBuild)
}
