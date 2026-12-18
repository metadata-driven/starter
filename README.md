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
| `User` | `login`, `password`, `name`, `created`, `type`, `active`, `ava`, `bio`, `language`, `country`, `address` |
| `Country` | `code`, `title`, `icon` |

[main.go](main.go) opens the app, initializes the countries and starts the
editor. [InitCountries](models/app_init.go) loads
[249 countries and territories](models/countries.go) only when the list is
empty. To start with an empty list, remove the call to `models.InitCountries`.

New users are active and have type `user` by default. MDD fills `created`
on the first write. The `admin` enum value is available as
`models.Enums.User.Type.Admin`. Your application decides what each type can do.

The `language` enum stores the user's preferred language. New profiles default
to English (`en`). To select Russian (`ru`) in Go, call
`user.SetLanguage(models.Enums.User.Language.Ru)`.

## Create a profile from Go

To add a sample user on startup, insert this transaction in [main.go](main.go)
after country initialization and before the editor starts. Later runs keep
any changes you made in the editor.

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
It returns `false` if the user has no password. [SetPassword](models/password.go)
rejects empty passwords and stores a 16-byte random salt followed by a 32-byte
Argon2id hash in the binary `password` field.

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
Keep your own methods in the `models` package alongside the generated code.

[Metadata specification](https://github.com/metadata-driven/spec/blob/main/specification.md) ·
[Go runtime guide](https://github.com/metadata-driven/mdd/blob/main/docs/runtime.md) ·
[MIT License](LICENSE)
