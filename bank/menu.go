package bank

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

func (a *BankAccount) RunMenu(input *bufio.Scanner) {
	for {
		fmt.Println("\n=== Bank ===")
		fmt.Println("1. Deposit")
		fmt.Println("2. Withdraw")
		fmt.Println("3. Balance")
		fmt.Println("4. Transaction history")
		fmt.Println("0. Back")
		fmt.Print("> ")

		if !input.Scan() {
			return
		}

		choice := strings.TrimSpace(input.Text())

		switch choice {
		case "0":
			return
		case "1", "2":
			if !a.readTransaction(input, choice) {
				return
			}
		case "3":
			fmt.Printf("Balance: %.2f\n", a.GetBalance())
		case "4":
			a.printTransactions()
		default:
			fmt.Println("Invalid choice.")
		}
	}
}

func (a *BankAccount) readTransaction(input *bufio.Scanner, choice string) bool {
	fmt.Print("Amount: ")
	if !input.Scan() {
		return false
	}

	amount, err := strconv.ParseFloat(strings.TrimSpace(input.Text()), 64)
	if err != nil {
		fmt.Println("Error: enter a number.")
		return true
	}

	if choice == "1" {
		err = a.Deposit(amount)
	} else {
		err = a.Withdraw(amount)
	}

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Transaction complete.")
	}
	return true
}

func (a *BankAccount) printTransactions() {
	if len(a.Transactions) == 0 {
		fmt.Println("No transactions yet.")
		return
	}

	for _, transaction := range a.Transactions {
		fmt.Printf("%s: %.2f\n", transaction.Kind, transaction.Amount)
	}
}
