package migrations

import (
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestApplyV1ToV2 tests the v1 to v2 migration function by writing a file with
// a single entry in the v1 format, applying the migration, and then checking
// that the same data is present in the new file in the v2 format.
func TestApplyV1ToV2(t *testing.T) {
	t.Parallel()

	tmpDir, err := os.MkdirTemp("", "bitcask")
	require.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	data := []byte{
		// mykey:myvalue
		0x00, 0x00, 0x00, 0x05, // key size,
		0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x07, // value size
		'm', 'y', 'k', 'e', 'y', // key
		'm', 'y', 'v', 'a', 'l', 'u', 'e', // value,
		'0', 'A', 'A', 'A', // checksum
		0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, // ttl

		// foo:bar
		0x00, 0x00, 0x00, 0x03, // key size,
		0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x03, // value size
		'f', 'o', 'o', // key
		'b', 'a', 'r', // value,
		0x76, 0xff, 0x8c, 0xaa, //checksum
		0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, // ttl
	}

	w, err := os.OpenFile(filepath.Join(tmpDir, "000000000.data"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0640)
	require.NoError(t, err)
	defer w.Close()

	_, err = w.Write(data)
	require.NoError(t, err)

	require.NoError(t, ApplyV1ToV2(tmpDir, 104))

	r, err := os.Open(filepath.Join(tmpDir, "000000000.data"))
	require.NoError(t, err)
	defer r.Close()

	var buf []byte
	buf, err = io.ReadAll(r)
	require.NoError(t, err)
	assert.Len(t, buf, 50)
	assert.Equal(t, "0000000500000000000000076d796b65796d7976616c756530414141000000030000000000000003666f6f62617276ff8caa", hex.EncodeToString(buf))
}
