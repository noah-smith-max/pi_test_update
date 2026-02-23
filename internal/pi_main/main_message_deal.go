package pi_main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"pi/internal/common"
	"pi/internal/utils"
	"strings"
)

func (pm *ProcessManager) GetMessageHandler() func(processName Proc, msg common.Message, raw string) {
	if pm.messageHandler == nil {
		pm.messageHandler = func(processName Proc, msg common.Message, raw string) {
			common.Log.Infof("process %s receive message: %v\n", processName, msg)
			switch msg.Type {
			case common.MessageTypeResponse:
				if msg.Content == common.MessageContentPong {
					common.Log.Infof("process %s response pong\n", processName)
				}
			case common.MessageTypeError:
				common.Log.Errorf("process %s exit with error: %s\n", processName, msg.Content)
				pm.KillAll()
				os.Exit(1)
			case common.MessageTypeEvent:
				if msg.Content == common.End {
					common.Log.Infof("process %s %s end\n", processName, msg.Command)
					if msg.Command == common.MessageCommandProcess {
						var proMsg common.ProMessage
						if err := json.Unmarshal([]byte(raw), &proMsg); err == nil {
							if proMsg.Paths != nil {
								Paths = append(Paths, *proMsg.Paths...)
							}
							if proMsg.CmdExtra != nil {
								for key, value := range proMsg.CmdExtra {
									common.CmdExtra[key] = value
									MsgExtraInfo[key] = value
								}
							}
							if proMsg.ExtraInfo != nil {
								for key, value := range proMsg.ExtraInfo {
									common.ExtraInfo[key] = value
									MsgExtraInfo[key] = value
								}
							}
							common.BuildProMsg = proMsg
						}
					}
					if msg.ExtraInfo != nil && *msg.ExtraInfo != nil {
						for key, value := range *msg.ExtraInfo {
							MsgExtraInfo[key] = value
							common.Log.Infof("process %s %s extra info %s: %s\n", processName, msg.Command, key, value)
						}
					}
					//common.Log.Errorf("process %s %s end with extra info: %v\n", processName, msg.Command, msg.ExtraInfo)
					pm.sendProStaus(processName, msg.Command, ProcStatusWait)
				}
			case common.MessageTypeSpPrint:
				fmt.Print(common.ClearLine + msg.Content)
			case common.MessageTypeInput:
				if msg.Content != "" {
					// Read user input
					inputKey := (*msg.ExtraInfo)[common.InputReqKey]
					fmt.Print("  " + msg.Content)
					var input string
					if utils.GetSystemType() == utils.Windows {
						input = startReadForWin()
					} else {
						input = startReadForMac()
					}
					pm.returnInput(input, inputKey, processName)
				}
			}

		}
	}
	return pm.messageHandler
}

func startReadForWin() string {
	// 1. Wrap the command
	// Add -NoProfile to improve startup speed
	// Add -ExecutionPolicy Bypass to bypass permission restrictions
	// This approach is specially optimized for PowerShell 5.1, skipping complex decryption process
	script := `$pass = Read-Host -AsSecureString; ` +
		`$cred = New-Object System.Management.Automation.PSCredential("user", $pass); ` +
		`$cred.GetNetworkCredential().Password`

	cmd := exec.Command("powershell", "-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", script)
	// 2. Get output
	out, err := cmd.Output()
	if err != nil {
		// If there's an error, print the specific error message to aid debugging
		if exitErr, ok := err.(*exec.ExitError); ok {
			fmt.Printf("PowerShell error message: %s\n", string(exitErr.Stderr))
		}
		fmt.Println("Reading failed:", err)
		return ""
	}
	// Clean up newlines in the output
	input := strings.TrimSpace(string(out))
	return input
}

func startReadForMac() string {
	// 1. Disable terminal echo and buffering
	exec.Command("stty", "-F", "/dev/tty", "cbreak", "min", "1").Run()
	exec.Command("stty", "-F", "/dev/tty", "-echo").Run()

	// Ensure terminal settings are restored when the program exits
	defer exec.Command("stty", "-F", "/dev/tty", "echo").Run()
	var result []byte
	buffer := make([]byte, 1)
	for {
		os.Stdin.Read(buffer) // Read one byte at a time
		char := buffer[0]

		if char == '\n' || char == '\r' { // Press enter to end
			break
		}

		result = append(result, char)
		fmt.Print("*") // Print an asterisk for each input (or any effect you want)
	}
	return string(result)
}

func (pm *ProcessManager) returnInput(input, inputKey string, processName Proc) {
	var msgExtraInfo = map[string]string{}
	msgExtraInfo[common.InputContent] = input
	msgExtraInfo[common.InputReqKey] = inputKey
	responseMsg := common.CommonMessage{
		ExtraInfo: msgExtraInfo,
		Command:   common.MessageCommandInputResp,
	}
	// Serialize and send response message
	jsonMsg, err := json.Marshal(responseMsg)
	if err != nil {
		common.Log.Errorf("Message serialization failed: %v\n", err)
		return
	}
	// Send message to the corresponding process
	// Here we need to find the corresponding process based on processName and send the message
	// Due to current code structure limitations, we'll temporarily print the message content

	workProcess, ok := pm.Processes[processName]
	if ok {
		if err := workProcess.messageSender.Send(string(jsonMsg)); err != nil {
			common.Log.Errorf("Failed to send message to subprocess: %v\n", err)
		}
	}
}
