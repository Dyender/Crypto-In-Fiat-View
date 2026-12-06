package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var cgClient = &http.Client{Timeout: 5 * time.Second}

type cgRate struct {
	USD *float64 `json:"usd"`
}

func getCryptoRates(ctx context.Context, apiKey string, ids []string) (map[string]cgRate, error) {
	if len(ids) == 0 {
		return nil, nil
	}

	params := url.Values{
		"symbols":       {strings.Join(ids, ",")},
		"vs_currencies": {"usd"},
	}

	endpoint := "https://api.coingecko.com/api/v3/simple/price?" + params.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("x-cg-demo-api-key", apiKey)

	resp, err := cgClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("CoinGecko: %s", resp.Status)
	}

	var rates map[string]cgRate
	if err = json.NewDecoder(resp.Body).Decode(&rates); err != nil {
		return nil, err
	}

	return rates, nil
}
