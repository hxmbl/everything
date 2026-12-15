//go:build freebsd || dragonfly

package main

import (
	"fmt"
	"math"
	"os/signal"
	"syscall"
)

func fileSizeLimitSupported() bool { return true }

func applyFileSizeLimit(n uint64) error {
	if n > math.MaxInt64 {
		return fmt.Errorf("file size limit %d overflows rlimit", n)
	}
	signal.Ignore(syscall.SIGXFSZ)
	v := int64(n)
	return syscall.Setrlimit(syscall.RLIMIT_FSIZE, &syscall.Rlimit{Cur: v, Max: v})
}
