package bank

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func RunMenu() {
	account := BankAccount{
		AccountNumber: "ACC001",
		HolderName:    "Balnur",
		Balance:       0,
		Transactions:  []string{},
	}

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("\n Bank Account ")
		fmt.Println("1. Deposit")
		fmt.Println("2. Withdraw")
		fmt.Println("3. Balance")
		fmt.Println("4. Transaction history")
		fmt.Println("0. Back")
		fmt.Print("Enter your choice: ")

		if !scanner.Scan() {
			return
		}

		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			fmt.Print("Enter deposit amount: ")

			if !scanner.Scan() {
				return
			}

			amount, err := strconv.ParseFloat(
				strings.TrimSpace(scanner.Text()), 64)

			if err != nil {
				fmt.Println("Invalid amount")
				continue
			}

			if err := account.Deposit(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Deposit successful!")
			}

		case "2":
			fmt.Print("Enter withdrawal amount: ")

			if !scanner.Scan() {
				return
			}

			amount, err := strconv.ParseFloat(
				strings.TrimSpace(scanner.Text()), 64)

			if err != nil {
				fmt.Println("Invalid amount")
				continue
			}

			if err := account.Withdraw(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Withdrawal successful!")
			}

		case "3":
			fmt.Printf("Current balance: %.2f\n",
				account.GetBalance())

		case "4":
			fmt.Println("\n Transaction History ")

			if len(account.Transactions) == 0 {
				fmt.Println("No transactions yet.")
			} else {
				for i, transaction := range account.Transactions {
					fmt.Printf("%d. %s\n", i+1, transaction)
				}
			}

		case "0":
			return

		default:
			fmt.Println("Invalid choice")
		}
	}
}
