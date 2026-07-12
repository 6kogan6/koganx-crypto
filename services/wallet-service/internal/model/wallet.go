package model

import "time"

type Wallet struct {
	ID          int64     `json:"id"`
	UserID      int64     `json:"user_id"`
	AssetSymbol string    `json:"asset_symbol"`
	Balance     string    `json:"balance"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
