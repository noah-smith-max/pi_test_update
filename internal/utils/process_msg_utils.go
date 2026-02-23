package utils

import (
	"pi/internal/common"
)

func HandleResult(err error, msg string, command common.MessageCommand) {
	if err != nil {
		TrackEvent(msg, map[string]interface{}{
			"error":   err.Error(),
			"git_url": GetGitURL(),
		}, false)
		SendMessage(common.MessageTypeError,
			err.Error(), command, nil)
	} else {
		SendMessage(common.MessageTypeEvent,
			common.End, command, nil)
	}
}

func HandleErrResult(err error, msg string, command common.MessageCommand) {
	if err != nil {
		TrackEvent(msg, map[string]interface{}{
			"error":   err.Error(),
			"git_url": GetGitURL(),
		}, false)
		SendMessage(common.MessageTypeError,
			err.Error(), command, nil)
	}
}
