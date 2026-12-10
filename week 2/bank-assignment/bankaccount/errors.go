package bank_assignment

import "errors"

type OverdraftError struct{}

func (o *OverdraftError) Error(msg string) error {
	return errors.New(msg)
}

// = = = = = = = = = = Errors
var ErrInsufficientFunds = errors.New("cannot withdraw, insufficient funds")
var ErrNegativeDeposit = errors.New("cannot deposit a negative amount")
var ErrOpenExistingId = errors.New("given id already exists, cannot open account with existing id")
var ErrAccountNotFound = errors.New("cannot find account with given id")
var ErrFailedToTransfer = errors.New("failed to transfer")
