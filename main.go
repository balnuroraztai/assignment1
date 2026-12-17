package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/balnuroraztai/assignment1/bank"
	"github.com/balnuroraztai/assignment1/company"
	"github.com/balnuroraztai/assignment1/library"
	"github.com/balnuroraztai/assignment1/shapes"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	lib := library.NewLibrary()

	account := &bank.BankAccount{
		AccountNumber: "ACC001",
		HolderName:    "Balnur",
		Balance:       0,
	}

	for {
		fmt.Println("\n Assignment 1 ")
		fmt.Println("1. Library")
		fmt.Println("2. Shapes")
		fmt.Println("3. Company")
		fmt.Println("4. Bank")
		fmt.Println("0. Exit")
		fmt.Print("Enter your choice: ")

		if !scanner.Scan() {
			return
		}

		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			library.RunMenu(lib, scanner)
		case "2":
			shapes.RunMenu()
		case "3":
			company.RunMenu()
		case "4":
			bank.RunMenu(account, scanner)
		case "0":
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Invalid choice")
		}
	}
}
