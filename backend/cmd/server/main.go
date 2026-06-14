package main

import (
	"log"

	"github.com/Emilcha21/2watch/internal/app"
)

func main() {
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
