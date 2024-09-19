// Package migrations contains functions to run migrations
package migrations

import (
	"encoding/binary"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"time"
)

// This packages contains functions to run migrations
// What follows is a list of all migrations and their changes.
//
// Changes:
//
// 1 -> 2
//   - Remove support for keys with expiry (TTL).
//
// 0 -> 1
//   - Add support for keys with expiry (TTL).

const (
	keySize                 = 4
	valueSize               = 8
	checksumSize            = 4
	ttlSize                 = 8
	defaultDatafileFilename = "%09d.data"
)

// EntryV2 is a v2 entry
type EntryV2 struct {
	Checksum uint32
	Key      []byte
	Value    []byte
}

// EntryV1 is a v1 entry
type EntryV1 struct {
	Checksum uint32
	Key      []byte
	Offset   int64
	Value    []byte
	Expiry   *time.Time
}

// prepare creates a temporary directory inside the given directory that will
// be used during the migration process to store temporary files.
func prepare(dir string) (string, error) {
	return os.MkdirTemp(dir, "migration")
}

// cleanup cleans up the temporary directory by removing the old datafiles
// and then moves the new datafiles from the temporary directory to the
// original directory.
func cleanup(dir, temp string) error {
	files, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, file := range files {
		if !file.IsDir() {
			err := os.RemoveAll(path.Join([]string{dir, file.Name()}...))
			if err != nil {
				return err
			}
		}
	}
	files, err = os.ReadDir(temp)
	if err != nil {
		return err
	}
	for _, file := range files {
		err := os.Rename(
			path.Join([]string{temp, file.Name()}...),
			path.Join([]string{dir, file.Name()}...),
		)
		if err != nil {
			return err
		}
	}
	return nil
}

// getNewDatafile opens a new datafile with the given id in the given
// directory. The file is created if it doesn't exist, and is opened with
// os.O_APPEND so that writes will be appended to the end of the file.
// The file is also opened with os.O_CREATE so that the file will be
// created if it doesn't already exist.
func getNewDatafile(tempDir string, id int) (*os.File, error) {
	datafileName := fmt.Sprintf(defaultDatafileFilename, id)
	datafilePath := filepath.Join(tempDir, datafileName)
	return os.OpenFile(datafilePath, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0640)
}

// readPrefix reads the key and value size prefix from the given file at the
// given offset into a new byte slice.
func readPrefix(f *os.File, offset int64) ([]byte, error) {
	prefixBuf := make([]byte, keySize+valueSize)
	_, err := f.ReadAt(prefixBuf, offset)
	if err != nil {
		return nil, err
	}
	return prefixBuf, nil
}

// read reads from the given file at the given offset into a new byte slice
// of size bufSize.
func read(f *os.File, bufSize uint64, offset int64) ([]byte, error) {
	buf := make([]byte, bufSize)
	_, err := f.ReadAt(buf, offset)
	if err != nil {
		return nil, err
	}
	return buf, nil
}

// getKeyValueSize reads the key and value sizes from the given byte slice.
//
// The given byte slice is expected to be a prefix of an entry, and the
// function returns the key and value sizes as read from the given byte
// slice.
func getKeyValueSize(buf []byte) (uint32, uint64) {
	actualKeySize := binary.BigEndian.Uint32(buf[:keySize])
	actualValueSize := binary.BigEndian.Uint64(buf[keySize:])
	return actualKeySize, actualValueSize
}
