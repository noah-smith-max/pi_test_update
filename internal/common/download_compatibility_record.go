package common

// Fallback recommendation information structure
type FallbackInfo struct {
	Type    ComponentType `json:"type"`    // Recommendation type
	Version string        `json:"version"` // Recommended version
}

var UnsupportCT ComponentType

var CompatibilityRecords = map[ComponentType]FallbackInfo{}

func AddCompatibilityRecord(componentType ComponentType,
	fallbackType ComponentType, fallbackVersion string) {
	CompatibilityRecords[componentType] = FallbackInfo{
		Type:    fallbackType,
		Version: fallbackVersion,
	}
}
