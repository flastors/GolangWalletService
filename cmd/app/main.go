package main

import (
	"WalletService/internal/app"
	"log"
)

func main() {
	c := app.NewContext()
	if err := c.Run(); err != nil {
		log.Fatal(err)
	}
}
