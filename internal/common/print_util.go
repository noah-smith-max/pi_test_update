package common

import (
	"fmt"
)

// PrintStringArray prints detailed information of string array
func PrintStringArray(types []string) string {
	if len(types) == 0 {
		return "[]"
	}

	result := "["
	for i, t := range types {
		if i > 0 {
			result += ", "
		}
		result += t
	}
	result += "]"
	return result
}

// PrintAnyArray prints detailed information of any type array (generic method)
func PrintAnyArray(items []interface{}) string {
	if len(items) == 0 {
		return "[]"
	}

	result := "["
	for i, item := range items {
		if i > 0 {
			result += ", "
		}
		result += fmt.Sprintf("%v", item)
	}
	result += "]"
	return result
}
