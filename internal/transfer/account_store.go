package transfer

import (
	"fmt"
)

type Service struct {
	store AccountStore
}

type AccountStore interface {
	Withdraw(userID string, amount int64) error
	Deposit(userID string, amount int64) error
}

func NewService(store AccountStore) *Service {
	return &Service{store: store}
}

func (s *Service) Transfer(fromUserID string, toUserID string, amount int64) error {
	if fromUserID == "" || toUserID == "" {
		return fmt.Errorf("transfer %s -> %s: %w", fromUserID, toUserID, ErrInvalidUserID)
	}

	if fromUserID == toUserID {
		return fmt.Errorf("transfer %s -> %s: %w", fromUserID, toUserID, ErrSameUserID)
	}

	if amount <= 0 {
		return fmt.Errorf("transfer %s -> %s: %w", fromUserID, toUserID, ErrInvalidAmount)
	}

	if errWithdraw := s.store.Withdraw(fromUserID, amount); errWithdraw != nil {
		return fmt.Errorf("transfer %s -> %s: withdraw: %w", fromUserID, toUserID, errWithdraw)
	}

	if errDeposit := s.store.Deposit(toUserID, amount); errDeposit != nil {
		errReDeposit := s.store.Deposit(fromUserID, amount)

		if errReDeposit != nil {
			return fmt.Errorf("transfer %s -> %s: deposit: %w | redeposit: %w", fromUserID, toUserID,
				errDeposit, errReDeposit)
		}

		return fmt.Errorf("transfer %s -> %s: deposit: %w", fromUserID, toUserID, errDeposit)
	}

	return nil
}
