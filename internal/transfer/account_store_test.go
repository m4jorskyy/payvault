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
	errDeposit := errors.New("chiefkeef")
	errRollback := errors.New("bangbang")

	tests := []struct {
		name               string
		from               string
		to                 string
		amount             int64
		wantFromBalance    int64
		wantToBalance      int64
		wantErrs           []error
		withdrawErr        error
		depositErrByUserID map[string]error
	}{
		{name: "valid transfer", from: "ala", to: "jan", amount: 300, wantFromBalance: 700, wantToBalance: 1000, wantErrs: []error{nil}},

		{name: "invalid sender id", from: "", to: "jan", amount: 300, wantFromBalance: 1000, wantToBalance: 700, wantErrs: []error{ErrInvalidUserID}},

		{name: "invalid receiver id", from: "ala", to: "", amount: 1000, wantFromBalance: 1000, wantToBalance: 700, wantErrs: []error{ErrInvalidUserID}},

		{name: "invalid same user id", from: "ala", to: "ala", amount: 300, wantFromBalance: 1000, wantToBalance: 700, wantErrs: []error{ErrSameUserID}},

		{name: "invalid amount", from: "ala", to: "jan", amount: -300, wantFromBalance: 1000, wantToBalance: 700, wantErrs: []error{ErrInvalidAmount}},

		{name: "deposit error", from: "ala", to: "jan", amount: 300, wantFromBalance: 1000, wantToBalance: 700,
			depositErrByUserID: map[string]error{"jan": errDeposit}, wantErrs: []error{errDeposit}},

		{name: "double error", from: "ala", to: "jan", amount: 300, wantFromBalance: 700, wantToBalance: 700, depositErrByUserID: map[string]error{"jan": errDeposit, "ala": errRollback}, wantErrs: []error{errDeposit, errRollback}},

		{name: "withdraw error", from: "ala", to: "jan", amount: 300, wantFromBalance: 1000, wantToBalance: 700,
			wantErrs: []error{errBoom}, withdrawErr: errBoom},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fake := &fakeStore{
				balances:           map[string]int64{"ala": 1000, "jan": 700},
				withdrawErr:        tc.withdrawErr,
				depositErrByUserID: tc.depositErrByUserID,
			}

			svc := NewService(fake)
			err := svc.Transfer(tc.from, tc.to, tc.amount)
			for _, wantErr := range tc.wantErrs {
				if !errors.Is(err, wantErr) {
					t.Fatalf("got: %v, want: %v", err, wantErr)
				}
			}

			alaBalance := fake.balances["ala"]
			janBalance := fake.balances["jan"]

			if alaBalance != tc.wantFromBalance {
				t.Errorf("got: %d, want: %d", alaBalance, tc.wantFromBalance)
			}

			if janBalance != tc.wantToBalance {
				t.Errorf("got: %d, want: %d", janBalance, tc.wantToBalance)
			}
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
