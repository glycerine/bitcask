package bitcask

import (
	"errors"
	"testing"
)

func TestErrBadMetadataIs(t *testing.T) {
	err := &ErrBadMetadata{Err: errors.New("boom")}

	if !errors.Is(err, &ErrBadMetadata{}) {
		t.Fatalf("expected ErrBadMetadata to match itself")
	}

	if errors.Is(err, &ErrBadConfig{}) {
		t.Fatalf("did not expect ErrBadMetadata to match ErrBadConfig")
	}
}
