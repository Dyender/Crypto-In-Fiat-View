package main

import (
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

type WalletHandler struct {
	store *AssetStore
}

func main() {

	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	dbUrl := os.Getenv("DATABASE_URL")

	if dbUrl == "" {
		log.Fatal("DATABASE_URL env variable not set")
	}

	dbConnect, err := openConnectionDB(dbUrl)
	if err != nil {
		log.Fatal(err)
	}

	walletHandler := &WalletHandler{NewAssetStore(dbConnect)}

	defer func() {
		_ = dbConnect.Close()
	}()

	router := gin.Default()

	router.GET("/api/wallet", walletHandler.GetWallet)
	router.POST("/api/wallet", walletHandler.CreateAsset)
	router.PUT("/api/wallet", walletHandler.UpdateAsset)
	router.DELETE("/api/wallet", walletHandler.DeleteAsset)
	router.GET("/api/wallet/usd", walletHandler.GetUSDBalance)
	router.GET("/api/wallet/bybit", getBybitWallet)

	if err := router.Run("localhost:8080"); err != nil {
		log.Fatal(err)
	}
}

func (h *WalletHandler) GetWallet(c *gin.Context) {
	assets, err := h.store.ListAssets()
	if err != nil {
		log.Printf("Error reading wallet: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Error with wallet",
		})
		return
	}

	c.JSON(http.StatusOK, assets)
}

func (h *WalletHandler) CreateAsset(c *gin.Context) {
	var newAsset CUAsset
	if err := c.ShouldBindJSON(&newAsset); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad body format"})
		return
	}

	if err := h.store.CreateAsset(&newAsset); err != nil {
		if err.Error() == "ticker does not exist" {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, newAsset)

}

func (h *WalletHandler) UpdateAsset(c *gin.Context) {
	var updateAsset CUAsset
	if err := c.ShouldBindJSON(&updateAsset); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad body format"})
		return
	}
	if err := h.store.UpdateAsset(&updateAsset); err != nil {
		if err.Error() == "ticker does not exist" {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, updateAsset)
}

func (h *WalletHandler) DeleteAsset(c *gin.Context) {
	var deleteAsset CUAsset
	if err := c.ShouldBindJSON(&deleteAsset); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad body format"})
		return
	}
	if err := h.store.DeleteAsset(&deleteAsset); err != nil {
		if err.Error() == "ticker not found" {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusNoContent, deleteAsset)
}

func (h *WalletHandler) GetUSDBalance(c *gin.Context) {
	assets, err := h.store.ListAssets()
	if err != nil {
		log.Printf("Error reading wallet: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Error with wallet",
		})
		return
	}

	tickers := []string{}
	for _, asset := range assets {
		asset.Ticker = strings.ToLower(asset.Ticker)
		tickers = append(tickers, asset.Ticker)
	}

	rates, err := getCryptoRates(
		c.Request.Context(),
		os.Getenv("COINGECKO_API_KEY"),
		tickers,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	convertRates, err := getUSDRates(c.Request.Context())

	rubRates, ok := convertRates["RUB"]

	if err != nil || !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "USD/RUB rate is unavailable"})
		return
	}

	items := make([]gin.H, 0, len(assets))

	var totalUSD float64

	var totalRUB float64

	for _, asset := range assets {
		price := rates[strings.ToLower(asset.Ticker)].USD

		if price == nil {
			c.JSON(http.StatusBadGateway, gin.H{
				"error":  "USD price is unavailable",
				"ticker": asset.Ticker,
			})
			return
		}

		valueUSD := asset.Amount * *price

		valueRUB := valueUSD * rubRates

		totalUSD += valueUSD

		totalRUB += valueRUB

		items = append(items, gin.H{
			"ticker": asset.Ticker,
			"amount": asset.Amount,
			"usd":    valueUSD,
			"rub":    valueRUB,
		})

	}

	c.JSON(http.StatusOK, gin.H{
		"assets":             items,
		"number_of_position": len(assets),
		"total_usd":          totalUSD,
		"total_rub":          totalRUB,
	})
}
