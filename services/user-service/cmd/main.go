package main

import (
	"log"

	"github.com/ashutoshkumar/crypto-app/services/user-service/internal/app"
)

func main() {
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
