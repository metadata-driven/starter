package models

import (
	"bytes"
	"crypto/sha256"
	"net/http"
	"time"

	"github.com/metadata-driven/mdd"
	"golang.org/x/crypto/argon2"
)

type User struct{ mdd.Object } // mdd:generated

var _ = mdd.RegisterModel[User](Meta, "user") // mdd:generated

func (ctx *Context) Users() *mdd.Set[User] { return mdd.NewSet[User](ctx) } // mdd:generated

func (u *User) Context() *Context      { return mdd.Ctx[Context](u) }                   // mdd:generated
func (u *User) ID() int64              { return mdd.ID(u) }                             // mdd:generated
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

func (ctx *Context) RegisterUser(login, password string) *User {
	require(login != "", http.StatusUnprocessableEntity, "Login cannot be empty.")
	return ctx.Users().Add().
		SetLogin(login).
		SetPassword(password)
}

func (ctx *Context) UserByLogin(login string) *User {
	return ctx.Users().FindBy(Models.User.Login.Name(), login)
}

// SetPassword stores the Argon2id hash using a salt derived from the user UID.
func (u *User) SetPassword(password string) *User {
	require(password != "", http.StatusUnprocessableEntity, "Password cannot be empty.")
	return u.SetPasswordHash(u.passwordHash(password))
}

// CheckPassword returns false for accounts without a password.
func (u *User) CheckPassword(password string) bool {
	hash := u.passwordHash(password)
	return bytes.Equal(u.PasswordHash(), hash)
}

func (u *User) passwordHash(password string) []byte {
	salt := sha256.Sum256([]byte(u.UID()))
	return argon2.IDKey([]byte(password), salt[:], 3, 64*1024, 4, 32)
}

func require(ok bool, code int, err string) {
	if !ok {
		panic(mdd.NewHTTPError(code, err))
	}
}
