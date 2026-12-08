package credentials

import (
	"errors"

	"github.com/danieljoos/wincred"
	"golang.org/x/sys/windows"
)

type credentialManager struct{}

func Open() (Store, error) { return credentialManager{}, nil }

func (credentialManager) Get(account string) (string, error) {
	item, err := wincred.GetGenericCredential(service + "/" + account)
	if errors.Is(err, windows.ERROR_NOT_FOUND) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}
	return string(item.CredentialBlob), nil
}

func (credentialManager) Set(account, secret string) error {
	item := wincred.NewGenericCredential(service + "/" + account)
	item.Persist = wincred.PersistLocalMachine
	item.CredentialBlob = []byte(secret)
	return item.Write()
}

func (credentialManager) Delete(account string) error {
	err := wincred.NewGenericCredential(service + "/" + account).Delete()
	if errors.Is(err, windows.ERROR_NOT_FOUND) {
		return ErrNotFound
	}
	return err
}
