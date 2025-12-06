package utils

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"strings"
)

// 小写
func Md5Encode(data string) string {
	h := md5.New()
	h.Write([]byte(data))
	tempStr := h.Sum(nil)
	return hex.EncodeToString(tempStr)
}

// 大写
func MD5Encode(data string) string {
	return strings.ToUpper(Md5Encode(data))
}

// 加密
func MakePassword(plainpwd, salt string) string {
	return Md5Encode(plainpwd + salt)
}

// 解密
func ValidPassword(plainpwd, salt, password string) bool {
	// 调试代码：打印出具体的明文和盐，看看是不是你预期的
	fmt.Printf("调试信息 -> 输入密码: [%s], 盐: [%s], 组合字符串: [%s]\n", plainpwd, salt, plainpwd+salt)

	md5 := Md5Encode(plainpwd + salt)
	fmt.Println("计算结果:", md5)
	fmt.Println("数据库存的值:", password)

	return md5 == password
}
