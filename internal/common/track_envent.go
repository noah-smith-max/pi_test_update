package common

type MixpanelEvent struct {
	Event      string                 `json:"event"`      // Event name
	Properties map[string]interface{} `json:"properties"` // Event properties
}
