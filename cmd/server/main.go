package main

import (
	"log"

	"github.com/great-magician-01/any-blog/internal/app"
)

func main() {
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
