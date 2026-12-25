package main

import (
	"errors"
	"fmt"
	"log"
)

var (
	ErrInvalidMoneyValue = errors.New("сумма должна быть неотрицательной")
	ErrNotEnoughMoney    = errors.New("на счету недостаточно средств")
)

type BankAccount struct {
	balance float64
}

func NewBankAccount(initialBalance float64) (BankAccount, error) {
	if initialBalance < 0 {
		return BankAccount{}, ErrInvalidMoneyValue
	}

	return BankAccount{balance: initialBalance}, nil
}

func (a BankAccount) Deposit(amount float64) (BankAccount, error) {
	if amount < 0 {
		return BankAccount{}, ErrInvalidMoneyValue
	}

	return NewBankAccount(a.balance + amount)
}

func (a BankAccount) Withdraw(amount float64) (BankAccount, error) {
	if amount < 0 {
		return BankAccount{}, ErrInvalidMoneyValue
	}

	if a.balance < amount {
		return BankAccount{}, ErrNotEnoughMoney
	}

	return NewBankAccount(a.balance - amount)
}

func (a BankAccount) GetBalance() float64 {
	return a.balance
}

func main() {
	account, err := NewBankAccount(1000)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Начальный баланс: %v\n", account.GetBalance())

	account, err = account.Deposit(500)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Баланс после депозита 500: %v\n", account.GetBalance())

	account, err = account.Withdraw(200)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Баланс после снятия 200: %v\n", account.GetBalance())

	account, err = account.Withdraw(2000)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Баланс после снятия 2000: %v\n", account.GetBalance())

	account, err = account.Deposit(-100) // некорректный депозит
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Баланс после некорректного депозита -100: %v\n", account.GetBalance())

	account, err = account.Withdraw(-50) // некорректное снятие
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Баланс после некорректного снятия -50: %v\n", account.GetBalance())
}
