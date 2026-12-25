package utils

import "strings"

import (
	"fmt"
	"math"
)

const base62Chars = "9fgpqWXYZAab234cdQRSTe015hiGHIJKjk678stuvNOPUVrwxylmnozFLMBCDE"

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

// ParseBase62 decodes a short key and rejects invalid or overflowing input.
func ParseBase62(key string) (int64, error) {
	if key == "" {
		return 0, fmt.Errorf("short key is empty")
	}
	var value int64
	for _, char := range key {
		digit := strings.IndexRune(base62Chars, char)
		if digit < 0 {
			return 0, fmt.Errorf("invalid short key character %q", char)
		}
		if value > (math.MaxInt64-int64(digit))/62 {
			return 0, fmt.Errorf("short key overflows int64")
		}
		value = value*62 + int64(digit)
	}
	if value == 0 {
		return 0, fmt.Errorf("short key decodes to zero")
	}
	return value, nil
}
