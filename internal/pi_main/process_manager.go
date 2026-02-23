package pi_main

import (
	"encoding/json"
	"os"
	"os/exec"
	"os/signal"
	"pi/internal/common"
	"pi/internal/utils"
	"sync"
	"syscall"
)

type ProcessManager struct {
	Cmds           []*exec.Cmd
	Processes      map[Proc]*WorkProcess
	messageHandler func(processName Proc, msg common.Message, raw string)
	mutex          sync.Mutex
	finishCallback func()
}

type Task struct {
	Proc   Proc
	Action func()
}

type WorkProcess struct {
	messageSender *utils.MessageSender
	status        ProcStatus
	name          Proc
}

var MsgExtraInfo = map[string]string{}

func (wp *WorkProcess) SendMessage(msg common.MessageCommand) {
	CommonMessage.Command = msg
	CommonMessage.ExtraInfo = MsgExtraInfo
	msgJson, err := json.Marshal(CommonMessage)
	common.Log.Infof("send message %v to process %s\n", CommonMessage, msgJson)
	if err != nil {
		common.Log.Errorf("Failed to marshal message to JSON: %v\n", err)
		return
	}
	if err := wp.messageSender.Send(string(msgJson)); err != nil {
		common.Log.Errorf("Failed to send message to subprocess: %v\n", err)
	}
}

func NewProcessManager() *ProcessManager {
	return &ProcessManager{
		Cmds:      []*exec.Cmd{},
		Processes: map[Proc]*WorkProcess{},
		mutex:     sync.Mutex{},
	}
}

func (pm *ProcessManager) AddProcess(cmd *exec.Cmd) {
	pm.Cmds = append(pm.Cmds, cmd)
}

func (pm *ProcessManager) InitPm() {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)

	utils.SafeGo(func() {
		<-sigChan
		pm.KillAll()
		os.Exit(0)
	})
}

func (pm *ProcessManager) KillAll() {
	for _, cmd := range pm.Cmds {
		if cmd.Process != nil && cmd.ProcessState == nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}
}

func (pm *ProcessManager) sendProStaus(proc Proc, command common.MessageCommand,
	status ProcStatus) {
	common.Log.Infof("send status %v to process %s\n", status, proc)
	pm.mutex.Lock()
	defer pm.mutex.Unlock()
	common.Log.Infof("current status of process %s: %v\n", proc, status)
	if workProcess, ok := pm.Processes[proc]; ok {
		workProcess.status = status
		common.Log.Infof("send status %v to process %s end \n", status, proc)
		if status == ProcStatusWait {
			common.Log.Infof("get next task for process %s\n", proc)
			taskWorkProcess, task := pm.getNextTask(proc, command)
			if task != nil {
				task()
				taskWorkProcess.status = ProcStatusRun
			}
		}
	}
}

func (pm *ProcessManager) getNextTask(proc Proc, command common.MessageCommand) (workProcess *WorkProcess, task func()) {
	common.Log.Infof("current command: %v\n", command)
	procs := TaskProcessMap[messageTasks[messageTaskIndex]]
	if command == common.MessageCommandInit {
		common.Log.Infof("---Init end: %v, currentTask: %v\n", proc, procs[currentWorkProcessIndex])
		if procs[currentWorkProcessIndex] == proc {
			return pm.sendTaskMessage()
		}
	} else {
		common.Log.Infof("---Detect end: %v, currentTask: %v\n", proc, messageTasks[messageTaskIndex])
		if currentWorkProcessIndex >= 0 && currentWorkProcessIndex < len(procs)-1 {
			currentWorkProcessIndex++
			common.Log.Infof("next task currentWorkProcess: %v\n", procs[currentWorkProcessIndex])
			return pm.sendTaskMessage()
		} else if currentWorkProcessIndex == len(procs)-1 {
			if messageTaskIndex < len(messageTasks)-1 {
				messageTaskIndex++
				switch messageTasks[messageTaskIndex] {
				case common.MessageCommandProcess:
					utils.PrintStepInfo("Check & Download")
				case common.MessageCommandConfig:
					utils.PrintStepInfo("Environment Config")
				case common.MessageCommandBuild:
					utils.PrintStepInfo("Build")
				}
				currentWorkProcessIndex = 0
				return pm.sendTaskMessage()
			} else if pm.finishCallback != nil {
				pm.finishCallback()
			}
		}
	}
	return nil, nil
}

func (pm *ProcessManager) sendTaskMessage() (workProcess *WorkProcess, task func()) {
	procs := TaskProcessMap[messageTasks[messageTaskIndex]]
	workProcess, ok := pm.Processes[procs[currentWorkProcessIndex]]
	if ok && workProcess != nil && workProcess.status == ProcStatusWait {
		return workProcess, func() {
			workProcess.SendMessage(messageTasks[messageTaskIndex])
		}
	}
	return nil, nil
}

func (pm *ProcessManager) Finish(callback func(), info *common.ProjectInfo, tasks []common.MessageCommand) {
	pm.finishCallback = func() {
		callback()
	}
}
