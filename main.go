package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/satiristica/assignment1/bank"
	"github.com/satiristica/assignment1/company"
	"github.com/satiristica/assignment1/library"
	"github.com/satiristica/assignment1/shapes"
)

func main() {
	input := bufio.NewScanner(os.Stdin)
	lib := library.NewLibrary()
	account := &bank.BankAccount{AccountNumber: "001", HolderName: "John"}

	for {
		fmt.Println("\nMain Menu:")
		fmt.Println("1. Library")
		fmt.Println("2. Shapes")
		fmt.Println("3. Company")
		fmt.Println("4. Bank")
		fmt.Println("0. Exit")
		fmt.Print("> ")

		if !input.Scan() {
			return
		}

		switch strings.TrimSpace(input.Text()) {
		case "1":
			lib.RunMenu(input)
		case "2":
			shapes.RunShapes()
		case "3":
			company.RunCompany()
		case "4":
			account.RunMenu(input)
		case "0":
			return
		default:
			fmt.Println("Invalid choice.")
		}
	}
}
