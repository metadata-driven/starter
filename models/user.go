package models

import (
	"crypto/rand"
	"crypto/subtle"
	"net/http"
	"slices"
	"time"

	"github.com/metadata-driven/mdd"
	"golang.org/x/crypto/argon2"
)

type User struct{ mdd.Object } // mdd:generated

var _ = mdd.RegisterModel[User](Meta, "user") // mdd:generated

func (ctx *Context) Users() *mdd.Set[User] { return mdd.NewSet[User](ctx) } // mdd:generated

func (u *User) Context() *Context      { return mdd.Ctx[Context](u) }                   // mdd:generated
func (u *User) ID() uint64             { return mdd.ID(u) }                             // mdd:generated
func (u *User) Login() string          { return mdd.Attr[string](u, "login") }          // mdd:generated
func (u *User) PasswordHash() []byte   { return mdd.Attr[[]byte](u, "password_hash") }  // mdd:generated
func (u *User) Name() string           { return mdd.Attr[string](u, "name") }           // mdd:generated
func (u *User) Created() time.Time     { return mdd.Attr[time.Time](u, "created") }     // mdd:generated
func (u *User) Type() mdd.EnumItem     { return mdd.Attr[mdd.EnumItem](u, "type") }     // mdd:generated
func (u *User) Active() bool           { return mdd.Attr[bool](u, "active") }           // mdd:generated
func (u *User) Ava() mdd.File          { return mdd.Attr[mdd.File](u, "ava") }          // mdd:generated
func (u *User) Bio() string            { return mdd.Attr[string](u, "bio") }            // mdd:generated
func (u *User) Language() mdd.EnumItem { return mdd.Attr[mdd.EnumItem](u, "language") } // mdd:generated
func (u *User) Country() *Country      { return mdd.Attr[*Country](u, "country") }      // mdd:generated
func (u *User) Address() string        { return mdd.Attr[string](u, "address") }        // mdd:generated

func (u *User) SetLogin(v string) *User          { return mdd.SetAttr(u, "login", v) }         // mdd:generated
func (u *User) SetPasswordHash(v []byte) *User   { return mdd.SetAttr(u, "password_hash", v) } // mdd:generated
func (u *User) SetName(v string) *User           { return mdd.SetAttr(u, "name", v) }          // mdd:generated
func (u *User) SetCreated(v time.Time) *User     { return mdd.SetAttr(u, "created", v) }       // mdd:generated
func (u *User) SetType(v mdd.EnumItem) *User     { return mdd.SetAttr(u, "type", v) }          // mdd:generated
func (u *User) SetActive(v bool) *User           { return mdd.SetAttr(u, "active", v) }        // mdd:generated
func (u *User) SetAva(v any) *User               { return mdd.SetAttr(u, "ava", v) }           // mdd:generated
func (u *User) SetBio(v string) *User            { return mdd.SetAttr(u, "bio", v) }           // mdd:generated
func (u *User) SetLanguage(v mdd.EnumItem) *User { return mdd.SetAttr(u, "language", v) }      // mdd:generated
func (u *User) SetCountry(v *Country) *User      { return mdd.SetAttr(u, "country", v) }       // mdd:generated
func (u *User) SetAddress(v string) *User        { return mdd.SetAttr(u, "address", v) }       // mdd:generated

// Uncomment any model lifecycle hooks you want to implement.
// func (u *User) OnNew() {}
// func (u *User) OnDelete() {}
// func (u *User) OnCommit() {}
// func (u *User) OnAfterCommit() {}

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
	return u.SetPasswordHash(append(salt, passwordHash(password, salt)...))
}

// CheckPassword returns false for accounts without a password.
func (u *User) CheckPassword(password string) bool {
	stored := u.PasswordHash()
	if len(stored) != saltSize+hashSize || password == "" {
		return false
	}
	hash := passwordHash(password, stored[:saltSize])
	return subtle.ConstantTimeCompare(hash, stored[saltSize:]) == 1
}

// Attrs excludes the password hash from editor forms.
func (u *User) Attrs() []*mdd.Attribute {
	return slices.DeleteFunc(u.Object.Attrs(), func(attr *mdd.Attribute) bool {
		return attr.Meta() == Models.User.PasswordHash
	})
}

// Attr blocks direct access to the hash through the editor API.
func (u *User) Attr(name string) *mdd.Attribute {
	if name == Models.User.PasswordHash.Name() {
		panic(mdd.NewHTTPError(http.StatusForbidden, "Passwords can only be changed in Go."))
	}
	return u.Object.Attr(name)
}
