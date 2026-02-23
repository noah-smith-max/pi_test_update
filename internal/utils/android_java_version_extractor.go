package utils

import "regexp"

// 4. targetCompatibility = JavaVersion.VERSION_17
func ExtractJavaVersion(contentStr string) string {
	// Match jvmToolchain(17) format
	jvmToolchainPattern := regexp.MustCompile(`jvmToolchain\s*\(\s*(\d+)\s*\)`)
	if matches := jvmToolchainPattern.FindStringSubmatch(contentStr); len(matches) >= 2 {
		return matches[1]
	}

	return ""
}
