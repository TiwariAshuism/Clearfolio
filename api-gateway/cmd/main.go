package main

import (
	"log"

	"github.com/ashutoshkumar/crypto-app/api-gateway/internal/app"
)

func main() {
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
