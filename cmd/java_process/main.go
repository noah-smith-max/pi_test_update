package main

import (
	"os"
	"pi/internal/common"
	"pi/internal/java_process/java_main"
	"pi/internal/utils"
)

var (
	Version     string = "unknown"
	VersionCode string = "unknown"
)

func main() {
	defer utils.RecoverFromPanic()
	utils.Init(Version, VersionCode, "Java Plugin")
	common.Log.Infof("Java Plugin Process %s %s\n", Version, VersionCode)
	handler := func(msg common.CommonMessage) {
		switch msg.Command {
		case common.MessageCommandDetect:
			common.Log.Infof("Java Received detect command, detecting...\n")
			utils.SetConfig(&msg.GlobalConfig)
			java_main.AGPVersion = msg.ExtraInfo[string(common.AGPVersion)]
			if msg.ExtraInfo[string(common.JavaVersion)] != "" {
				java_main.JavaInfo.Version = msg.ExtraInfo[string(common.JavaVersion)]
			} else {
				dir := msg.Dir
				if msg.ExtraInfo != nil && msg.ExtraInfo[string(common.AndroidDir)] != "" {
					dir = msg.ExtraInfo[string(common.AndroidDir)]
				}
				if msg.ExtraInfo != nil && msg.ExtraInfo[string(common.JavaDir)] != "" {
					dir = msg.ExtraInfo[string(common.JavaDir)]
				}
				common.OutputProject.Flutter.FlutterVersion = msg.ExtraInfo[string(common.FlutterVersion)]
				_, err := java_main.JavaDetect(dir)
				if err != nil {
					utils.HandleResult(err, "Java Detect Error", common.MessageCommandDetect)
					return
				}
			}
			utils.SendMessage(common.MessageTypeEvent, common.End,
				common.MessageCommandDetect, nil)
		case common.MessageCommandProcess:
			common.Log.Infof("Java Received check command, checking...\n")
			dir := msg.Dir
			// if msg.ExtraInfo != nil && msg.ExtraInfo[string(common.JavaDir)] != "" {
			// 	dir = msg.ExtraInfo[string(common.JavaDir)]
			// }
			result, err := java_main.ProcessJava(dir)
			if err != nil {
				utils.HandleResult(err, "Java Process Error", common.MessageCommandProcess)
				return
			}
			var msg = common.ProMessage{
				Message: common.Message{
					Type:    common.MessageTypeEvent,
					Content: common.End,
					Command: common.MessageCommandProcess,
				},
				Paths:    &result.Paths,
				CmdExtra: common.CmdExtra,
			}
			utils.SendProMessage(msg)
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
