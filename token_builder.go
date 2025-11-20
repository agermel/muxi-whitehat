package main

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"strings"
)

// Fragment4: 在正确的 commit 中
const KeyFragment4 = "t0k3n_bu1ld3r_v1"

func GetFragmentFromTokenBuilder() string {
	return KeyFragment4
}

func GenerateToken(fragments []string) string {
	if len(fragments) < 5 {
		return ""
	}

	// 按字母顺序排序
	sort.Strings(fragments)

	// 组合所有碎片
	combined := strings.Join(fragments, "|")

	// 生成 SHA256 hash
	hash := sha256.Sum256([]byte(combined))
	return hex.EncodeToString(hash[:])
}

func CollectAllFragments() []string {
	var fragments []string

	if frag := GetFragmentFromRelease(); frag != "" {
		fragments = append(fragments, frag)
	}

	if frag := KeyFragment2; frag != "" {
		fragments = append(fragments, frag)
	}

	if frag := GetFragmentFromAuth(); frag != "" {
		fragments = append(fragments, frag)
	}

	if frag := GetFragmentFromTokenBuilder(); frag != "" {
		fragments = append(fragments, frag)
	}

	if frag := GetFragmentFromEncryption(); frag != "" {
		fragments = append(fragments, frag)
	}

	return fragments
}
