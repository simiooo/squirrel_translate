//go:build !windows

package credentials

import "errors"

var ErrNotFound = errors.New("credential not found")

func setSecret(string, []byte) error { return errors.ErrUnsupported }

func getSecret(string) ([]byte, error) { return nil, errors.ErrUnsupported }

func deleteSecret(string) error { return errors.ErrUnsupported }
