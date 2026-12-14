package wallet

import (
	"errors"
	"sync"
	"testing"
)

func TestMemoryStore_Withdraw(t *testing.T) {
	tests := []struct {
		name        string
		userID      string
		amount      int64
		wantErr     error
		wantBalance int64
	}{
		{name: "valid withdraw", userID: "99", amount: 10000, wantErr: nil, wantBalance: 89999},
		{name: "invalid user id", userID: "", amount: 10001, wantErr: ErrInvalidUserID, wantBalance: 99999},
		{name: "invalid amount", userID: "99", amount: -10002, wantErr: ErrInvalidAmount, wantBalance: 99999},
		{name: "wallet not found", userID: "98", amount: 10003, wantErr: ErrWalletNotFound, wantBalance: 99999},
		{name: "insufficient funds", userID: "99", amount: 100000, wantErr: ErrInsufficientFunds, wantBalance: 99999},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store := NewMemoryStore()
			err := store.CreateWallet("99", 99999)
			if err != nil {
				t.Fatalf("got: %v, want: nil", err)
			}

			err = store.Withdraw(tc.userID, tc.amount)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("got: %v, want: %v", err, tc.wantErr)
			}

			var gotBalance int64
			gotBalance, err = store.GetBalance("99")

			if err != nil {
				t.Fatalf("got: %v, want: nil", err)
			}

			if gotBalance != tc.wantBalance {
				t.Fatalf("got: %d, want: %d", gotBalance, tc.wantBalance)
			}
		})
	}
}

func TestMemoryStore_ListBalancesIsolation(t *testing.T) {
	store := NewMemoryStore()
	err := store.CreateWallet("99", 1000)
	if err != nil {
		t.Fatalf("got: %v, want: nil", err)
	}
	snapshot := store.ListBalances()
	snapshot["99"] = 99999
	snapshot["killer"] = 5000

	amount, err := store.GetBalance("99")

	if err != nil {
		t.Fatalf("got: %v, want: nil", err)
	}

	if amount != 1000 {
		t.Fatalf("got: %d, want: 1000", amount)
	}

	_, err = store.GetBalance("killer")
	if !errors.Is(err, ErrWalletNotFound) {
		t.Fatalf("got: %v, want: %v", err, ErrWalletNotFound)
	}

}

func TestMemoryStore_Concurrent(t *testing.T) {
	store := NewMemoryStore()
	err := store.CreateWallet("99", 10000)
	if err != nil {
		t.Fatalf("got: %v, want: nil", err)
	}

	var wg sync.WaitGroup
	for range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			err := store.Deposit("99", 100)
			if err != nil {
				t.Errorf("got: %v, want: nil", err)
				return
			}

			err = store.Withdraw("99", 50)
			if err != nil {
				t.Errorf("got: %v, want: nil", err)
				return
			}

			_, err = store.GetBalance("99")
			if err != nil {
				t.Errorf("got: %v, want: nil", err)
				return
			}

		}()
	}

	wg.Wait()
	amount, err := store.GetBalance("99")
	if err != nil {
		t.Fatalf("got: %v, want: nil", err)
	}

	if amount != 15000 {
		t.Errorf("got: %d, want 15000", amount)
	}
}
