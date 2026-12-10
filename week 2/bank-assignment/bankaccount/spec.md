Requirements & Design Spec
1. Core Interface & Account Type
Define an Account interface with methods such as:
ID() string
Balance() int64 (using integer cents/minor units avoids floating-point rounding bugs)
Deposit(amount int64) error
Withdraw(amount int64) error

Implement a concrete struct (for example, CheckingAccount or StandardAccount) with unexported fields so external callers cannot mutate the balance directly without going through Deposit or Withdraw.


2. Ledger / Multi-Account Store Using a Map
Create a Ledger (or Bank) struct that 
 - stores accounts in a map[string]Account keyed by account ID.

Support operations such as:
OpenAccount(id string, initialBalance int64) (Account, error) 
 - reject duplicate IDs or negative initial balances.

GetAccount(id string) (Account, error) — return an error if the account ID does not exist.

Transfer(fromID, toID string, amount int64) error — withdraw from fromID and deposit into toID (be careful with partial state if the deposit or lookup fails).


3. Custom Errors & Overdraft Error
Define sentinel errors with errors.New(...) for clear, static failure cases, such as:

ErrInvalidAmount (for amount <= 0)

ErrAccountNotFound

ErrDuplicateAccount

Define a custom OverdraftError struct (implementing error) that carries useful details, such as:

AccountID string

CurrentBalance int64

AttemptedAmount int64

Shortfall int64 (or compute it in Error())

Make sure callers and tests can inspect it with errors.As (and optionally match a sentinel/base error with errors.Is if you implement Unwrap() error).

4. Table-Driven Tests (account_test.go)
Write table-driven tests using a slice of test cases (tests := []struct { ... }{ ... }) and t.Run(tc.name, func(t *testing.T) { ... }).

Cover both success paths and error paths:

Valid deposits and withdrawals updating balances accurately.

Zero and negative amounts returning ErrInvalidAmount.

Withdrawal exceeding balance returning *OverdraftError with accurate CurrentBalance, AttemptedAmount, and Shortfall values checked via errors.As.

Ledger operations: opening duplicate accounts, fetching missing accounts, and transferring funds (including when fromID lacks funds).

Bonus Stretch Goals (Optional)
Add a Statement() or Transactions() method returning a slice of recorded transactions (deposit, withdrawal, transfer_in, transfer_out).

Add a second struct implementing Account (such as a SavingsAccount with a minimum balance rule or withdrawal cap) to exercise interface polymorphism in your map.