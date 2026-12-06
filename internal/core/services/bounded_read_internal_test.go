package services

import (
	"errors"
	"io"
	"io/fs"
	"strings"
	"testing"
	"time"

	"nexus-orchestrator/internal/core/domain"
)

type fakeInfo struct {
	mode fs.FileMode
	size int64
}

func (fakeInfo) Name() string        { return "f" }
func (i fakeInfo) Size() int64       { return i.size }
func (i fakeInfo) Mode() fs.FileMode { return i.mode }
func (fakeInfo) ModTime() time.Time  { return time.Time{} }
func (i fakeInfo) IsDir() bool       { return i.mode.IsDir() }
func (fakeInfo) Sys() any            { return nil }

type fakeFile struct {
	info    fakeInfo
	statErr error
	body    io.Reader
}

func (f fakeFile) Stat() (fs.FileInfo, error) { return f.info, f.statErr }
func (f fakeFile) Read(p []byte) (int, error) { return f.body.Read(p) }

type brokenReader struct{}

func (brokenReader) Read([]byte) (int, error) { return 0, errors.New("disk error") }

func TestReadBoundedFile(t *testing.T) {
	regular := fakeInfo{size: 5}
	cases := []struct {
		name     string
		file     fakeFile
		wantErr  string
		unusable bool
	}{
		{"reads a regular file", fakeFile{info: regular, body: strings.NewReader("hello")}, "", false},
		{"stat fails", fakeFile{statErr: errors.New("gone"), body: strings.NewReader("")}, "stat", false},
		{"a directory", fakeFile{info: fakeInfo{mode: fs.ModeDir}, body: strings.NewReader("")}, "not a regular file", true},
		{"a device", fakeFile{info: fakeInfo{mode: fs.ModeDevice}, body: strings.NewReader("")}, "not a regular file", true},
		{"larger than the limit", fakeFile{info: fakeInfo{size: 6}, body: strings.NewReader("")}, "size limit", true},
		{"grows while read", fakeFile{info: regular, body: strings.NewReader("hello world")}, "size limit", true},
		{"read fails", fakeFile{info: regular, body: brokenReader{}}, "read", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			data, err := readBoundedFile(tc.file, 5)
			if tc.wantErr == "" {
				if err != nil || string(data) != "hello" {
					t.Fatalf("data = %q, err = %v", data, err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("err = %v, want %q", err, tc.wantErr)
			}
			if errors.Is(err, errUnusableFile) != tc.unusable || errors.Is(err, domain.ErrPathNotAllowed) != tc.unusable {
				t.Fatalf("err = %v, unusable = %t", err, tc.unusable)
			}
		})
	}
}
