package main

import (
	"log"

	"github.com/infradigitaledukasi/ms_maja/app"
	"github.com/joho/godotenv"
)

func init() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}
}

func main() {
	app.StartServer()
}
