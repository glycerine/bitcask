package migrations

import (
	"io"
	"os"

	"github.com/glycerine/bitcask/v2/internal"
)

// ApplyV1ToV2 applies the v1 to v2 migration to the given database by
// iterating over all datafiles in the given directory and rewriting them
// in the new format. The temp directory is used as a temporary location
// to write the new datafiles to. The maxDatafileSize parameter is used
// to split large datafiles into smaller ones.
func ApplyV1ToV2(dir string, maxDatafileSize uint64) error {
	temp, err := prepare(dir)
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	err = applyV1ToV2(dir, temp, maxDatafileSize)
	if err != nil {
		return err
	}
	return cleanup(dir, temp)
}

func applyV1ToV2(dir, temp string, maxDatafileSize uint64) error {
	datafilesPath, err := internal.GetDatafiles(dir)
	if err != nil {
		return err
	}
	var id, newOffset int
	datafile, err := getNewDatafile(temp, id)
	if err != nil {
		return err
	}
	id++
	for _, p := range datafilesPath {
		df, err := os.Open(p)
		if err != nil {
			return err
		}
		var off int64
		for {
			entry, err := getV1Entry(df, off)
			if err == io.EOF {
				break
			}
			if err != nil {
				return err
			}
			if uint64(newOffset+len(entry)) > maxDatafileSize {
				err = datafile.Sync()
				if err != nil {
					return err
				}
				datafile, err = getNewDatafile(temp, id)
				if err != nil {
					return err
				}
				id++
				newOffset = 0
			}
			// Drop the last 8 bytes (key's ttl)).
			entry = entry[:len(entry)-ttlSize]
			n, err := datafile.Write(entry)
			if err != nil {
				return err
			}
			newOffset += n
			// Skip the last 8 bytes (key's ttl)).
			off += int64(len(entry) + ttlSize)
		}
	}
	return datafile.Sync()
}

// getV1Entry reads the key and value size prefix from the given file at the
// given offset into a new byte slice. The key and value size is then used to
// read the whole entry from the file at the given offset, by reading the
// key, value, and checksum. The prefix and the entry bytes are then
// concatenated and returned as a single byte slice.
func getV1Entry(f *os.File, offset int64) ([]byte, error) {
	prefixBytes, err := readPrefix(f, offset)
	if err != nil {
		return nil, err
	}
	actualKeySize, actualValueSize := getKeyValueSize(prefixBytes)
	entryBytes, err := read(f, uint64(actualKeySize)+actualValueSize+checksumSize+ttlSize, offset+keySize+valueSize)
	if err != nil {
		return nil, err
	}
	return append(prefixBytes, entryBytes...), nil
}
