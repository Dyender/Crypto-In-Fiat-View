package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	router.GET("/api/wallet", GetWallet)

	if err := router.Run("localhost:8080"); err != nil {
		log.Fatal(err)
	}
}

func GetWallet(c *gin.Context) {
	c.JSON(http.StatusOK, []string{"Test Wallet"})
}
