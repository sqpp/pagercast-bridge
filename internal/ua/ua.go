package ua

import (
	"fmt"
	"os"
	"runtime"
)

const Version = "0.1.0"

// UserAgent returns PagerCast-Bridge/{Version} (suffix) for HTTP and Socket.IO requests.
func UserAgent() string {
	suffix, err := os.Hostname()
	if err != nil || suffix == "" {
		suffix = runtime.GOOS + "/" + runtime.GOARCH
	}
	return fmt.Sprintf("PagerCast-Bridge/%s (%s)", Version, suffix)
}
