package main

import (
	"fmt"
	"kazuki/web-public-api/config"
	"kazuki/web-public-api/routes"
	"log"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("Info: file .env tidak ditemukan, menggunakan ip dan port default.")
	}

	config.ConnectDatabase()
	
	router := routes.SetupRouter()

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	host := os.Getenv("APP_HOST")
	if host == "" {
		host = "localhost"
	}

	address := fmt.Sprintf("%s:%s", host, port)
	fmt.Printf("Server berhasil berjalan di http://%s\n", address)

	router.Run(address)
}