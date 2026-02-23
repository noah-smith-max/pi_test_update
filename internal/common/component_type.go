package common

type ComponentType string

const (
	CTBuildTools ComponentType = "Build Tools"
	CTPlatforms  ComponentType = "Platform"
	CTNDK        ComponentType = "NDK"
	CTCMake      ComponentType = "CMake"
	CTFlutter    ComponentType = "Flutter"
)
