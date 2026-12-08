package credentials

import "errors"

const service = "com.chatquay.desktop.go"

var ErrNotFound = errors.New("credential not found")

type Store interface {
	Get(account string) (string, error)
	Set(account, secret string) error
	Delete(account string) error
}
