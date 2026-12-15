//go:build unix && !freebsd && !dragonfly

package main

import (
	"os/signal"
	"syscall"
)

func fileSizeLimitSupported() bool { return true }

func applyFileSizeLimit(n uint64) error {
	signal.Ignore(syscall.SIGXFSZ)
	return syscall.Setrlimit(syscall.RLIMIT_FSIZE, &syscall.Rlimit{Cur: n, Max: n})
}
