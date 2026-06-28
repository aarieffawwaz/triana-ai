package main

import (
	"log"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"github.com/BeeCodingAI/triana-api/config"
	"github.com/BeeCodingAI/triana-api/router"
)

func main() {
	// load .env file
	if _, err := os.Stat(".env"); err == nil {
		err = godotenv.Load()
		if err != nil {
			log.Fatal("Error loading .env file")
		}
	} else if os.IsNotExist(err) {
		log.Println(".env file not found, using environment variables from Docker")
	} else {
		log.Fatal("Error checking .env file:", err)
	}

	// Connect to the database
	config.ConnectDatabase()

	r := router.SetupRouter()

	r.Run(":8080") // listen and serve on
}
