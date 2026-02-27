package metadata

import (
	"os"

	"github.com/glycerine/bitcask/v2/internal"
)

type MetaData struct {
	IndexUpToDate    bool  `json:"index_up_to_date"`
	ReclaimableSpace int64 `json:"reclaimable_space"`
}

// Save the metadata to a file at the given path with the given mode.
//
// If mode is zero, the default file mode (0600) is used.
func (m *MetaData) Save(path string, mode os.FileMode) error {
	// Ensure mode is non-zero
	if mode == 0 {
		mode = 0600
	}
	return internal.SaveJSONToFile(m, path, mode)
}

func Load(path string) (*MetaData, error) {
	var m MetaData
	err := internal.LoadFromJSONFile(path, &m)
	return &m, err
}
