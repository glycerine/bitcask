package migrations

import (
	"io"
	"os"

	"github.com/glycerine/bitcask/v2/internal"
)

// ApplyV0ToV1 applies the v0 to v1 migration to the given database by iterating
// over all datafiles in the given directory and rewriting them in the new format.
// The temp directory is used as a temporary location to write the new datafiles
// to. The maxDatafileSize parameter is used to split large datafiles into
// smaller ones.
func ApplyV0ToV1(dir string, maxDatafileSize uint64) error {
	temp, err := prepare(dir)
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	err = applyV0ToV1(dir, temp, maxDatafileSize)
	if err != nil {
		return err
	}
	return cleanup(dir, temp)
}

// applyV0ToV1 applies the v0 to v1 migration to the given database by iterating
// over all datafiles in the given directory and rewriting them in the new
// format. The temp directory is used as a temporary location to write the new
// datafiles to. The maxDatafileSize parameter is used to split large datafiles
// into smaller ones.
func applyV0ToV1(dir, temp string, maxDatafileSize uint64) error {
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
			entry, err := getV0Entry(df, off)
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
			// Add a TTL to the entry (zero value means no TTL).
			newEntry := make([]byte, len(entry)+ttlSize)
			copy(newEntry[:len(entry)], entry)
			n, err := datafile.Write(newEntry)
			if err != nil {
				return err
			}
			newOffset += n
			off += int64(len(entry))
		}
	}
	return datafile.Sync()
}

// getV0Entry reads the key and value size prefix from the given file at the
// given offset into a new byte slice. The key and value size is then used to
// read the whole entry from the file at the given offset, by reading the
// key, value, and checksum. The prefix and the entry bytes are then
// concatenated and returned as a single byte slice.
func getV0Entry(f *os.File, offset int64) ([]byte, error) {
	prefixBytes, err := readPrefix(f, offset)
	if err != nil {
		return nil, err
	}
	actualKeySize, actualValueSize := getKeyValueSize(prefixBytes)
	entryBytes, err := read(f, uint64(actualKeySize)+actualValueSize+checksumSize, offset+keySize+valueSize)
	if err != nil {
		return nil, err
	}
	return append(prefixBytes, entryBytes...), nil
}
