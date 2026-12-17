package library

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func RunMenu() {
	lib := NewLibrary()
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("\n=== Library ===")
		fmt.Println("1. Add book")
		fmt.Println("2. Borrow book")
		fmt.Println("3. Return book")
		fmt.Println("4. List available books")
		fmt.Println("0. Back")
		fmt.Print("Enter your choice: ")

		if !scanner.Scan() {
			return
		}
		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			var book Book

			fmt.Print("Enter book ID: ")
			if !scanner.Scan() {
				return
			}
			book.ID = strings.TrimSpace(scanner.Text())

			fmt.Print("Enter book title: ")
			if !scanner.Scan() {
				return
			}
			book.Title = strings.TrimSpace(scanner.Text())

			fmt.Print("Enter book author: ")
			if !scanner.Scan() {
				return
			}
			book.Author = strings.TrimSpace(scanner.Text())

			err := lib.AddBook(book)

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book added successfully!")
			}

		case "2":
			fmt.Print("Enter book ID: ")
			if !scanner.Scan() {
				return
			}
			id := strings.TrimSpace(scanner.Text())

			err := lib.BorrowBook(id)

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed successfully!")
			}

		case "3":
			fmt.Print("Enter book ID: ")
			if !scanner.Scan() {
				return
			}
			id := strings.TrimSpace(scanner.Text())

			err := lib.ReturnBook(id)

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book returned successfully!")
			}

		case "4":
			books := lib.ListAvailableBooks()

			if len(books) == 0 {
				fmt.Println("No available books.")
			} else {
				fmt.Println("\nAvailable books:")

				for _, book := range books {
					fmt.Printf("ID: %s | Title: %s | Author: %s\n",
						book.ID, book.Title, book.Author)
				}
			}

		case "0":
			return

		default:
			fmt.Println("Invalid choice")
		}
	}
}
