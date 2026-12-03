package main

import "database/sql"

type AssetStore struct {
	db *sql.DB
}

type Asset struct {
	uuid   string
	ticker string
	amount float64
}

func ListAssets(asset *AssetStore) ([]Asset, error) {
	rows, err := asset.db.Query("select * from assets")

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var assets []Asset
	for rows.Next() {
		var asset Asset
		if err = rows.Scan(&asset.uuid, &asset.ticker, &asset.amount); err != nil {
			return nil, err
		}
		assets = append(assets, asset)
	}
	return assets, nil
}
