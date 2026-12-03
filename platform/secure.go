package platform

import "errors"

// ErrSecureNotFound is returned by SecureStorage.Get when the key is absent.
var ErrSecureNotFound = errors.New("platform: secure key not found")

// SecureStorage stores small secrets — tokens, passwords, keys — encrypted at
// rest by the platform (Android Keystore / iOS Keychain). It is not a general
// database: values should be small, and losing them on uninstall is expected.
type SecureStorage interface {
	Get(key string) ([]byte, error)
	Set(key string, value []byte) error
	Delete(key string) error
}
