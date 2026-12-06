package fs_writer

import "os"

// SetAbsPath replaces how paths are made absolute and returns a function that restores it.
func SetAbsPath(f func(string) (string, error)) (restore func()) {
	old := absPath
	absPath = f
	return func() { absPath = old }
}

// SetOpenRoot replaces how workspace roots are opened and returns a function that restores it.
func SetOpenRoot(f func(string) (*os.Root, error)) (restore func()) {
	old := openRoot
	openRoot = f
	return func() { openRoot = old }
}
