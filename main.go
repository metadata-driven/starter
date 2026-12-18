package main

import (
	"fmt"
	"log"

	"github.com/metadata-driven/starter/models"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	app, err := models.NewApp()
	if err != nil {
		return err
	}
	defer app.Close()

	if err := app.Execute(nil, models.InitCountries); err != nil {
		return err
	}

	return app.ExecuteReadOnly(nil, func(ctx *models.Context) {
		users, countries := ctx.Users(), ctx.Countries()
		fmt.Println(models.Meta.Title())
		fmt.Printf("  %-10s %3d\n", users.Model().SetTitle(), users.Count())
		fmt.Printf("  %-10s %3d\n", countries.Model().SetTitle(), countries.Count())
	})
}
