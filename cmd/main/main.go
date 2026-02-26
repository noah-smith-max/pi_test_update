package main

import (
	"fmt"
	"os"
	"pi/internal/pi_main"
	"pi/internal/utils"
	"time"

	"pi/internal/common"
)

var (
	Version     string = "unknown"
	VersionCode string = "unknown"
)

// main main function that calls the executables of each module
func main() {
	defer utils.RecoverFromPanic()
	common.Log.Infof("Version: %s, VersionCode: %s\n", Version, VersionCode)
	common.StartTime = time.Now()
	common.IsMain = true
	utils.Init(Version, VersionCode, utils.MainName)
	utils.UploadLocalErrors()

	quit := make(chan bool)

	pm := pi_main.NewProcessManager()
	pm.InitPm()
	defer func() {
		pm.KillAll()
	}()

	config := pi_main.ParseCommandLineArgs(Version)
	utils.SetConfig(config)
	common.Log.Infof("Command line arguments parsed:Test mode=%v\n", config.TestMode)
	utils.TrackEventSimple("pi_main_start")
	info, err := pi_main.AnalyzeProjectPattern()
	if err != nil {
		common.Log.Errorf("%v\n", err)
		os.Exit(1)
	}
	if info == nil || len(info.Info) == 0 {
		os.Exit(1)
	}
	utils.PrintStepInfo("Dependency Detection")

	procs, tasks := assembleTask(info, config)
	pm.Finish(func() {
		fmt.Printf("Pi complete! cost time: %.2f seconds\n", time.Since(common.StartTime).Seconds())
		quit <- true
	}, info, tasks)

	err = pm.SendMessage(config.Directory, procs, tasks)
	if err != nil {
		common.Log.Errorf("%v\n", err)
		os.Exit(1)
	}

	select {
	case <-quit:
	case <-utils.GetShutdownChan():
		os.Exit(1)
	}
}

func assembleTask(info *common.ProjectInfo, config *common.CommandLineConfig) ([]pi_main.Proc, []common.MessageCommand) {
	procs := make([]pi_main.Proc, 0)
	var buildPrc pi_main.Proc
	configPrcs := make([]pi_main.Proc, 0)
	for _, t := range info.Info {
		if t == common.Flutter {
			procs = append(procs, pi_main.ProcFlutter)
			buildPrc = pi_main.ProcFlutter
			configPrcs = append(configPrcs, pi_main.ProcFlutter)
			continue
		}
		if t == common.Android {
			procs = append(procs, pi_main.ProcAndroid)
			if buildPrc == "" {
				buildPrc = pi_main.ProcAndroid
			}
			configPrcs = append(configPrcs, pi_main.ProcAndroid)
			continue
		}
		if t == common.Java {
			procs = append(procs, pi_main.ProcJava)
			continue
		}
	}
	tasks := []common.MessageCommand{common.MessageCommandDetect}
	pi_main.TaskProcessMap[common.MessageCommandDetect] = procs
	if config.Action >= common.Default {
		tasks = append(tasks, common.MessageCommandProcess)
		pi_main.TaskProcessMap[common.MessageCommandProcess] = procs
		tasks = append(tasks, common.MessageCommandConfig)
		pi_main.TaskProcessMap[common.MessageCommandConfig] = configPrcs
	}
	if config.Action == common.Build {
		tasks = append(tasks, common.MessageCommandBuild)
		pi_main.TaskProcessMap[common.MessageCommandBuild] = []pi_main.Proc{buildPrc}
	}
	return procs, tasks
}
