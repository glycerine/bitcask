package bitcask

import (
	"io/ioutil"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestList(t *testing.T) {
	assert := assert.New(t)

	testDir, err := ioutil.TempDir("", "bitcask")
	assert.NoError(err)

	var (
		db *Bitcask
		l  *List
	)

	t.Run("Setup", func(t *testing.T) {
		t.Run("Open", func(t *testing.T) {
			db, err = Open(testDir)
			assert.NoError(err)
			l = db.List([]byte("foo"))
		})
	})

	t.Run("Append", func(t *testing.T) {
		err := l.Append([]byte("one"))
		assert.NoError(err)

		err = l.Append([]byte("two"))
		assert.NoError(err)

		err = l.Append([]byte("three"))
		assert.NoError(err)

		err = l.Append([]byte("four"))
		assert.NoError(err)

		err = l.Append([]byte("five"))
		assert.NoError(err)

		err = l.Append([]byte("six"))
		assert.NoError(err)

		err = l.Append([]byte("seven"))
		assert.NoError(err)
	})

	t.Run("Len", func(t *testing.T) {
		n, err := l.Len()
		assert.NoError(err)
		assert.Equal(int64(7), n)
	})

	t.Run("Range", func(t *testing.T) {
		type Pair struct {
			I int64
			V []byte
		}

		tests := []struct {
			Name        string
			Want        []Pair
			Start, Stop int64
		}{
			{
				"All",
				[]Pair{
					{0, []byte("one")},
					{1, []byte("two")},
					{2, []byte("three")},
					{3, []byte("four")},
					{4, []byte("five")},
					{5, []byte("six")},
					{6, []byte("seven")},
				},
				0, -1,
			},
			{
				"Middle",
				[]Pair{
					{2, []byte("three")},
					{3, []byte("four")},
					{4, []byte("five")},
				},
				2, 4,
			},
			{
				"Front",
				[]Pair{
					{0, []byte("one")},
					{1, []byte("two")},
					{2, []byte("three")},
				},
				0, 2,
			},
			{
				"Tail",
				[]Pair{
					{4, []byte("five")},
					{5, []byte("six")},
					{6, []byte("seven")},
				},
				4, -1,
			},
			{
				"Out-of-bounds-after",
				[]Pair{},
				42, -1,
			},
		}

		for _, test := range tests {
			t.Run(test.Name, func(t *testing.T) {
				got := []Pair{}
				err := l.Range(test.Start, test.Stop, func(i int64, value []byte, quit *bool) {
					got = append(got, Pair{i, value})
				})
				assert.NoError(err)
				assert.Equal(test.Want, got)
			})
		}
	})
}
