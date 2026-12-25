package utils

import (
	"crypto/md5"
	"image"
	"io"
	"net/url"
	"strings"

	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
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

func IsUrl(raw string) bool {
	if raw == "" || strings.ContainsAny(raw, " \t\r\n") {
		return false
	}

	u, err := url.Parse(raw)
	if err != nil {
		return false
	}

	if u.Scheme != "https" && u.Scheme != "http" {
		return false
	}

	return u.Host != ""
}
