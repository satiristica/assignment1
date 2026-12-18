package library

import (
	"bufio"
	"fmt"
	"strings"
)

func (l *Library) RunMenu(input *bufio.Scanner) {
	running := true

	for running {
		fmt.Println("\n=== Library ===")
		fmt.Println("1. Add book")
		fmt.Println("2. Borrow book")
		fmt.Println("3. Return book")
		fmt.Println("4. List available books")
		fmt.Println("0. Back")

		choice, ok := readLine(input, "> ")
		if !ok {
			return
		}

		switch choice {
		case "0":
			return
		case "1":
			running = l.addBookFromInput(input)
		case "2":
			running = l.borrowBookFromInput(input)
		case "3":
			running = l.returnBookFromInput(input)
		case "4":
			l.printAvailableBooks()
		default:
			fmt.Println("Invalid choice.")
		}
	}
}

func (l *Library) addBookFromInput(input *bufio.Scanner) bool {
	id, ok := readLine(input, "ID: ")
	if !ok {
		return false
	}

	title, ok := readLine(input, "Title: ")
	if !ok {
		return false
	}

	author, ok := readLine(input, "Author: ")
	if !ok {
		return false
	}

	book := Book{ID: id, Title: title, Author: author}
	err := l.AddBook(book)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Book added.")
	}
	return true
}

func (l *Library) borrowBookFromInput(input *bufio.Scanner) bool {
	id, ok := readLine(input, "ID: ")
	if !ok {
		return false
	}

	err := l.BorrowBook(id)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Book borrowed.")
	}
	return true
}

func (l *Library) returnBookFromInput(input *bufio.Scanner) bool {
	id, ok := readLine(input, "ID: ")
	if !ok {
		return false
	}

	err := l.ReturnBook(id)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Book returned.")
	}
	return true
}

func (l *Library) printAvailableBooks() {
	books := l.ListAvailableBooks()
	if len(books) == 0 {
		fmt.Println("No books available.")
		return
	}

	for _, book := range books {
		fmt.Printf("%s | %s | %s\n", book.ID, book.Title, book.Author)
	}
}

func readLine(input *bufio.Scanner, prompt string) (string, bool) {
	fmt.Print(prompt)
	if !input.Scan() {
		return "", false
	}
	return strings.TrimSpace(input.Text()), true
}
