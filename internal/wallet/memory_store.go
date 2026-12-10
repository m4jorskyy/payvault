package wallet

import (
	"sync"
)

type MemoryStore struct {
	mu       sync.Mutex
	balances map[string]int64
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{balances: make(map[string]int64)}
}

func (s *MemoryStore) GetBalance(userID string) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	balance, ok := s.balances[userID]
	if !ok {
		return 0, ErrWalletNotFound
	}

	return balance, nil
}

func (s *MemoryStore) CreateWallet(userID string, initialBalance int64) error {
	if userID == "" {
		return ErrInvalidUserID
	}

	if initialBalance < 0 {
		return ErrInvalidAmount
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	_, ok := s.balances[userID]
	if ok {
		return ErrWalletAlreadyExists
	}

	s.balances[userID] = initialBalance
	return nil
}

func (s *MemoryStore) Deposit(userID string, amount int64) error {
	if userID == "" {
		return ErrInvalidUserID
	}

	if amount <= 0 {
		return ErrInvalidAmount
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	_, ok := s.balances[userID]

	if !ok {
		return ErrWalletNotFound
	}

	s.balances[userID] += amount
	return nil
}

func (s *MemoryStore) Withdraw(userID string, amount int64) error {
	if userID == "" {
		return ErrInvalidUserID
	}

	if amount <= 0 {
		return ErrInvalidAmount
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	balance, ok := s.balances[userID]

	if !ok {
		return ErrWalletNotFound
	}

	if balance < amount {
		return ErrInsufficientFunds
	}

	s.balances[userID] -= amount
	return nil
}

func (s *MemoryStore) ListBalances() map[string]int64 {
	s.mu.Lock()
	defer s.mu.Unlock()

	balancesCopy := make(map[string]int64, len(s.balances))
	for k, v := range s.balances {
		balancesCopy[k] = v
	}
	return balancesCopy
}
