package flutter_utils

import (
	"testing"
)

func TestGetFlutterVersionsByAndroidGradleVersion(t *testing.T) {
	testCases := []struct {
		name          string
		gradleVersion string
		expected      string
		description   string
	}{
		{
			name:          "Gradle 8.14",
			gradleVersion: "8.14",
			expected:      "3.38.2",
			description:   "Flutter 3.38.x/3.40.x/3.41.x - 8.14",
		},
		{
			name:          "Gradle 8.12",
			gradleVersion: "8.12",
			expected:      "3.32.0",
			description:   "Flutter 3.32.x/3.35.x - 8.12",
		},
		{
			name:          "Gradle 8.10.2",
			gradleVersion: "8.10.2",
			expected:      "3.27.0",
			description:   "Flutter 3.27.x/3.28.x/3.29.x - 8.10.2",
		},
		{
			name:          "Gradle 8.3",
			gradleVersion: "8.3",
			expected:      "3.24.3",
			description:   "Flutter 3.24.x - 8.3",
		},
		{
			name:          "Gradle 7.6.3",
			gradleVersion: "7.6.3",
			expected:      "3.16.0",
			description:   "Flutter 3.16.x/3.22.x - 7.6.3",
		},
		{
			name:          "Gradle 7.6",
			gradleVersion: "7.6",
			expected:      "3.16.0",
			description:   "Flutter 3.16.x/3.22.x - 7.6",
		},
		{
			name:          "Gradle 7.5",
			gradleVersion: "7.5",
			expected:      "3.7.0",
			description:   "Flutter 3.7.0 - 7.5",
		},
		{
			name:          "Gradle 7.3",
			gradleVersion: "7.3",
			expected:      "2.10.0",
			description:   "Flutter 2.10.0 - 7.3",
		},
		{
			name:          "Gradle 7.0.2",
			gradleVersion: "7.0.2",
			expected:      "2.8.0",
			description:   "Flutter 2.5.0/2.8.0 - 7.0.2",
		},
		{
			name:          "Gradle 6.7",
			gradleVersion: "6.7",
			expected:      "2.0.0",
			description:   "Flutter 2.0.0 - 6.7",
		},
		{
			name:          "Gradle 6.1.1",
			gradleVersion: "6.1.1",
			expected:      "1.22.0",
			description:   "Flutter 1.22.x - 6.1.1",
		},
		{
			name:          "Gradle 5.6.2",
			gradleVersion: "5.6.2",
			expected:      "1.17.0",
			description:   "Flutter 1.12.x/1.17.x - 5.6.2",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			gradleNum := ConvertStringVersionToNumber(tc.gradleVersion)
			resultNum := GetFlutterVersionsByAndroidGradleVersion(gradleNum)

			resultVersion := NumToVersionString(resultNum)

			if resultVersion != tc.expected {
				t.Errorf("%s: Expected Flutter version %s, got %s (description: %s)",
					tc.name, tc.expected, resultVersion, tc.description)
			}
		})
	}
}

func TestConvertStringVersionToNumber(t *testing.T) {
	testCases := []struct {
		name     string
		version  string
		expected int
	}{
		{
			name:     "Version 8.14",
			version:  "8.14",
			expected: 81400,
		},
		{
			name:     "Version 8.12",
			version:  "8.12",
			expected: 81200,
		},
		{
			name:     "Version 8.10.2",
			version:  "8.10.2",
			expected: 81002,
		},
		{
			name:     "Version 8.3",
			version:  "8.3",
			expected: 80300,
		},
		{
			name:     "Version 7.6.3",
			version:  "7.6.3",
			expected: 70603,
		},
		{
			name:     "Version 7.6",
			version:  "7.6",
			expected: 70600,
		},
		{
			name:     "Version 7.5",
			version:  "7.5",
			expected: 70500,
		},
		{
			name:     "Version 7.3",
			version:  "7.3",
			expected: 70300,
		},
		{
			name:     "Version 7.0.2",
			version:  "7.0.2",
			expected: 70002,
		},
		{
			name:     "Version 6.7",
			version:  "6.7",
			expected: 60700,
		},
		{
			name:     "Version 6.1.1",
			version:  "6.1.1",
			expected: 60101,
		},
		{
			name:     "Version 5.6.2",
			version:  "5.6.2",
			expected: 50602,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := ConvertStringVersionToNumber(tc.version)
			if result != tc.expected {
				t.Errorf("%s: Expected %d, got %d", tc.name, tc.expected, result)
			}
		})
	}
}

func TestNumToVersionString(t *testing.T) {
	testCases := []struct {
		name     string
		version  int
		expected string
	}{
		{
			name:     "Version 33802",
			version:  33802,
			expected: "3.38.2",
		},
		{
			name:     "Version 33200",
			version:  33200,
			expected: "3.32.0",
		},
		{
			name:     "Version 32700",
			version:  32700,
			expected: "3.27.0",
		},
		{
			name:     "Version 32403",
			version:  32403,
			expected: "3.24.3",
		},
		{
			name:     "Version 31600",
			version:  31600,
			expected: "3.16.0",
		},
		{
			name:     "Version 30700",
			version:  30700,
			expected: "3.7.0",
		},
		{
			name:     "Version 21000",
			version:  21000,
			expected: "2.10.0",
		},
		{
			name:     "Version 20800",
			version:  20800,
			expected: "2.8.0",
		},
		{
			name:     "Version 20000",
			version:  20000,
			expected: "2.0.0",
		},
		{
			name:     "Version 12200",
			version:  12200,
			expected: "1.22.0",
		},
		{
			name:     "Version 11700",
			version:  11700,
			expected: "1.17.0",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := NumToVersionString(tc.version)
			if result != tc.expected {
				t.Errorf("%s: Expected %s, got %s", tc.name, tc.expected, result)
			}
		})
	}
}
