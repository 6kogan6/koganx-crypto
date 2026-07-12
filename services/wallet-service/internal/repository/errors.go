package repository

import "errors"

var ErrWalletNotFound = errors.New("wallet not found")
var ErrWalletAlreadyExists = errors.New("wallet already exists")
