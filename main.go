package main

import (
	"broke/internal"
	"log"
)

const port = "8080"

func main() {
	server := internal.HttpServer()

	if err := server.Start(":" + port); err != nil {
		log.Fatal(err)
	}
}
