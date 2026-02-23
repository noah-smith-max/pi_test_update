package common

import "regexp"

// Regular expression constant definitions

// Gradle-related regular expressions
var (
	// RegexDistributionURL matches distributionUrl line in gradle-wrapper.properties
	// Match example: "distributionUrl=https://services.gradle.org/distributions/gradle-9.3.0-bin.zip"
	RegexDistributionURL = regexp.MustCompile(`distributionUrl=(.+)`)

	// RegexGradleVersion extracts version number from Gradle distribution URL
	// Match example: "gradle-9.3.0-bin" -> extracts "9.3.0"
	// Match example: "gradle-7.6" -> extracts "7.6"
	RegexGradleVersion = regexp.MustCompile(`gradle-(\d+\.\d+\.?\d*)-`)

	// RegexKeyValuePair matches key-value pairs in format key = value
	// Match example: "org.gradle.jvmargs=-Xmx1536M" -> extracts key="org.gradle.jvmargs", value="-Xmx1536M"
	// Match example: "android.useAndroidX=true" -> extracts key="android.useAndroidX", value="true"
	RegexKeyValuePair = regexp.MustCompile(`^(\w[\w\.\-]*?)\s*=\s*(.*)$`)
)
