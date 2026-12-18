package main

import (
	"bufio"
	"os"
	"github.com/satiristica/assignment1/library"
)

func main() {
	input := bufio.NewScanner(os.Stdin)
	lib := library.NewLibrary()
	lib.RunMenu(input)
}
