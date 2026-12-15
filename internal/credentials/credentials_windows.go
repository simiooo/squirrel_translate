//go:build windows

package credentials

import (
	"errors"
	"fmt"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// ErrNotFound reports that no secret is stored for a provider.
var ErrNotFound = errors.New("credential not found")

var (
	advapi32        = windows.NewLazySystemDLL("advapi32.dll")
	procCredWriteW  = advapi32.NewProc("CredWriteW")
	procCredReadW   = advapi32.NewProc("CredReadW")
	procCredDeleteW = advapi32.NewProc("CredDeleteW")
	procCredFree    = advapi32.NewProc("CredFree")
)

const (
	credTypeGeneric       = 1
	credPersistEnterprise = 3
	errorNotFound         = syscall.Errno(1168)
)

// credential mirrors CREDENTIALW from wincred.h.
type credential struct {
	Flags              uint32
	Type               uint32
	TargetName         *uint16
	Comment            *uint16
	LastWritten        [2]uint32
	CredentialBlobSize uint32
	CredentialBlob     *byte
	Persist            uint32
	AttributeCount     uint32
	Attributes         uintptr
	TargetAlias        *uint16
	UserName           *uint16
}

func target(account string) (*uint16, error) {
	return windows.UTF16PtrFromString(ServiceName + "/" + account)
}

func credentialError(op string, err error) error {
	if errors.Is(err, errorNotFound) {
		return ErrNotFound
	}
	return fmt.Errorf("credential manager: %s: %w", op, err)
}

func setSecret(account string, value []byte) error {
	name, err := target(account)
	if err != nil {
		return err
	}
	user, err := windows.UTF16PtrFromString(account)
	if err != nil {
		return err
	}
	c := credential{
		Type:               credTypeGeneric,
		TargetName:         name,
		Persist:            credPersistEnterprise,
		UserName:           user,
		CredentialBlobSize: uint32(len(value)),
	}
	if len(value) > 0 {
		c.CredentialBlob = &value[0]
	}
	if r, _, callErr := procCredWriteW.Call(uintptr(unsafe.Pointer(&c)), 0); r == 0 {
		return credentialError("write", callErr)
	}
	return nil
}

func getSecret(account string) ([]byte, error) {
	name, err := target(account)
	if err != nil {
		return nil, err
	}
	var p unsafe.Pointer
	if r, _, callErr := procCredReadW.Call(uintptr(unsafe.Pointer(name)), credTypeGeneric, 0, uintptr(unsafe.Pointer(&p))); r == 0 {
		return nil, credentialError("read", callErr)
	}
	defer procCredFree.Call(uintptr(p))
	c := (*credential)(p)
	if c.CredentialBlobSize == 0 || c.CredentialBlob == nil {
		return []byte{}, nil
	}
	return append([]byte(nil), unsafe.Slice(c.CredentialBlob, c.CredentialBlobSize)...), nil
}

func deleteSecret(account string) error {
	name, err := target(account)
	if err != nil {
		return err
	}
	if r, _, callErr := procCredDeleteW.Call(uintptr(unsafe.Pointer(name)), credTypeGeneric, 0); r == 0 {
		if e := credentialError("delete", callErr); !errors.Is(e, ErrNotFound) {
			return e
		}
	}
	return nil
}
