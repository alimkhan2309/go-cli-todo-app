package bank_assignment

// ============== Structs =============
type Ledger struct {
	accounts map[string]Account
}

// ============== Implementations =============

// Creates Account and stores in accounts
func (l *Ledger) OpenAccount(id string, initialBalance int64) (Account, error) {
	// Check if account already exists, return err
	acc, ok := l.accounts[id]
	if ok {
		return acc, ErrOpenExistingId
	}
	if initialBalance < 0 {
		return acc, ErrNegativeDeposit
	}
	// Add to account map with the corresponding account id
	newAccount := CheckingAccount{id, initialBalance}
	l.accounts[id] = &newAccount
	return &newAccount, nil
}

// Returns Account and error, given the id
func (l *Ledger) GetAccount(id string) (Account, error) {
	acc, ok := l.accounts[id]
	if ok {
		return acc, nil
	}
	return nil, ErrAccountNotFound
}

// Withdraws and deposits from 2 accounts
func (l *Ledger) Transfer(fromID, toID string, amount int64) error {
	fromAcc, errFrom := l.GetAccount(fromID)
	toAcc, errTo := l.GetAccount(toID)

	errWithdraw := fromAcc.Withdraw(amount)

	// if errWithdraw == nil {
	// 	return errWithdraw
	// }

	errDeposit := toAcc.Deposit(amount)

	return isNil(errFrom, errTo, errWithdraw, errDeposit)
}

func isNil(errors ...error) error {
	for _, e := range errors {
		if e != nil {
			return e
		}
	}
	return nil
}
