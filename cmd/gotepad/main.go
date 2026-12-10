package main

import (
	"log"

	"github.com/nnivxix/gotepad/internal/app"
)

func main() {
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
