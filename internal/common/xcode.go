package common

type XcodeProjectType string

const (
	XcodeProjectTypeIOS     XcodeProjectType = "ios"
	XcodeProjectTypeWatchOS XcodeProjectType = "watchos"
	XcodeProjectTypeMacOS   XcodeProjectType = "macos"
	XcodeProjectTypeTVOS    XcodeProjectType = "tvos"
)

type XcodeRequirement struct {
	XcodeVersion              string            `json:"xcode_version,omitempty"`
	IOSSDKVersion             string            `json:"ios_sdk_version,omitempty"`
	MacOSSDKVersion           string            `json:"macos_sdk_version,omitempty"`
	IOSDeploymentTarget       string            `json:"ios_deployment_target,omitempty"`
	MacOSDeploymentTarget     string            `json:"macos_deployment_target,omitempty"`
	CompatiblePlatformVersion string            `json:"compatible_platform_version,omitempty"`
	Extras                    map[string]string `json:"extras,omitempty"`
}

type XcodeInfo struct {
	XcodeVersion              string             `json:"xcode_version,omitempty"`
	XcodePath                 string             `json:"xcode_path,omitempty"`
	DeveloperPath             string             `json:"developer_path,omitempty"`
	IOSSDKVersion             string             `json:"ios_sdk_version,omitempty"`
	WatchOSSDKVersion         string             `json:"watchos_sdk_version,omitempty"`
	MacOSSDKVersion           string             `json:"macos_sdk_version,omitempty"`
	TVOSSDKVersion            string             `json:"tvos_sdk_version,omitempty"`
	IOSDeploymentTarget       string             `json:"ios_deployment_target,omitempty"`
	WatchOSDeploymentTarget   string             `json:"watchos_deployment_target,omitempty"`
	MacOSDeploymentTarget     string             `json:"macos_deployment_target,omitempty"`
	TVOSDeploymentTarget      string             `json:"tvos_deployment_target,omitempty"`
	CompatiblePlatformVersion string             `json:"compatible_platform_version,omitempty"`
	ProjectType               []XcodeProjectType `json:"project_type,omitempty"`
	ProjectPath               string             `json:"project_path,omitempty"`
	WorkspacePath             string             `json:"workspace_path,omitempty"`
	Schemes                   []string           `json:"schemes,omitempty"`
	DefaultScheme             string             `json:"default_scheme,omitempty"`
	XcodebuildArgs            []string           `json:"xcodebuild_args,omitempty"`
	XcodebuildDir             string             `json:"xcodebuild_dir,omitempty"`
	XcodebuildEnv             []string           `json:"xcodebuild_env,omitempty"`
}

type XcodeVersionInfo struct {
	Version         string `json:"version"`
	Path            string `json:"path"`
	MacOSSDKVersion string `json:"macos_sdk_version"`
	DownloadURL     string `json:"download_url,omitempty"`
	Downloaded      bool   `json:"downloaded"`
	IsAppleSilicon  bool   `json:"is_apple_silicon"`
}

type XcodeManager struct {
	Versions map[string]*XcodeVersionInfo `json:"versions"`
}
