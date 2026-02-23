package flutter_utils

import (
	"strconv"
	"strings"
)

// FlutterVersionResolver 根据 package 版本反查 Flutter 版本
type FlutterVersionResolver struct {
	// packageName -> packageVersion -> minFlutterVersion
	mapping map[string]map[string]string
}

// NewFlutterVersionResolver 创建版本解析器
func NewFlutterVersionResolver() *FlutterVersionResolver {
	return &FlutterVersionResolver{
		mapping: buildVersionMapping(),
	}
}

// FindMinimumFlutterVersion 根据 package 名称和版本查找最低兼容的 Flutter 版本
// packageName: 如 "meta", "collection", "async", "path"
// packageVersion: 如 "1.16.0", "^1.16.0"
// 返回: 最低兼容的 Flutter 版本号，如 "3.10.0"，如果没有找到返回空字符串
func (r *FlutterVersionResolver) FindMinimumFlutterVersion(packageName, packageVersion string) string {
	pkgMapping, exists := r.mapping[packageName]
	if !exists {
		return ""
	}

	// 清理版本号（去掉 ^ ~ >= < 等前缀）
	cleanVersion := strings.TrimLeft(packageVersion, "^~>=<")
	target := parseVersion(cleanVersion)
	if target == nil {
		return ""
	}

	var result string
	var minFlutterVersion *version

	for pkgVer, flutterVersion := range pkgMapping {
		pv := parseVersion(pkgVer)
		if pv == nil {
			continue
		}

		// 如果 package 版本 >= 目标版本
		if compareVersions(pv, target) >= 0 {
			// 取该 package 版本对应的 Flutter 版本
			fv := parseVersion(flutterVersion)
			if fv == nil {
				continue
			}

			if minFlutterVersion == nil || compareVersions(fv, minFlutterVersion) < 0 {
				minFlutterVersion = fv
				result = flutterVersion
			}
		}
	}

	return result
}

// version 表示语义化版本
type version struct {
	major int
	minor int
	patch int
}

// parseVersion 解析版本号字符串
// 支持格式: x.y.z, x.y
func parseVersion(v string) *version {
	parts := strings.Split(v, ".")
	if len(parts) < 2 {
		return nil
	}

	major, err := strconv.Atoi(parts[0])
	if err != nil {
		return nil
	}

	minor, err := strconv.Atoi(parts[1])
	if err != nil {
		return nil
	}

	patch := 0
	if len(parts) >= 3 {
		// Handle类似 "0," 的情况
		patchStr := strings.TrimRight(parts[2], ",")
		p, err := strconv.Atoi(patchStr)
		if err == nil {
			patch = p
		}
	}

	return &version{major: major, minor: minor, patch: patch}
}

// compareVersions 比较两个版本号
// 返回: -1 表示 v1 < v2, 0 表示 v1 == v2, 1 表示 v1 > v2
func compareVersions(v1, v2 *version) int {
	if v1.major != v2.major {
		if v1.major < v2.major {
			return -1
		}
		return 1
	}
	if v1.minor != v2.minor {
		if v1.minor < v2.minor {
			return -1
		}
		return 1
	}
	if v1.patch != v2.patch {
		if v1.patch < v2.patch {
			return -1
		}
		return 1
	}
	return 0
}

// buildVersionMapping 构建版本映射数据
// 数据来源于 fetch_flutter_data.go 脚本从 Flutter GitHub 仓库提取
// 实际实现在 flutter_version_mapping.go 文件中

// GetFlutterVersionByPackage 根据 package 信息获取 Flutter 版本
// 这是一个便捷函数，直接使用默认的解析器
func GetFlutterVersionByPackage(packageName, packageVersion string) string {
	resolver := NewFlutterVersionResolver()
	return resolver.FindMinimumFlutterVersion(packageName, packageVersion)
}
