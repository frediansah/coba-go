package main

import (
	"fmt"
	"log"
)

func main() {
	// Inisialisasi variable
	message := "Hello World"
	version := "1.0.0"
	author := "Developer"

	// Logging variable
	log.Printf("Application started")
	log.Printf("Version: %s", version)
	log.Printf("Author: %s", author)
	log.Printf("Message: %s", message)

	// Output ke console
	fmt.Println(message)

	// Logging akhir
	log.Printf("Application finished successfully")
}
