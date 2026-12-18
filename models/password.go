package models

import (
	"crypto/rand"
	"crypto/subtle"
	"net/http"
	"slices"

	"github.com/metadata-driven/mdd"
	"golang.org/x/crypto/argon2"
)

const (
	saltSize = 16
	hashSize = 32
)

func passwordHash(password string, salt []byte) []byte {
	return argon2.IDKey([]byte(password), salt, 3, 64*1024, 4, hashSize)
}

// SetPassword stores a random salt followed by the Argon2id hash.
func (u *User) SetPassword(password string) *User {
	if password == "" {
		panic(mdd.NewHTTPError(http.StatusUnprocessableEntity, "Password cannot be empty."))
	}
	salt := make([]byte, saltSize)
	rand.Read(salt)
	u.Object.Set("password", append(salt, passwordHash(password, salt)...))
	return u
}

// CheckPassword returns false for accounts without a password.
func (u *User) CheckPassword(password string) bool {
	stored := u.Password()
	if len(stored) != saltSize+hashSize || password == "" {
		return false
	}
	hash := passwordHash(password, stored[:saltSize])
	return subtle.ConstantTimeCompare(hash, stored[saltSize:]) == 1
}

// Attrs excludes the password hash from editor forms.
func (u *User) Attrs() []*mdd.Attribute {
	return slices.DeleteFunc(u.Object.Attrs(), func(attr *mdd.Attribute) bool {
		return attr.Meta() == Models.User.Password
	})
}

// Set blocks direct password writes, including editor API submissions.
func (u *User) Set(name string, value any) {
	if name == "password" {
		panic(mdd.NewHTTPError(http.StatusForbidden, "Passwords can only be changed in Go."))
	}
	u.Object.Set(name, value)
}
