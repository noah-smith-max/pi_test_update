package pi_main

import (
	"pi/internal/common"
)

// TaskProcessMap defines mapping from commands to process lists
var TaskProcessMap map[common.MessageCommand][]Proc = make(map[common.MessageCommand][]Proc)
var messageTasks []common.MessageCommand
var messageTaskIndex int
var currentWorkProcessIndex int
var procDownload ProcDownload
