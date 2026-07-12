package dto

type WalletRequest struct {
	UserID      int64  `json:"user_id"`
	AssetSymbol string `json:"asset_symbol"`
}
