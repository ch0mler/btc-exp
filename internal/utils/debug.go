package utils

import "os"

func DebugMode() bool {
	return os.Getenv("DEBUG") != ""
}
