package main

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

var bybitHTTPClient = &http.Client{
	Timeout: 10 * time.Second,
	CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
		return http.ErrUseLastResponse
	},
}

type bybitCoin struct {
	Coin   string `json:"coin"`
	Equity string `json:"equity"`
}

type bybitCategory struct {
	Category   string      `json:"category"`
	Equity     string      `json:"equity"`
	CoinDetail []bybitCoin `json:"coinDetail"`
}

type bybitAccount struct {
	AccountType       string          `json:"accountType"`
	TotalEquity       string          `json:"totalEquity"`
	ValuationCurrency string          `json:"valuationCurrency"`
	SnapshotTime      string          `json:"snapshotTime"`
	CoinDetail        []bybitCoin     `json:"coinDetail,omitempty"`
	Categories        []bybitCategory `json:"categories,omitempty"`
}

type bybitOverview struct {
	TotalEquity string         `json:"totalEquity"`
	Accounts    []bybitAccount `json:"list"`
}

func getBybitOverview(ctx context.Context, apiKey, apiSecret string) (bybitOverview, error) {
	const endpoint = "https://api.bybit.com/v5/asset/asset-overview"
	const recvWindow = "5000"

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return bybitOverview{}, fmt.Errorf("Error create request Bybit: %w", err)
	}

	timestamp := strconv.FormatInt(time.Now().UnixMilli(), 10)
	payload := timestamp + apiKey + recvWindow + req.URL.RawQuery

	mac := hmac.New(sha256.New, []byte(apiSecret))
	_, _ = mac.Write([]byte(payload))
	signature := hex.EncodeToString(mac.Sum(nil))

	req.Header.Set("X-BAPI-API-KEY", apiKey)
	req.Header.Set("X-BAPI-TIMESTAMP", timestamp)
	req.Header.Set("X-BAPI-RECV-WINDOW", recvWindow)
	req.Header.Set("X-BAPI-SIGN", signature)

	resp, err := bybitHTTPClient.Do(req)
	if err != nil {
		return bybitOverview{}, fmt.Errorf("Response Bybit: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return bybitOverview{}, fmt.Errorf("Bybit return wrong HTTP code status: %d", resp.StatusCode)
	}

	var data struct {
		RetCode *int          `json:"retCode"`
		Result  bybitOverview `json:"result"`
	}

	if err = json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return bybitOverview{}, fmt.Errorf("Reading Bybit response error: %w", err)
	}
	if data.RetCode == nil {
		return bybitOverview{}, fmt.Errorf("No retCode in answer")
	}
	if *data.RetCode != 0 {
		return bybitOverview{}, fmt.Errorf("Bybit: retCode=%d", *data.RetCode)
	}
	if data.Result.Accounts == nil {
		return bybitOverview{}, fmt.Errorf("No accounts in answer")
	}

	return data.Result, nil
}

func getBybitWallet(c *gin.Context) {
	apiKey := os.Getenv("BYBIT_API_KEY")
	apiSecret := os.Getenv("BYBIT_API_SECRET")

	if apiKey == "" || apiSecret == "" {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "missing BYBIT_API_KEY и BYBIT_API_SECRET",
		})
		return
	}

	overview, err := getBybitOverview(c.Request.Context(), apiKey, apiSecret)
	if err != nil {
		log.Printf("Error get balance Bybit: %v", err)
		c.JSON(http.StatusBadGateway, gin.H{
			"error": "Error get balance Bybit",
		})
		return
	}

	c.JSON(http.StatusOK, overview)
}
