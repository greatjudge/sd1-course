package bank

type BankAccount struct {
	balance float64
}

func NewBankAccount(initBalance float64) *BankAccount {
	return &BankAccount{
		balance: initBalance,
	}
}

func (a *BankAccount) Deposit(amount float64) {
	a.balance += amount
}

func (a *BankAccount) Withdraw(amount float64) {
	a.balance -= amount
}

func (a *BankAccount) GetBalance() float64 {
	return a.balance
}
