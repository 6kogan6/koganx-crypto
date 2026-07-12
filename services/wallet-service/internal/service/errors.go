package service

import "errors"

var ErrInvalidUserID = errors.New("invalid user id")
var ErrInvalidAssetSymbol = errors.New("invalid asset")
var ErrInvalidWalletID = errors.New("invalid wallet id")
var ErrWalletNotFound = errors.New("wallet not found")
var ErrWalletAlreadyExists = errors.New("wallet already exists")
