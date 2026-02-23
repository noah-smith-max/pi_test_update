package pi_main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"pi/internal/common"
	"pi/internal/utils"
	"strings"
)

type Proc string
type ProcStatus int

const (
	ProcJava    Proc = "java_process"
	ProcAndroid Proc = "android_process"
	ProcFlutter Proc = "flutter_process"
	ProcXcode   Proc = "xcode_process"
	ProcNodejs  Proc = "nodejs_process"
	ProcGo      Proc = "go_process"
)

func GetDesc(proc Proc) string {
	switch proc {
	case ProcJava:
		return "Java Plugin"
	case ProcAndroid:
		return "Android Plugin"
	case ProcFlutter:
		return "Flutter Plugin"
	case ProcXcode:
		return "Xcode Plugin"
	case ProcNodejs:
		return "Nodejs Plugin"
	case ProcGo:
		return "Go Plugin"
	default:
		return fmt.Sprintf("Unknown Process: %s", proc)
	}
}

const (
	ProcStatusRun  ProcStatus = 0
	ProcStatusWait ProcStatus = 1
)

func (pm *ProcessManager) SendMessage(dir string, allProcs []Proc, msgs []common.MessageCommand) error {
	MessageInit(dir)
	if len(allProcs) == 0 {
		return nil
	}
	messageTasks = msgs
	messageTaskIndex = 0
	currentWorkProcessIndex = 0
	for _, proc := range allProcs {
		workProcess, ok := pm.Processes[proc]
		if !ok || workProcess == nil {
			err := procDownload.CheckUpdate(proc)
			if err != nil {
				return err
			}
			workProcess, err := pm.initWrokProcess(proc)
			if err != nil {
				return err
			}
			common.Log.Infof("init %s ...\n", proc)
			pm.Processes[proc] = workProcess
		}
	}
	return nil
}

func (pm *ProcessManager) initWrokProcess(name Proc) (*WorkProcess, error) {
	messageSender, err := pm.StartChildProcess(name)
	if err != nil {
		common.Log.Errorf("create %s process manager failed: %v\n", name, err)
		return nil, err
	}
	return &WorkProcess{
		messageSender: messageSender,
		status:        ProcStatusRun,
		name:          name,
	}, nil
}

// NewAndroidProcessManager creates a new AndroidProcessManager instance
func (pm *ProcessManager) StartChildProcess(processName Proc) (*utils.MessageSender, error) {
	// Create Android process command
	cmd, err := utils.GetCommond(string(processName))
	if err != nil {
		common.Log.Errorf("Failed to start %s process: %v\n", processName, err)
		return nil, err
	}

	// Create a pipe for sending messages to the subprocess
	stdinPipe, err := cmd.StdinPipe()
	if err != nil {
		common.Log.Errorf("Failed to get stdin pipe for subprocess: %v\n", err)
		return nil, err
	}

	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		common.Log.Errorf("Failed to get stdout for subprocess: %v\n", err)
		return nil, err
	}

	// Get stderr pipe
	stderrPipe, err := cmd.StderrPipe()
	if err != nil {
		common.Log.Errorf("Failed to get stderr for subprocess: %v\n", err)
		return nil, err
	}

	// Add process to process manager
	pm.AddProcess(cmd)
	send := &utils.MessageSender{
		StdinWriter: bufio.NewWriter(stdinPipe),
	}
	// Start the subprocess
	if err := cmd.Start(); err != nil {
		common.Log.Errorf("start %s process failed: %v\n", processName, err)
		return nil, err
	}

	// Read stdout in a goroutine
	utils.SafeGo(func() {
		reader := bufio.NewReader(stdoutPipe)
		for {
			line, err := reader.ReadString('\n')
			if err != nil {
				if err == io.EOF {
					break
				}
				// maybe work end and close success
				common.Log.Infof("Failed to read subprocess output: %v\n", err)
				break
			}

			common.Log.Infof("Main Received message: %s", line)
			// Handle ClearLine sequence
			if strings.Contains(line, "{") {
				// Remove everything up to and including ClearLine
				index := strings.Index(line, "{")
				line = line[index:]
			}
			// Try to parse as JSON message
			var msg common.Message
			if err := json.Unmarshal([]byte(line), &msg); err == nil {
				common.Log.Infof("Successfully parsed JSON: Type=%s, Content=%s, Command=%s", msg.Type, msg.Content, msg.Command)
				// Successfully parsed as communication message
				common.Log.Infof("Received subprocess message - Type: %s, Content: %s\n", msg.Type, msg.Content)
				// Handle the message using the provided handler
				pm.GetMessageHandler()(processName, msg, line)
			} else {
				// Regular print message, output directly
				fmt.Print(line)
			}
		}
	})

	// Read stderr in a goroutine
	utils.SafeGo(func() {
		reader := bufio.NewReader(stderrPipe)
		for {
			line, err := reader.ReadString('\n')
			if err != nil {
				if err == io.EOF {
					break
				}
				common.Log.Errorf("Failed to read subprocess error output: %v\n", err)
				break
			}
			// Directly output subprocess error message
			fmt.Fprint(os.Stderr, line)
		}
	})

	return send, nil
}
