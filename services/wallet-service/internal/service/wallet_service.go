package service

import (
	"context"
	"errors"
	"wallet-service/internal/dto"
	"wallet-service/internal/model"
	"wallet-service/internal/repository"
)

type WalletService interface {
	CreateWallet(context.Context, dto.WalletRequest) (dto.WalletResponse, error)
	GetWalletByID(context.Context, int64) (dto.WalletResponse, error)
	GetWalletsByUserID(context.Context, int64) ([]dto.WalletResponse, error)
	GetWalletByUserAndAsset(context.Context, int64, string) (dto.WalletResponse, error)
}

type WalletServiceImpl struct {
	walletRepo repository.WalletRepository
}

func NewWalletService(walletRepo repository.WalletRepository) *WalletServiceImpl {
	return &WalletServiceImpl{
		walletRepo: walletRepo,
	}
}

func (ws *WalletServiceImpl) CreateWallet(ctx context.Context, req dto.WalletRequest) (dto.WalletResponse, error) {
	err := validateUserID(req.UserID)
	if err != nil {
		return dto.WalletResponse{}, err
	}

	req.AssetSymbol = normalizeAssetSymbol(req.AssetSymbol)
	err = validateAssetSymbol(req.AssetSymbol)
	if err != nil {
		return dto.WalletResponse{}, err
	}
	newWallet := model.Wallet{
		UserID:      req.UserID,
		AssetSymbol: req.AssetSymbol,
	}

	wallet, err := ws.walletRepo.Create(ctx, newWallet)
	if err != nil {
		if errors.Is(err, repository.ErrWalletAlreadyExists) {
			return dto.WalletResponse{}, ErrWalletAlreadyExists
		}
		return dto.WalletResponse{}, err
	}

	newWalletResponse := dto.WalletResponse{
		ID:          wallet.ID,
		UserID:      wallet.UserID,
		AssetSymbol: wallet.AssetSymbol,
		Balance:     wallet.Balance,
		Message:     "wallet created successfully",
	}

	return newWalletResponse, nil
}

func (ws *WalletServiceImpl) GetWalletByID(ctx context.Context, id int64) (dto.WalletResponse, error) {
	err := validateWalletID(id)
	if err != nil {
		return dto.WalletResponse{}, err
	}
	wallet, err := ws.walletRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrWalletNotFound) {
			return dto.WalletResponse{}, ErrWalletNotFound
		}
		return dto.WalletResponse{}, err
	}

	return dto.WalletResponse{
		ID:          wallet.ID,
		UserID:      wallet.UserID,
		AssetSymbol: wallet.AssetSymbol,
		Balance:     wallet.Balance,
	}, nil
}

func (ws *WalletServiceImpl) GetWalletsByUserID(ctx context.Context, userID int64) ([]dto.WalletResponse, error) {
	err := validateUserID(userID)
	if err != nil {
		return nil, err
	}
	wallets, err := ws.walletRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	walletResponses := make([]dto.WalletResponse, 0, len(wallets))

	for _, w := range wallets {
		walletResponse := dto.WalletResponse{
			ID:          w.ID,
			UserID:      w.UserID,
			AssetSymbol: w.AssetSymbol,
			Balance:     w.Balance,
		}

		walletResponses = append(walletResponses, walletResponse)

	}

	return walletResponses, nil
}

func (ws *WalletServiceImpl) GetWalletByUserAndAsset(ctx context.Context, userID int64, assetSymbol string) (dto.WalletResponse, error) {
	err := validateUserID(userID)
	if err != nil {
		return dto.WalletResponse{}, err
	}

	assetSymbol = normalizeAssetSymbol(assetSymbol)
	err = validateAssetSymbol(assetSymbol)
	if err != nil {
		return dto.WalletResponse{}, err
	}

	wallet, err := ws.walletRepo.GetByUserAndAsset(ctx, userID, assetSymbol)
	if err != nil {
		if errors.Is(err, repository.ErrWalletNotFound) {
			return dto.WalletResponse{}, ErrWalletNotFound
		}
		return dto.WalletResponse{}, err
	}

	return dto.WalletResponse{
		ID:          wallet.ID,
		UserID:      wallet.UserID,
		AssetSymbol: wallet.AssetSymbol,
		Balance:     wallet.Balance,
	}, nil

}
