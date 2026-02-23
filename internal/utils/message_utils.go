package utils

import (
	"encoding/json"
	"fmt"
	"pi/internal/common"
)

// PrintMessage prints messages to console (normal output)
func PrintMessage(format string, args ...interface{}) {
	fmt.Printf(format, args...)
	fmt.Println()
}

// SendMessage sends structured messages to main process
func SendMessage(msgType common.MessageType, content string, command common.MessageCommand, extraInfo map[string]string) {
	// Create message object
	msg := common.Message{
		Type:      msgType,
		Content:   content,
		Command:   command,
		ExtraInfo: &extraInfo,
	}
	SendProMessage(msg)
}

func SendProMessage[T any](msg T) {
	// Serialize to JSON format
	jsonMsg, err := json.Marshal(msg)
	if err != nil {
		common.Log.Errorf("Message serialization failed: %v", err)
		return
	}
	common.Log.Infof("process Sending message: %s\n", string(jsonMsg))
	// TODO Ensure output starts on a new line to avoid mixing with previous real-time output
	fmt.Printf("%s\n", jsonMsg)
}

// SendErrorMessage sends error messages to main process
func SendErrorMessage(content string) {
	// Create error message object
	msg := common.Message{
		Type:    common.MessageTypeError,
		Content: content,
	}

	// Serialize to JSON format
	jsonMsg, err := json.Marshal(msg)
	if err != nil {
		common.Log.Errorf("Error message serialization failed: %v", err)
		return
	}

	// Output JSON format message, main process can identify communication messages by parsing JSON
	fmt.Println(string(jsonMsg))
}
