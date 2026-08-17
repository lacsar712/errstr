package cat

import "errors"

var ErrGone = errors.New("gone")

func Prefix(err error, p string) error {
	if err == nil {
		return nil
	}
	return errors.New(p + ": " + err.Error())
}
