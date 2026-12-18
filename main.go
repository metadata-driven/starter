package main

import (
	"log"

	"github.com/metadata-driven/editor"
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

	if initializer, ok := any(app).(interface{ Init() error }); ok {
		if err := initializer.Init(); err != nil {
			return err
		}
	}

	const addr = "127.0.0.1:8080"
	log.Print("Open http://" + addr)
	return editor.ListenAndServe(app, addr)
}
