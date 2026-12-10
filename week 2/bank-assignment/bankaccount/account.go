package bank_assignment

// ==================== Interfaces
type Account interface {
	ID() string
	Balance() int64
	Deposit(amount int64) error
	Withdraw(amount int64) error
}

// = = = = = = = = = = Strcuts
type CheckingAccount struct {
	id      string
	balance int64
}

// ====================== Implementations
func (c *CheckingAccount) ID() string {
	return c.id
}
func (c *CheckingAccount) Balance() int64 {
	return c.balance
}
func (c *CheckingAccount) Deposit(amount int64) error {
	if amount < 0 {
		return ErrNegativeDeposit
	}
	c.balance += amount
	return nil
}
func (c *CheckingAccount) Withdraw(amount int64) error {
	if c.balance >= amount {
		c.balance -= amount
		return nil
	}
	return ErrInsufficientFunds
}
