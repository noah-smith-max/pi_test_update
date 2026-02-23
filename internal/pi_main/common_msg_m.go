package pi_main

import (
	"pi/internal/common"
	"pi/internal/utils"
)

var CommonMessage common.CommonMessage
var Paths []string

func MessageInit(dir string) {
	CommonMessage = common.CommonMessage{
		Dir:          dir,
		ExtraInfo:    make(map[string]string),
		GlobalConfig: *utils.GetConfig(),
	}
}
