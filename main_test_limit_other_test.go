//go:build !unix

package main

import "errors"

func fileSizeLimitSupported() bool { return false }

func applyFileSizeLimit(n uint64) error {
	return errors.New("file size limit not supported on this platform")
}
