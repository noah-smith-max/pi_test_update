package common

// CommonMessage common message structure
type CommonMessage struct {
	Dir          string            `json:"dir"`
	ExtraInfo    map[string]string `json:"extraInfo"`
	Command      MessageCommand    `json:"command"`
	GlobalConfig CommandLineConfig `json:"globalConfig"`
}

type ExtraInfoKey string

const (
	AGPVersion     ExtraInfoKey = "agpVersion"
	JavaVersion    ExtraInfoKey = "javaVersion"
	FlutterVersion ExtraInfoKey = "flutterVersion"
	CompileSdk     ExtraInfoKey = "compileSdk"
	NDKVersion     ExtraInfoKey = "ndkVersion"
	AndroidDir     ExtraInfoKey = "androidDir"
	XcodeDir       ExtraInfoKey = "xcodeDir"
	JavaDir        ExtraInfoKey = "javaDir"
)
