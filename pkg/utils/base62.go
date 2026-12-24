package utils

import "strings"

const base62Chars = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

// ToBase62 把十进制 ID 编码成 Base62 短链
func ToBase62(id int64) string {
	if id == 0 {
		return string(base62Chars[0]) // "0"
	}
	var buf [11]byte // uint64 最多需要 11 位 Base62（62^11 > 2^64）
	i := len(buf)
	for id > 0 {
		i--
		buf[i] = base62Chars[id%62] // 取余，从低位开始填
		id /= 62
	}
	return string(buf[i:]) // buf[i:] 自然就是"高位→低位"
}

// ToBase10 把 Base62 短链解码回十进制 ID
func ToBase10(str string) int64 {
	var res int64
	for _, s := range str {
		val := strings.IndexRune(base62Chars, s) // 查字母表
		res = res*62 + int64(val)                // Horner：先乘再加
	}
	return res
}
