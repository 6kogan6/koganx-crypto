package dto

type WalletResponse struct {
	ID          int64  `json:"id"`
	UserID      int64  `json:"user_id"`
	AssetSymbol string `json:"asset_symbol"`
	Balance     string `json:"balance"`
	Message     string `json:"message"`
}
