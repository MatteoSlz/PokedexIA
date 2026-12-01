package main

import (
	"log"
	"pokedex/routes"
)

func main() {
	if err := routes.Routeur(); err != nil {
		log.Fatal(err)
	}
}
