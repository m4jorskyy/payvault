package transfer

import (
	"errors"
	"testing"
)

type fakeStore struct {
	balances           map[string]int64
	depositErrByUserID map[string]error
	withdrawErr        error
}

func TestService_Transfer(t *testing.T) {
	errBoom := errors.New("db down")

	tests := []struct {
		name            string
		from            string
		to              string
		amount          int64
		wantFromBalance int64
		wantToBalance   int64
		wantErr         error
	}{
		{name: "valid transfer", from: "ala", to: "jan", amount: 300, wantFromBalance: 700, wantToBalance: 1000,
			wantErr: nil},

		{name: "invalid sender id", from: "alaa", to: "jan", amount: 300, wantFromBalance: 0, wantToBalance: 700, wantErr: ErrInvalidUserID},

		{name: "invalid receiver id", from: "ala", to: "jaan", amount: 1000, wantFromBalance: 1000, wantToBalance: 0, wantErr: ErrInvalidUserID},

		{name: "invalid same user id", from: "ala", to: "ala", amount: 300, wantFromBalance: 700, wantToBalance: 700, wantErr: ErrSameUserID},

		{name: "invalid amount", from: "ala", to: "jan", amount: -300, wantFromBalance: 1000, wantToBalance: 700, wantErr: ErrInvalidAmount},

		{name: "deposit error", from: "ala", to: "jan", amount: 300, wantFromBalance: 1000, wantToBalance: 700, wantErr: errBoom},

		{name: "double error", from: "ala", to: "jan", amount: 300, wantFromBalance: 1000, wantToBalance: 700,
			wantErr: errBoom},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fake := &fakeStore{
				balances:           map[string]int64{"ala": 1000, "jan": 700},
				depositErrByUserID: map[string]error{"jan": errors.New("bangbang"), "ala": errors.New("chiefkeef")},
				withdrawErr:        errBoom,
			}

			err := fake.Withdraw(tc.from, tc.amount)
		})
	}
}

func (f *fakeStore) Withdraw(userID string, amount int64) error {
	if f.withdrawErr != nil {
		return f.withdrawErr
	}

	f.balances[userID] -= amount
	return nil
}

func (f *fakeStore) Deposit(userID string, amount int64) error {
	if f.depositErrByUserID[userID] != nil {
		return f.depositErrByUserID[userID]
	}

	f.balances[userID] += amount
	return nil
}
