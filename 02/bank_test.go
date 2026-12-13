package bank

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBankAccount(t *testing.T) {
	account := NewBankAccount(100)
	assert.Equal(t, float64(100), account.GetBalance())

	account.Deposit(100)
	assert.Equal(t, float64(200), account.GetBalance())

	account.Withdraw(50)
	assert.Equal(t, float64(150), account.GetBalance())
}
