package bank

import (
	"errors"
	"math"
)


type Transaction struct {
	Kind   string
	Amount float64
}


type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []Transaction
}


func (a *BankAccount) Deposit(amount float64) error {
	if !validAmount(amount) {
		return errors.New("amount must be a positive, finite number")
	}

	newBalance := a.Balance + amount
	if math.IsInf(newBalance, 1) {
		return errors.New("deposit would make the balance too large")
	}

	a.Balance = newBalance
	a.Transactions = append(a.Transactions, Transaction{Kind: "Deposit", Amount: amount})
	return nil
}



func (a *BankAccount) Withdraw(amount float64) error {
	if !validAmount(amount) {
		return errors.New("amount must be a positive, finite number")
	}
	if amount > a.Balance {
		return errors.New("withdrawal exceeds the available balance")
	}

	a.Balance -= amount
	a.Transactions = append(a.Transactions, Transaction{Kind: "Withdraw", Amount: amount})
	return nil
}

func (a *BankAccount) GetBalance() float64 {
	return a.Balance
}

func validAmount(amount float64) bool {
	return amount > 0 && !math.IsInf(amount, 1)
}
