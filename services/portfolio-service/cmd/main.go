package main

import (
	"log"

	"github.com/ashutoshkumar/crypto-app/services/portfolio-service/internal/app"
)

func main() {
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
