package fintech

import (
	"errors"
	"fmt"
)

// ============================ Global variables
var ErrInsufficientFunds = errors.New("cannot withdraw, insufficient funds")

// ============================ Interfaces
//
//	type Bank interface {
//		Deposit()
//		Balance()
//		Withdraw()
//	}
type Stringer interface {
	String() string
}

// ============================ Struct
type Bitcoin int

type Wallet struct {
	balance Bitcoin
}

// ============================ Implementations
func (w *Wallet) Deposit(amount Bitcoin) Bitcoin {
	w.balance += amount
	return w.balance
}
func (w *Wallet) Withdraw(amount Bitcoin) error {
	if amount > w.balance {
		return ErrInsufficientFunds
	}
	w.balance -= amount
	return nil
}

func (w *Wallet) Balance() Bitcoin {
	return w.balance
}

func (b Bitcoin) String() string {
	return fmt.Sprintf("%d BTC", b)
}
