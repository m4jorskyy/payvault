package transfer

import "errors"

var ErrInvalidAmount = errors.New("invalid amount")
var ErrInvalidUserID = errors.New("invalid user ID")
var ErrSameUserID = errors.New("user IDs are the same")
var ErrWalletNotFound = errors.New("wallet not found")
