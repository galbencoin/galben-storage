//go:build !windows

package files

import (
	"os"
)

// A link fails if the destination exists. A rename replaces it atomically.
var (
	linkFile    = os.Link
	replaceFile = os.Rename
)

// createTemp creates a private temporary file in dir.
func createTemp(dir, prefix string) (*os.File, error) {
	return os.CreateTemp(dir, prefix+"*")
}

// CreatePrivate creates an empty private file, opened to append. If the file
// exists, the error matches fs.ErrExist.
func CreatePrivate(path string) (*os.File, error) {
	return os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY|os.O_APPEND, 0600)
}

// The permission bits already describe the access on this platform.
func checkPath(string) error   { return nil }
func checkFile(*os.File) error { return nil }
