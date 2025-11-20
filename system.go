package main

import "fmt"

// Fragment2: 恢复正常的 main 分支后可见
const KeyFragment2 = "m41n_br4nch_r3st0r3d"

func CheckSystemIntegrity() bool {
	// 检查是否所有必要组件都已加载

	requiredComponents := []string{
		"AuthSystem",
		"TokenBuilder",
		"Encryption",
		"ReleaseCore",
		"MainSystem",
	}

	loadedComponents := 0
	for _, comp := range requiredComponents {
		if IsComponentLoaded(comp) {
			loadedComponents++
		}
	}

	if loadedComponents < len(requiredComponents) {
		fmt.Printf("⚠️  组件加载: %d/%d\n", loadedComponents, len(requiredComponents))
		return false
	}

	return true
}

func IsComponentLoaded(component string) bool {
	// 简化的组件检查
	switch component {
	case "MainSystem":
		return KeyFragment2 != ""
	case "AuthSystem":
		return GetFragmentFromAuth() != ""
	case "TokenBuilder":
		return GetFragmentFromTokenBuilder() != ""
	case "Encryption":
		return GetFragmentFromEncryption() != ""
	case "ReleaseCore":
		return GetFragmentFromRelease() != ""
	}
	return false
}
