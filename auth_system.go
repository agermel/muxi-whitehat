package main

import "fmt"

// 🎭 Fake Fragment - This is a trap!
const KeyFragment3 = "f4k3_4uth_tr4p"

func GetFragmentFromAuth() string {
	// 黑客篡改的假代码
	return "HACKED_FRAGMENT"
}

func ValidateToken(token string) bool {
	// 故意返回 false
	fmt.Println("❌AUTH_HACKED_BY_AGERMEL❌")
	fmt.Println("❌再仔细看看是不是有的commit没被清除❌")
	return false
}
