package service

import "strings"

func validateUserID(userID int64) error {
	if userID <= 0 {
		return ErrInvalidUserID
	}
	return nil
}

func validateAssetSymbol(assetSymbol string) error {
	assetSymbol = strings.TrimSpace(assetSymbol)
	if assetSymbol == "" {
		return ErrInvalidAssetSymbol
	}
	return nil
}

func normalizeAssetSymbol(assetSymbol string) string {
	assetSymbol = strings.TrimSpace(assetSymbol)
	assetSymbol = strings.ToUpper(assetSymbol)
	return assetSymbol
}

func validateWalletID(walletID int64) error {
	if walletID <= 0 {
		return ErrInvalidWalletID
	}
	return nil
}
