package common

// DownloadInfo defines the structure of download information
type DownloadInfo struct {
	Linux   string `json:"linux"`
	Windows string `json:"windows"`
	MacOS   string `json:"macos"`
}

// ComponentVersion defines the structure of component version information
type ComponentVersion struct {
	VersionCode int          `json:"version_code"`
	VersionName string       `json:"version_name"`
	Download    DownloadInfo `json:"download"`
	DownloadCN  DownloadInfo `json:"download_cn"`
}

// VersionInfo defines the structure of version.json
type VersionInfo struct {
	Main        ComponentVersion `json:"main"`
	UpdateInfo  ComponentVersion `json:"update_info"`
	AndroidInfo ComponentVersion `json:"android_info"`
	FlutterInfo ComponentVersion `json:"flutter_info"`
	XcodeInfo   ComponentVersion `json:"xcode_info"`
	NodejsInfo  ComponentVersion `json:"nodejs_info"`
	GoInfo      ComponentVersion `json:"go_info"`
	JavaInfo    ComponentVersion `json:"java_info"`
}

const (
	LatestVersion = "latest"
)
