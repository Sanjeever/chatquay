package credentials

import (
	"fmt"
	"unsafe"

	"github.com/ebitengine/purego"
)

const (
	keychainNotFound = -25300
	keychainExists   = -25299
)

type keychain struct {
	add     func(uintptr, uint32, string, uint32, string, uint32, string, *uintptr) int32
	find    func(uintptr, uint32, string, uint32, string, *uint32, *unsafe.Pointer, *uintptr) int32
	modify  func(uintptr, uintptr, uint32, string) int32
	remove  func(uintptr) int32
	free    func(uintptr, unsafe.Pointer) int32
	release func(uintptr)
}

func Open() (Store, error) {
	security, err := purego.Dlopen("/System/Library/Frameworks/Security.framework/Security", purego.RTLD_NOW|purego.RTLD_LOCAL)
	if err != nil {
		return nil, err
	}
	cf, err := purego.Dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", purego.RTLD_NOW|purego.RTLD_LOCAL)
	if err != nil {
		return nil, err
	}
	k := &keychain{}
	purego.RegisterLibFunc(&k.add, security, "SecKeychainAddGenericPassword")
	purego.RegisterLibFunc(&k.find, security, "SecKeychainFindGenericPassword")
	purego.RegisterLibFunc(&k.modify, security, "SecKeychainItemModifyAttributesAndData")
	purego.RegisterLibFunc(&k.remove, security, "SecKeychainItemDelete")
	purego.RegisterLibFunc(&k.free, security, "SecKeychainItemFreeContent")
	purego.RegisterLibFunc(&k.release, cf, "CFRelease")
	return k, nil
}

func keychainError(status int32) error {
	switch status {
	case 0:
		return nil
	case keychainNotFound:
		return ErrNotFound
	default:
		return fmt.Errorf("Keychain error (%d)", status)
	}
}

func (k *keychain) Get(account string) (string, error) {
	var size uint32
	var data unsafe.Pointer
	status := k.find(0, uint32(len(service)), service, uint32(len(account)), account, &size, &data, nil)
	if status != 0 {
		return "", keychainError(status)
	}
	defer k.free(0, data)
	return string(unsafe.Slice((*byte)(data), size)), nil
}

func (k *keychain) Set(account, secret string) error {
	status := k.add(0, uint32(len(service)), service, uint32(len(account)), account, uint32(len(secret)), secret, nil)
	if status != keychainExists {
		return keychainError(status)
	}
	var item uintptr
	status = k.find(0, uint32(len(service)), service, uint32(len(account)), account, nil, nil, &item)
	if status != 0 {
		return keychainError(status)
	}
	defer k.release(item)
	return keychainError(k.modify(item, 0, uint32(len(secret)), secret))
}

func (k *keychain) Delete(account string) error {
	var item uintptr
	status := k.find(0, uint32(len(service)), service, uint32(len(account)), account, nil, nil, &item)
	if status != 0 {
		return keychainError(status)
	}
	defer k.release(item)
	return keychainError(k.remove(item))
}
