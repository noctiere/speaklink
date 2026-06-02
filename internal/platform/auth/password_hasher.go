package platform_auth

import (
	"github.com/alexedwards/argon2id"
)

// PasswordHasher defines the contract for secure credential management.
type PasswordHasher interface {
	Hash(password string) (string, error)
	Compare(password, encodedHash string) (bool, error)
}

// argon2idHasher is the concrete implementation using the alexedwards/argon2id library.
type argon2idHasher struct {
	params *argon2id.Params
}

// NewArgon2idHasher returns a hasher configured with OWASP-recommended settings.
func NewArgon2idHasher() PasswordHasher {
	return &argon2idHasher{
		params: &argon2id.Params{
			Memory:      64 * 1024,
			Iterations:  3,
			Parallelism: 2,
			SaltLength:  16,
			KeyLength:   32,
		},
	}
}

// Hash generates a secure hash of the given password using Argon2id.
func (h *argon2idHasher) Hash(password string) (string, error) {
	return argon2id.CreateHash(password, h.params)
}

// Compare checks if the provided password matches the encoded hash.
func (h *argon2idHasher) Compare(password, encodedHash string) (bool, error) {
	return argon2id.ComparePasswordAndHash(password, encodedHash)
}
