package cat_test

import (
	"errors"
	"testing"
	"example.com/errstr/internal/cat"
)

func TestPrefixIs(t *testing.T) {
	err := cat.Prefix(cat.ErrGone, "x")
	if !errors.Is(err, cat.ErrGone) {
		t.Fatal(err)
	}
}
