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
Go modules and creates `starter.json` in the working directory. Avatars go in
`uploads/`. Git ignores both paths. No database server is required.

> The editor listens on the loopback interface and has no sign-in screen.
> Keep it local. User passwords are for your application and do not restrict
> access to the editor.

## How it works

| Model | Fields |
| --- | --- |
| `User` | `login`, `password_hash`, `name`, `created`, `type`, `active`, `ava`, `bio`, `language`, `country`, `address` |
| `Country` | `code`, `title`, `icon` |

[models/app_init.go](models/app_init.go) contains the startup code and data
for 249 countries and territories. It fills the list only when empty.
You can delete this file after the first successful run. Existing countries
stay in the database and new databases will start with an empty list.

New users are active and have type `user` by default. MDD fills `created`
on the first write. The `admin` enum value is available as
`models.Enums.User.Type.Admin`. Your application decides what each type can do.

The `language` enum defaults to 🇬🇧 English. The editor also offers
🇷🇺 Русский, 🇨🇳 中文, 🇯🇵 日本語, 🇪🇸 Español, 🇫🇷 Français and 🇩🇪 Deutsch.
To select Japanese in Go, call `user.SetLanguage(models.Enums.User.Language.Ja)`.

## Create a profile from Go

To add a sample user on startup, insert this transaction in [main.go](main.go)
before the editor starts. The example uses the default country list and
preserves any changes you make to the profile on later runs.

```go
if err := app.Execute(nil, func(ctx *models.Context) {
    alice := ctx.Users().FindOrAddBy("login", "alice")
    if alice.IsNew() {
        uk := ctx.Countries().Filter("code", "GB").MustFind()
        alice.SetName("Alice").SetCountry(uk).SetAddress("London")
        alice.SetBio("I collect old maps.\nI live in London.")
    }
}); err != nil {
    return err
}
```

## Manage passwords from Go

Profiles start without a password. The editor hides the hash and rejects
password changes through its API. To set or change a password, pass it to
`SetPassword` inside a write transaction. For example, add this function to
[main.go](main.go) and call it for an existing login.

```go
func setPassword(app *models.App, login, password string) error {
    return app.Execute(nil, func(ctx *models.Context) {
        user := ctx.Users().Filter("login", login).MustFind()
        user.SetPassword(password)
    })
}
```

Use `user.CheckPassword(candidate)` inside a transaction to verify a password.
It returns `false` if the user has no password. [SetPassword](models/user.go)
rejects empty passwords, generates a fresh 16-byte salt and stores it with
the 32-byte Argon2id hash in `password_hash`. Pass the password directly to
`SetPassword` and `CheckPassword`. Both methods handle hashing internally.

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
