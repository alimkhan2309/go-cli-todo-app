package bank_assignment

import (
	"testing"
)

func TestOpenAccount(t *testing.T) {
	ledgerMap := make(map[string]Account)
	ledger := Ledger{ledgerMap}
	// accountTable := []struct {
	// 	account CheckingAccount
	// 	want    int64
	// }{
	// 	{CheckingAccount{id: "11", balance: 10}, 10},
	// 	{CheckingAccount{id: "22", balance: 20}, 20},
	// }
	t.Run("OpenAccount", func(tb *testing.T) {
		// for _, testAcc := range accountTable {
		// 	newAcc, err := ledger.OpenAccount(testAcc.account.ID(), testAcc.account.Balance())
		// 	if err == nil {
		// 		tb.Fatal("not added")
		// 	}
		// 	assertAccount(tb, newAcc, testAcc.want)
		// }
		newAcc, err := ledger.OpenAccount("01", 10)
		size := len(ledger.accounts)
		// Check if added
		if size != 1 {
			tb.Fatal("not added")
		}
		if err != nil {
			tb.Fatal(err)
		}
		assertAccount(t, newAcc, 10)
	})
	t.Run("OpenAccount ErrOpenExistingId", func(tb *testing.T) {
		// Check if correctly fails
		_, err := ledger.OpenAccount("01", 100)
		if err == nil {
			tb.Fatal("Wanted to fail but didn't")
		}
		assertError(t, err, ErrOpenExistingId)
	})
	t.Run("OpenAccount ErrNegativeDeposit", func(tb *testing.T) {
		// Check if correctly fails
		_, err := ledger.OpenAccount("02", -1)
		if err == nil {
			tb.Fatal("Wanted to fail but didn't")
		}
		assertError(t, err, ErrNegativeDeposit)
	})

}

func TestGetAccount(t *testing.T) {
	ledgerMap := make(map[string]Account)
	ledger := Ledger{ledgerMap}
	t.Run("GetAccount", func(tb *testing.T) {
		ledger.OpenAccount("03", 3000)
		acc, err := ledger.GetAccount("03")
		if err != nil {
			t.Fatal(err)
		}
		assertAccount(t, acc, 3000)
	})
	t.Run("GetAccount ErrAccountNotFound", func(tb *testing.T) {
		// Check if correctly fails

		ledger.OpenAccount("04", 4000)
		_, err := ledger.GetAccount("01")
		if err == nil {
			tb.Fatal("Wanted to fail but didn't")
		}
		assertError(t, err, ErrAccountNotFound)
	})
}

func TestTransfer(t *testing.T) {
	ledgerMap := make(map[string]Account)
	ledger := Ledger{ledgerMap}

	t.Run("Transfer", func(t *testing.T) {
		acc1, _ := ledger.OpenAccount("04", 4000)
		acc2, _ := ledger.OpenAccount("05", 5000)
		ledger.Transfer("04", "05", 1000)
		if acc1.Balance() != 3000 {
			t.Fatal("did not remove from fromID account")
		}
		if acc2.Balance() != 6000 {
			t.Fatal("did not add to toID account")
		}
	})
	t.Run("Transfer Error", func(tb *testing.T) {
		acc1, _ := ledger.OpenAccount("06", 10)
		acc2, _ := ledger.OpenAccount("07", 10)
		err := ledger.Transfer(acc1.ID(), acc2.ID(), 1000)
		if err == nil {
			tb.Fatal("Wanted to fail but didn't")
		}
		// err2 := ledger.Transfer(acc1.ID(), acc2.ID(), 1000)
		// assertError(tb, err2, ErrInsufficientFunds)
	})
}

func assertAccount(tb *testing.T, account Account, want int64) {
	tb.Helper()
	got := account.Balance()
	if got != want {
		tb.Fatalf("Error: got: %q, want: %d \n", account, want)
	}
}
