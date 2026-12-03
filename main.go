package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

type WalletHandler struct {
	store *AssetStore
}

func main() {

	dbUrl := os.Getenv("DATABASE_URL")

	if dbUrl == "" {
		log.Fatal("DATABASE_URL env variable not set")
	}

	dbConnect, err := openConnectionDB(dbUrl)
	if err != nil {
		log.Fatal(err)
	}

	walletHandler := &WalletHandler{&AssetStore{dbConnect}}

	defer func() {
		_ = dbConnect.Close()
	}()

	router := gin.Default()

	router.GET("/api/wallet", walletHandler.GetWallet)

	if err := router.Run("localhost:8080"); err != nil {
		log.Fatal(err)
	}
}

func (h *WalletHandler) GetWallet(c *gin.Context) {
	assets, err := ListAssets(h.store)
	if err != nil {
		log.Printf("Error reading wallet: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Error with wallet",
		})
		return
	}

	c.JSON(http.StatusOK, assets)
}
