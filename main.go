package main

import (
	"log"

	"github.com/metadata-driven/editor"
	"github.com/metadata-driven/starter/models"
)

func main() {

	app, err := models.NewApp()
	check(err)
	defer app.Close()

	check(app.Init())

	// web editor
	const addr = "127.0.0.1:8080"
	log.Print("Open http://" + addr)
	check(editor.ListenAndServe(app, addr))
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
