package cat

import (
	"errors"
	"fmt"
)

var ErrGone = errors.New("gone")

func Prefix(err error, p string) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", p, err)
}
