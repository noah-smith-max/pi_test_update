package common

import (
	"fmt"
)

func Print1(args ...interface{}) {
	// fmt.Sprint(args...) generates string in "a b c" format
	fmt.Printf("Print1: %s\n", fmt.Sprint(args...))
}
