package utils

import (
	"crypto/md5"
	"image"
	"io"
)

func IsImage(data io.Reader) bool {
	_, format, err := image.Decode(data)
	if err != nil {
		return false
	}
	if format != "gif" && format != "jpeg" && format != "png" {
		return false
	}
	return true
}

func MD5(data []byte) []byte {
	sum := md5.Sum(data)
	return sum[:]
}
