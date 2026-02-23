package flutter_utils

import (
	"testing"
)

func TestFindMinimumFlutterVersion(t *testing.T) {
	resolver := NewFlutterVersionResolver()

	tests := []struct {
		name           string
		packageName    string
		packageVersion string
		want           string
	}{
		{
			name:           "meta 1.15.0 应该返回 3.24.0",
			packageName:    "meta",
			packageVersion: "1.15.0",
			want:           "3.24.0",
		},
		{
			name:           "meta ^1.15.0 应该返回 3.24.0",
			packageName:    "meta",
			packageVersion: "^1.15.0",
			want:           "3.24.0",
		},
		{
			name:           "meta 1.12.0 应该返回 3.22.0",
			packageName:    "meta",
			packageVersion: "1.12.0",
			want:           "3.22.0",
		},
		{
			name:           "meta 1.17.0 应该返回 3.38.0",
			packageName:    "meta",
			packageVersion: "1.17.0",
			want:           "3.38.0",
		},
		{
			name:           "collection 1.17.0 应该返回 3.7.0",
			packageName:    "collection",
			packageVersion: "1.17.0",
			want:           "3.7.0",
		},
		{
			name:           "collection 1.19.0 应该返回 3.27.0",
			packageName:    "collection",
			packageVersion: "1.19.0",
			want:           "3.27.0",
		},
		{
			name:           "collection 1.19.1 应该返回 3.29.0",
			packageName:    "collection",
			packageVersion: "1.19.1",
			want:           "3.29.0",
		},
		{
			name:           "不存在的 package 返回空",
			packageName:    "notexist",
			packageVersion: "1.0.0",
			want:           "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := resolver.FindMinimumFlutterVersion(tt.packageName, tt.packageVersion)
			if got != tt.want {
				t.Errorf("FindMinimumFlutterVersion() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseVersion(t *testing.T) {
	tests := []struct {
		name    string
		version string
		want    *version
	}{
		{
			name:    "标准版本 1.16.0",
			version: "1.16.0",
			want:    &version{major: 1, minor: 16, patch: 0},
		},
		{
			name:    "两位的版本 3.0",
			version: "3.0",
			want:    &version{major: 3, minor: 0, patch: 0},
		},
		{
			name:    "带逗号的版本 1.16.0,",
			version: "1.16.0,",
			want:    &version{major: 1, minor: 16, patch: 0},
		},
		{
			name:    "无效版本",
			version: "invalid",
			want:    nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseVersion(tt.version)
			if tt.want == nil {
				if got != nil {
					t.Errorf("parseVersion() = %v, want nil", got)
				}
				return
			}
			if got == nil {
				t.Errorf("parseVersion() = nil, want %v", tt.want)
				return
			}
			if got.major != tt.want.major || got.minor != tt.want.minor || got.patch != tt.want.patch {
				t.Errorf("parseVersion() = %v.%v.%v, want %v.%v.%v",
					got.major, got.minor, got.patch,
					tt.want.major, tt.want.minor, tt.want.patch)
			}
		})
	}
}

func TestCompareVersions(t *testing.T) {
	tests := []struct {
		name string
		v1   *version
		v2   *version
		want int
	}{
		{
			name: "1.0.0 < 2.0.0",
			v1:   &version{major: 1, minor: 0, patch: 0},
			v2:   &version{major: 2, minor: 0, patch: 0},
			want: -1,
		},
		{
			name: "2.0.0 > 1.0.0",
			v1:   &version{major: 2, minor: 0, patch: 0},
			v2:   &version{major: 1, minor: 0, patch: 0},
			want: 1,
		},
		{
			name: "1.0.0 == 1.0.0",
			v1:   &version{major: 1, minor: 0, patch: 0},
			v2:   &version{major: 1, minor: 0, patch: 0},
			want: 0,
		},
		{
			name: "1.1.0 > 1.0.0",
			v1:   &version{major: 1, minor: 1, patch: 0},
			v2:   &version{major: 1, minor: 0, patch: 0},
			want: 1,
		},
		{
			name: "1.0.1 > 1.0.0",
			v1:   &version{major: 1, minor: 0, patch: 1},
			v2:   &version{major: 1, minor: 0, patch: 0},
			want: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := compareVersions(tt.v1, tt.v2)
			if got != tt.want {
				t.Errorf("compareVersions() = %v, want %v", got, tt.want)
			}
		})
	}
}
