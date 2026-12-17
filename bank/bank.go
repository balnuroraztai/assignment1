package bank

import (
	"fmt"
	"math"
)

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []string
}

func (b *BankAccount) Deposit(amount float64) error {
	if amount <= 0 || math.IsNaN(amount) || math.IsInf(amount, 0) {
		return fmt.Errorf("deposit amount must be positive and finite")
	}

	b.Balance += amount

	b.Transactions = append(b.Transactions,
		fmt.Sprintf("Deposit: %.2f", amount))

	return nil
}

func (b *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 || math.IsNaN(amount) || math.IsInf(amount, 0) {
		return fmt.Errorf("withdrawal amount must be positive and finite")
	}

	if amount > b.Balance {
		return fmt.Errorf("insufficient balance")
	}

	b.Balance -= amount

	b.Transactions = append(b.Transactions,
		fmt.Sprintf("Withdrawal: %.2f", amount))

	return nil
}

func (b *BankAccount) GetBalance() float64 {
	return b.Balance
}
