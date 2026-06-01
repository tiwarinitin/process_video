package main

import (
	"log"
	"os"

	"upload_s3.com/internal/db"

	"github.com/joho/godotenv"
)

func main() {
	log.Println("Hello World...")

	err := godotenv.Load()
	dsn := os.Getenv("DSN")

	if err != nil {
		log.Fatal("Error loading .env file")
	}

	conn, err := db.InitDB(dsn)

	if err != nil {
		log.Fatalf("Error connecting to database: %v\n", err)
	}

	defer conn.Close()

	log.Println("Successfully connected to the database.")
}
