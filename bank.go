package main

import "fmt"

type BankAccount struct {
	balance float64
}

func NewBankAccount(initialBalance float64) BankAccount {
	return BankAccount{balance: initialBalance}
}

func (a BankAccount) Deposit(amount float64) BankAccount {
	return NewBankAccount(a.balance + amount)
}

func (a BankAccount) Withdraw(amount float64) BankAccount {
	return NewBankAccount(a.balance - amount)
}

func (a BankAccount) GetBalance() float64 {
	return a.balance
}

func main() {
	account := NewBankAccount(1000)
	fmt.Printf("Начальный баланс: %v\n", account.GetBalance())

	account = account.Deposit(500)
	fmt.Printf("Баланс после депозита 500: %v\n", account.GetBalance())

	account = account.Withdraw(200)
	fmt.Printf("Баланс после снятия 200: %v\n", account.GetBalance())

	account = account.Withdraw(2000)
	fmt.Printf("Баланс после снятия 2000: %v\n", account.GetBalance())

	account = account.Deposit(-100) // некорректный депозит
	fmt.Printf("Баланс после некорректного депозита -100: %v\n", account.GetBalance())

	account = account.Withdraw(-50) // некорректное снятие
	fmt.Printf("Баланс после некорректного снятия -50: %v\n", account.GetBalance())
}
