package main

import (
	"database/sql"
	"fmt"
	"slices"
)

var applyTickers = []string{
	"BTC", "ETH", "USDT", "USDC", "BNB", "XRP",
	"SOL", "FIGR_HELOC", "TRX", "ZEC", "HYPE", "DOGE",
	"LEO", "USDS", "LINK", "WBT", "XMR", "ADA",
	"USDE", "DAI", "NEAR", "XLM", "BCH", "XAUT",
	"LTC", "RLUSD", "CC", "AVAX", "BTW", "SUI",
}

type AssetStore struct {
	db *sql.DB
}

type CUAsset struct {
	Ticker string  `json:"ticker" binding:"required"`
	Amount float64 `json:"amount"`
}

type Asset struct {
	UUID   string  `json:"uuid"`
	Ticker string  `json:"ticker"`
	Amount float64 `json:"amount"`
}

func NewAssetStore(db *sql.DB) *AssetStore {
	return &AssetStore{db}
}

func (assetStore *AssetStore) ListAssets() ([]Asset, error) {
	rows, err := assetStore.db.Query("select * from assets")

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var assets []Asset
	for rows.Next() {
		var asset Asset
		if err = rows.Scan(&asset.UUID, &asset.Ticker, &asset.Amount); err != nil {
			return nil, err
		}
		assets = append(assets, asset)
	}
	return assets, nil
}

func (assetStore *AssetStore) CreateAsset(asset *CUAsset) error {

	if !slices.Contains(applyTickers, asset.Ticker) {
		return fmt.Errorf("ticker does not exist")
	}

	_, err := assetStore.db.Exec("insert into assets (ticker, amount) values ($1, $2)", asset.Ticker, asset.Amount)

	return err
}

func (assetStore *AssetStore) UpdateAsset(asset *CUAsset) error {
	if !slices.Contains(applyTickers, asset.Ticker) {
		return fmt.Errorf("ticker does not exist")
	}

	_, err := assetStore.db.Exec("update assets set amount = $1 where ticker = $2", asset.Amount, asset.Ticker)

	return err
}

func (assetStore *AssetStore) DeleteAsset(asset *CUAsset) error {

	exists := true

	err := assetStore.db.QueryRow("select exists (select 1 from assets where ticker = $1)", asset.Ticker).Scan(&exists)

	if err != nil {
		return err
	}

	if !exists {
		return fmt.Errorf("ticker not found")
	}

	_, err = assetStore.db.Exec("delete from assets where ticker = $1", asset.Ticker)

	return err
}
