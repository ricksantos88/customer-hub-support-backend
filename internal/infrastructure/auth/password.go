// Package auth provides password hashing and JWT issuing/verification for the
// identity feature (spec 02, AGENTS.md §6).
package auth

import "golang.org/x/crypto/bcrypt"

// bcryptCost is the work factor; spec 02 requires cost >= 12.
const bcryptCost = 12

// Hasher hashes and verifies passwords with bcrypt. The plaintext password is
// never stored, logged or compared outside this type (AGENTS.md §6).
type Hasher struct{}

// NewHasher returns a bcrypt-backed password hasher.
func NewHasher() *Hasher { return &Hasher{} }

// Hash returns the bcrypt hash of the plaintext password.
func (Hasher) Hash(plain string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(plain), bcryptCost)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// Verify reports whether plain matches the stored hash (constant-time compare).
func (Hasher) Verify(hash, plain string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain)) == nil
}
