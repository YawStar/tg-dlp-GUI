// Package securestore stores application secrets in the operating system's
// credential vault. It deliberately has no plaintext-file fallback.
package securestore

import (
	"errors"

	"github.com/zalando/go-keyring"
)

const service = "YawStar tg-dlp-GUI"

var ErrNotFound = keyring.ErrNotFound

func Set(name, value string) error {
	return keyring.Set(service, name, value)
}

func Get(name string) (string, error) {
	return keyring.Get(service, name)
}

func Delete(name string) error {
	err := keyring.Delete(service, name)
	if errors.Is(err, keyring.ErrNotFound) {
		return nil
	}
	return err
}
