package migrations

import (
	"encoding/binary"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Test_ApplyV0ToV1 tests the v0 to v1 migration function by writing three
// files with the same data in the v0 format, applying the migration, and then
// checking that the same data is present in the new files in the v1 format.
func Test_ApplyV0ToV1(t *testing.T) {
	testDir, err := os.MkdirTemp("", "bitcask")
	require.NoError(t, err)
	defer os.RemoveAll(testDir)

	w0, err := os.OpenFile(filepath.Join(testDir, "000000000.data"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0640)
	require.NoError(t, err)
	w1, err := os.OpenFile(filepath.Join(testDir, "000000001.data"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0640)
	require.NoError(t, err)
	w2, err := os.OpenFile(filepath.Join(testDir, "000000002.data"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0640)
	require.NoError(t, err)
	defer w0.Close()
	defer w1.Close()
	defer w2.Close()

	buf := make([]byte, 104)
	binary.BigEndian.PutUint32(buf[:4], 5)
	binary.BigEndian.PutUint64(buf[4:12], 7)
	copy(buf[12:28], "mykeymyvalue0AAA")
	binary.BigEndian.PutUint32(buf[28:32], 3)
	binary.BigEndian.PutUint64(buf[32:40], 5)
	copy(buf[40:52], "keyvalue0BBB")

	_, err = w0.Write(buf[:52])
	require.NoError(t, err)
	_, err = w1.Write(buf[:52])
	require.NoError(t, err)
	_, err = w2.Write(buf[:52])
	require.NoError(t, err)

	require.NoError(t, ApplyV0ToV1(testDir, 104))

	r0, err := os.Open(filepath.Join(testDir, "000000000.data"))
	require.NoError(t, err)
	defer r0.Close()

	n, err := io.ReadFull(r0, buf)
	require.NoError(t, err)
	assert.Equal(t, 104, n)
	assert.Equal(t, "0000000500000000000000076d796b65796d7976616c75653041414100000000000000000000000300000000000000056b657976616c75653042424200000000000000000000000500000000000000076d796b65796d7976616c7565304141410000000000000000", hex.EncodeToString(buf))

	r1, err := os.Open(filepath.Join(testDir, "000000001.data"))
	require.NoError(t, err)
	defer r1.Close()

	n, err = io.ReadFull(r1, buf[:100])
	require.NoError(t, err)
	assert.Equal(t, 100, n)
	assert.Equal(t, "0000000300000000000000056b657976616c75653042424200000000000000000000000500000000000000076d796b65796d7976616c75653041414100000000000000000000000300000000000000056b657976616c7565304242420000000000000000", hex.EncodeToString(buf[:100]))
}
