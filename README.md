# MDD Starter

A small Go app for editing **users** and **countries** in your browser.
One [metadata file](models/meta.yaml) defines the models for both the
[web editor](https://github.com/metadata-driven/editor) and the
[generated Go API](https://github.com/metadata-driven/mdd).

[Use this template](https://github.com/metadata-driven/starter/generate) ·
[Download ZIP](https://github.com/metadata-driven/starter/archive/refs/heads/main.zip)

## Run it

With **Go 1.26 or newer**, open the project directory and run

```sh
go run .
```

Open [127.0.0.1:8080](http://127.0.0.1:8080). Choose **Users → Add**, enter
a login, write a short bio and choose a language and country. Save the profile,
then open **Countries** to edit a country name or flag.

The generated models and editor assets are included. The first run downloads
Go modules and creates `mdd-db.json` in the working directory. Avatars go in
`uploads/`. Git ignores both paths. No database server is required.

> By default, the editor listens on the loopback interface without authentication.
> Keep it local. User passwords are for your application and do not restrict
> access to the editor.

## How it works

| Model | Fields |
| --- | --- |
| `User` | `login`, `name`, `created`, `type`, `password_hash`, `active`, `language`, `country`, `address`, `bio`, `ava` |
| `Country` | `code`, `title`, `icon` |

[models/app_init.go](models/app_init.go) contains the startup code and data
for 249 countries and territories. It fills the list only when empty.
After the first successful run, you can delete this file and remove
`check(app.Init())` from [main.go](main.go). Existing countries stay in the
database and new databases will start with an empty list.

New users are inactive and have type `user` by default. MDD fills `created`
on the first write. The `admin` enum value is available as
`models.Enums.User.Type.Admin`. Your application decides what each type can do.

The `language` enum defaults to 🇬🇧 English (`EN`). The editor also offers
🇷🇺 Русский (`RU`), 🇨🇳 中文 (`ZH`), 🇯🇵 日本語 (`JA`), 🇪🇸 Español (`ES`),
🇫🇷 Français (`FR`) and 🇩🇪 Deutsch (`DE`).
To select Japanese in Go, call `user.SetLanguage(models.Enums.User.Language.JA)`.

## Create a profile from Go

To add a sample user on startup, insert this transaction in [main.go](main.go)
before the editor starts. The example uses the default country list and
preserves any changes you make to the profile on later runs.

```go
check(app.Execute(nil, func(ctx *models.Context) {
    alice := ctx.Users().FindOrAddBy("login", "alice")
    if alice.IsNew() {
        uk := ctx.Countries().Filter("code", "GB").MustFind()
        alice.SetName("Alice").SetCountry(uk).SetAddress("London")
        alice.SetBio("I collect old maps.\nI live in London.")
    }
}))
```

## Manage passwords from Go

Call `ctx.RegisterUser(login, password)` inside a write transaction to create
a profile with a password. To change it later, call `user.SetPassword(password)`.

[UserByLogin](models/user.go) returns `nil` when no profile matches. You can
check a password in a read-only transaction.

```go
func checkPassword(app *models.App, login, password string) (bool, error) {
    var valid bool
    err := app.ExecuteReadOnly(nil, func(ctx *models.Context) {
        user := ctx.UserByLogin(login)
        valid = user != nil && user.CheckPassword(password)
    })
    return valid, err
}
```

The example derives the salt from the user UID and stores the 32-byte
Argon2id hash in `password_hash`. The editor has direct access to this
binary field. Use `SetPassword` in Go to hash a new password before storing it.

## Make it yours

1. Replace `github.com/metadata-driven/starter` with your module path in
   [go.mod](go.mod) and the import in [main.go](main.go).
2. Change the application name, title and models in
   [models/meta.yaml](models/meta.yaml).
3. Regenerate the Go API and run the project.

```sh
go generate ./models
go run .
```

[generate.go](models/generate.go) runs the generator from the MDD version
pinned in `go.mod`. It updates declarations marked `// mdd:generated`.
Keep each model’s methods in its own file, such as [models/user.go](models/user.go).

[Metadata specification](https://github.com/metadata-driven/spec/blob/main/specification.md) ·
[Go runtime guide](https://github.com/metadata-driven/mdd/blob/main/docs/runtime.md) ·
[MIT License](LICENSE)
