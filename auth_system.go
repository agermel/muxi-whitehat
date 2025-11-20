package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// Fragment3: 正确的认证系统分支
const KeyFragment3 = "4uth_syst3m_s3cur3"

func GetFragmentFromAuth() string {
	return KeyFragment3
}

func ValidateToken(token string) bool {
	fmt.Println(token)
	// 1. 基础检查（防止有人乱输入）
	if len(token) != 64 {
		return false
	}

	// 2. 远程服务器验证
	client := http.Client{
		Timeout: 5 * time.Second,
	}

	resp, err := client.Get("http://49.235.39.167:8080/verify?token=" + token)
	if err != nil {
		return false
	}

	defer resp.Body.Close()

	// JSON 解析
	var result struct {
		Valid bool `json:"valid"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return false
	}

	return result.Valid
}
