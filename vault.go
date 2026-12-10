package main

import (
	"errors"

	"github.com/xmhrnx/giode/v2/system/securestore"
)

// systemVault keeps account tokens in the platform's credential store:
// the Keychain, Credential Manager (DPAPI) or the Secret Service.
type systemVault struct{}

func (systemVault) Get(name string) ([]byte, error) {
	b, err := securestore.Get(name)
	if errors.Is(err, securestore.ErrNotFound) {
		return nil, nil
	}
	return b, err
}
func (systemVault) Set(name string, value []byte) error { return securestore.Set(name, value) }
func (systemVault) Delete(name string) error            { return securestore.Delete(name) }
