package common

import "regexp"

type ExtractItem struct {
	Key      string           // Key of the extracted item
	Patterns []*regexp.Regexp // Multiple regular expressions for the extracted item
}
