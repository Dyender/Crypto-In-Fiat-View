package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

var ccClient = &http.Client{Timeout: 5 * time.Second}

func getUSDRates(ctx context.Context) (map[string]float64, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://open.er-api.com/v6/latest/USD", nil)

	if err != nil {
		return nil, err
	}

	resp, err := ccClient.Do(req)

	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var data struct {
		Result string             `json:"result"`
		Rates  map[string]float64 `json:"rates"`
	}

	if err = json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, err
	}
	if data.Result != "success" {
		return nil, fmt.Errorf("ExchangeRate-API: result %q", data.Result)
	}

	return data.Rates, nil

}
