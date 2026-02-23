package utils

import (
	"bufio"
	"encoding/json"
	"os"
	"sync"

	"pi/internal/common"
)

// Global variables for storing user input channels
var (
	inputChans = make(map[string]chan string)
	inputMutex sync.Mutex
)

type MessageHandlerFunc func(msg common.CommonMessage)

func startMessageListener(handler MessageHandlerFunc) {
	SafeGo(func() {
		scanner := bufio.NewScanner(os.Stdin)
		for scanner.Scan() {
			message := scanner.Text()
			jsonMsg := common.CommonMessage{}
			err := json.Unmarshal([]byte(message), &jsonMsg)
			if err != nil {
				common.Log.Errorf("Message unmarshal failed: %v", err)
				continue
			}
			handler(jsonMsg)
		}
		if err := scanner.Err(); err != nil {
			common.Log.Errorf("Message scan failed: %v", err)
		}
	})
}

func StartListener(handler MessageHandlerFunc, quit chan bool) {
	rawHandler := func(msg common.CommonMessage) {
		switch msg.Command {
		case common.MessageCommandExit:
			common.Log.Infof("Received exit command, shutting down...")
			quit <- true
		case common.MessageCommandPing:
			common.Log.Infof("Received ping message, replying pong")
			SendMessage(common.MessageTypeResponse, common.MessageContentPong,
				common.MessageCommandPing, nil)
		case common.MessageCommandPanic:
			common.Log.Infof("Received panic command, triggering panic")
			panic("Triggered panic by command")
		case common.MessageCommandInputResp:
			// Handle user input response
			if msg.ExtraInfo != nil {
				// Print the content of msg.ExtraInfo
				inputKey := ""
				input := ""
				if val, ok := (msg.ExtraInfo)[common.InputReqKey]; ok {
					inputKey = val
				}
				if val, ok := (msg.ExtraInfo)[common.InputContent]; ok {
					input = val
				}
				if inputKey != "" {
					// Find the corresponding channel and send input content
					inputMutex.Lock()
					if ch, ok := inputChans[inputKey]; ok {
						ch <- input
					}
					inputMutex.Unlock()
				}
			}
		}
		handler(msg)
	}
	startMessageListener(rawHandler)
	SendMessage(common.MessageTypeEvent, common.End,
		common.MessageCommandInit, nil)
}
