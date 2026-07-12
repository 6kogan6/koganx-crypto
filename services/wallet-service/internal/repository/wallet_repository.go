package repository

import (
	"context"
	"errors"
	"wallet-service/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type WalletRepository interface {
	Create(context.Context, model.Wallet) (model.Wallet, error)
	GetByID(context.Context, int64) (model.Wallet, error)
	GetByUserID(context.Context, int64) ([]model.Wallet, error)
	GetByUserAndAsset(context.Context, int64, string) (model.Wallet, error)
}

type WalletRepo struct {
	pool *pgxpool.Pool
}

func NewWalletRepository(pool *pgxpool.Pool) *WalletRepo {
	return &WalletRepo{
		pool: pool,
	}
}

func (walletRepo *WalletRepo) Create(ctx context.Context, newWallet model.Wallet) (model.Wallet, error) {
	query := `
		INSERT INTO wallets(user_id, asset_symbol)
		VALUES($1, $2)
		RETURNING id, user_id, asset_symbol, balance, created_at, updated_at;
	`

	var wallet model.Wallet

	err := walletRepo.pool.QueryRow(
		ctx, query,
		newWallet.UserID,
		newWallet.AssetSymbol,
	).Scan(
		&wallet.ID,
		&wallet.UserID,
		&wallet.AssetSymbol,
		&wallet.Balance,
		&wallet.CreatedAt,
		&wallet.UpdatedAt,
	)
	var pgErr *pgconn.PgError
	if err != nil {
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return model.Wallet{}, ErrWalletAlreadyExists
		}
		return model.Wallet{}, err
	}

	return wallet, nil
}

func (walletRepo *WalletRepo) GetByID(ctx context.Context, id int64) (model.Wallet, error) {
	query := `
		SELECT id, user_id, asset_symbol, balance, created_at, updated_at
		FROM wallets
		WHERE id = $1;
	`
	var wallet model.Wallet
	err := walletRepo.pool.QueryRow(ctx, query, id).Scan(
		&wallet.ID,
		&wallet.UserID,
		&wallet.AssetSymbol,
		&wallet.Balance,
		&wallet.CreatedAt,
		&wallet.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Wallet{}, ErrWalletNotFound
	}
	if err != nil {
		return model.Wallet{}, err
	}

	return wallet, nil
}

func (walletRepo *WalletRepo) GetByUserID(ctx context.Context, userID int64) ([]model.Wallet, error) {
	query := `
		SELECT id, user_id, asset_symbol, balance, created_at, updated_at
		FROM wallets
		WHERE user_id = $1
		ORDER BY asset_symbol;
	`

	var wallets []model.Wallet

	rows, err := walletRepo.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var w model.Wallet
		err := rows.Scan(
			&w.ID,
			&w.UserID,
			&w.AssetSymbol,
			&w.Balance,
			&w.CreatedAt,
			&w.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		wallets = append(wallets, w)
	}

	err = rows.Err()
	if err != nil {
		return nil, err
	}

	return wallets, nil
}

func (walletRepo *WalletRepo) GetByUserAndAsset(ctx context.Context, userID int64, assetSymbol string) (model.Wallet, error) {
	query := `
		SELECT id, user_id, asset_symbol, balance, created_at, updated_at
		FROM wallets
		WHERE user_id = $1 AND asset_symbol = $2;
	`
	var wallet model.Wallet
	err := walletRepo.pool.QueryRow(ctx, query, userID, assetSymbol).Scan(
		&wallet.ID,
		&wallet.UserID,
		&wallet.AssetSymbol,
		&wallet.Balance,
		&wallet.CreatedAt,
		&wallet.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Wallet{}, ErrWalletNotFound
	}
	if err != nil {
		return model.Wallet{}, err
	}

	return wallet, nil
}
