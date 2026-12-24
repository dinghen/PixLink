package redis

import "strings"

const ServicPrefix = "pixhub_"

func GetKey(key string, parts ...string) string {
	if key == "" {
		return ""
	}
	key = ServicPrefix + key

	if len(parts) == 0 {
		return key
	}

	key = key + "_" + strings.Join(parts, "_")
	return key
}
