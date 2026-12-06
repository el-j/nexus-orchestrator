package fs_workspace

import "errors"

// SetAbsPath replaces how paths are made absolute and returns a function that restores it.
func SetAbsPath(f func(string) (string, error)) (restore func()) {
	old := absPath
	absPath = f
	return func() { absPath = old }
}

// VerifyProbe exposes the probe verdict for table tests.
func VerifyProbe(writeErr error, got, want []byte, readErr, removeErr error) error {
	return verifyProbe(writeErr, got, want, readErr, removeErr)
}

// WriteAll exposes the probe writer for tests with failing files.
var WriteAll = writeAll

var _ = errors.New
