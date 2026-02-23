package utils

import (
	"bufio"
	"fmt"
	"pi/internal/common"
)

// MessageHandler defines a function type for handling messages from Android process
type MessageHandler func(msg common.Message)

// SendMessage sends a message to the Android subprocess
type MessageSender struct {
	StdinWriter *bufio.Writer
}

// Send sends a message to the subprocess
func (ms *MessageSender) Send(message string) error {
	if _, err := fmt.Fprintln(ms.StdinWriter, message); err != nil {
		common.Log.Errorf("Failed to send message to subprocess: %v\n", err)
		return err
	}
	if err := ms.StdinWriter.Flush(); err != nil {
		common.Log.Errorf("Failed to flush subprocess input buffer: %v\n", err)
		return err
	}
	return nil
}

// SendPing sends a ping message to the subprocess
func (ms *MessageSender) SendPing() error {
	if err := ms.Send("ping"); err != nil {
		common.Log.Errorf("Failed to send ping message: %v\n", err)
		return err
	}
	common.Log.Infof("Sent ping message to subprocess\n")
	return nil
}
