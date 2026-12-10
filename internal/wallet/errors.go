package wallet

import "errors"

var ErrWalletNotFound = errors.New("wallet not found")
var ErrInsufficientFunds = errors.New("insufficient funds")
var ErrWalletAlreadyExists = errors.New("wallet already exists")
var ErrInvalidAmount = errors.New("invalid amount")
var ErrInvalidUserID = errors.New("invalid user ID")
