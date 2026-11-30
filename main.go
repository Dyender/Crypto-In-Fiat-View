package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {

	dbUrl := os.Getenv("DATABASE_URL")

	if dbUrl == "" {
		log.Fatal("DATABASE_URL env variable not set")
	}

	dbConnect, err := openConnectionDB(dbUrl)
	if err != nil {
		log.Fatal(err)
	}

	defer func() {
		_ = dbConnect.Close()
	}()

	router := gin.Default()

	router.GET("/api/wallet", GetWallet)

	if err := router.Run("localhost:8080"); err != nil {
		log.Fatal(err)
	}
}

func GetWallet(c *gin.Context) {
	c.JSON(http.StatusOK, []string{"Test Wallet"})
}
