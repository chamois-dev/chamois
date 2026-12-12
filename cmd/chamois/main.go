package main

import (
	"log"

	"github.com/chamois-dev/chamois/internal/app"
	_ "modernc.org/sqlite"
)

func main() {
	app, err := app.New()
	if err != nil {
		log.Fatal(err)
	}

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
