# MDD Starter

A Go project template with two models, **User** and **Country**. Edit
[models/meta.yaml](models/meta.yaml) to define your data and generate the
typed Go API with [MDD](https://github.com/metadata-driven/mdd).

[Use this template](https://github.com/metadata-driven/starter/generate) ·
[Download ZIP](https://github.com/metadata-driven/starter/archive/refs/heads/main.zip)

## Run it

With **Go 1.24 or newer**, open the project directory and run

```sh
go run .
```

```text
MDD Starter
  Users        0
  Countries  249
```

The generated Go files are included. The first run downloads Go modules
and creates `starter.json` in your working directory. Avatars are stored under
`uploads/`. Both paths are ignored by Git. No database server is required.

## How it works

| Model | Fields |
| --- | --- |
| `User` | `login`, `name`, `created`, `type`, `active`, `ava`, `country`, `address` |
| `Country` | `code`, `title`, `icon` |

[main.go](main.go) opens the app, initializes the countries and prints the
record counts. [InitCountries](models/app_init.go) loads the
[country and territory list](models/countries.go) only when the set is empty.
The records are editable. Look them up by their unique two-letter code.
To start with an empty list, remove the call to `models.InitCountries`.

New users are active and have type `user` by default. MDD fills `created`
on the first write. The `admin` enum value is available as
`models.Enums.User.Type.Admin`. Your application decides what each type can do.

## Add your first user

In `main.go`, insert this transaction after country initialization and before
the read-only summary.

```go
if err := app.Execute(nil, func(ctx *models.Context) {
    alice := ctx.Users().FindOrAddBy("login", "alice")
    if alice.IsNew() {
        uk := ctx.Countries().Filter("code", "GB").MustFind()
        alice.SetName("Alice").SetCountry(uk).SetAddress("London")
    }
}); err != nil {
    return err
}
```

Run `go run .` again. The unique login identifies the same user on subsequent
runs. Inside a transaction, `alice.Country().Title()` returns `United Kingdom`.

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
