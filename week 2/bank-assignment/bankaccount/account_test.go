package bank_assignment

import (
	// "fmt"
	"testing"
)

func TestAccount(t *testing.T) {
	acc := CheckingAccount{id: "01", balance: 0}
	t.Run("ID", func(tb *testing.T) {
		got := acc.ID()
		assertString(t, got, "01")
	})
	t.Run("Balance", func(tb *testing.T) {
		got := acc.Balance()
		want := int64(0)
		assertInt(t, got, want)
	})
	t.Run("Deposit", func(tb *testing.T) {
		dep_account := CheckingAccount{id: "02", balance: 20}
		dep_account.Deposit(20)
		want := int64(40)
		assertBalance(t, dep_account, want)
		err := dep_account.Deposit(-1)
		if err == nil {
			t.Fatal("Wanted to fail but didn't")
		}
		assertError(t, err, ErrNegativeDeposit)
	})
	t.Run("Withdraw", func(tb *testing.T) {
		withdraw_account := CheckingAccount{id: "01", balance: 20}
		withdraw_account.Withdraw(10)
		want := int64(10)
		assertBalance(t, withdraw_account, want)
		err := withdraw_account.Withdraw(1000)
		if err == nil {
			t.Fatal("Wanted to fail but didn't")
		}
		assertError(t, err, ErrInsufficientFunds)
	})
}

func assertError(tb *testing.T, got, want error) {
	tb.Helper()
	if got != want {
		tb.Errorf("Error: got: %q, want: %q", got, want)
	}
}
func assertBalance(tb *testing.T, checkAccount CheckingAccount, want int64) {
	tb.Helper()
	got := checkAccount.Balance()
	if got != want {
		tb.Errorf("assertBalance error: got: %d, want: %d", got, want)
	}
}
func assertInt(tb *testing.T, got, want int64) {
	tb.Helper()
	if got != want {
		tb.Errorf("Error: got: %d, want: %d \n", got, want)
	}
}
func assertString(tb *testing.T, got, want string) {
	tb.Helper()
	if got != want {
		tb.Errorf("Error: got: %q, want: %q \n", got, want)
	}
}
