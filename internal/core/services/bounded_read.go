package services

import (
	"fmt"
	"io"
	"io/fs"

	"nexus-orchestrator/internal/core/domain"
)

// errUnusableFile reports a file that is not a regular file or exceeds its size limit.
var errUnusableFile = fmt.Errorf("not a regular file within the size limit: %w", domain.ErrPathNotAllowed)

// statReader is the part of *os.File that readBoundedFile needs.
type statReader interface {
	io.Reader
	Stat() (fs.FileInfo, error)
}

// readBoundedFile reads a whole regular file of at most limit bytes. A directory, device or larger file,
// and a file that grows past the limit while it is read, yield errUnusableFile.
func readBoundedFile(f statReader, limit int64) ([]byte, error) {
	info, err := f.Stat()
	if err != nil {
		return nil, fmt.Errorf("stat: %w", err)
	}
	if !info.Mode().IsRegular() || info.Size() > limit {
		return nil, errUnusableFile
	}
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return nil, fmt.Errorf("read: %w", err)
	}
	if int64(len(data)) > limit {
		return nil, errUnusableFile
	}
	return data, nil
}
