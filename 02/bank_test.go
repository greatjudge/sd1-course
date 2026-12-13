package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBankAccount(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		account := NewBankAccount(100)
		assert.Equal(t, float64(100), account.GetBalance())

		account.Deposit(100)
		assert.Equal(t, float64(200), account.GetBalance())

		account.Withdraw(50)
		assert.Equal(t, float64(150), account.GetBalance())
	})

	t.Run("negative deposit", func(t *testing.T) {
		account := NewBankAccount(100)
		account.Deposit(-50)
		assert.Equal(t, float64(100), account.GetBalance())
	})

	t.Run("negative withdraw", func(t *testing.T) {
		account := NewBankAccount(100)
		account.Withdraw(-50)
		assert.Equal(t, float64(100), account.GetBalance())
	})

	t.Run("withdraw greater balance", func(t *testing.T) {
		account := NewBankAccount(100)
		account.Withdraw(200)
		assert.Equal(t, float64(100), account.GetBalance())
	})
}
