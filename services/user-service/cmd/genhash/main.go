// Command genhash prints a bcrypt hash for SEED_DEV_PASSWORD (local dev only).
package main

import (
	"fmt"
	"os"

	"golang.org/x/crypto/bcrypt"
)

func main() {
	p := os.Getenv("SEED_DEV_PASSWORD")
	if p == "" {
		p = "DevSeed123!"
	}
	h, err := bcrypt.GenerateFromPassword([]byte(p), bcrypt.DefaultCost)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(string(h))
}
