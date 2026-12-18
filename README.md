# Assignment 1 – Go Basics

**Student:** Balnur Oraztay  
**Group:** SE-2524  
**Course:** Advanced Programming 1

## Project Description

This project is a console application written in Go. It consists of four exercises that demonstrate structs, maps, slices, methods, interfaces, and error handling.

## Project Structure

- `main.go` – Main menu
- `library/` – Library Management System
- `shapes/` – Geometry and Shape Interface
- `company/` – Employee Management System
- `bank/` – Bank Account System
- `DECISIONS.md` – Design decisions and checkpoint report
- `AI_USAGE.md` – AI usage information
- `go.mod` – Go module configuration

## How to Run

Open the terminal in the project directory and run:

```bash
go run .
```

To check the code for potential issues, run:

```bash
go vet ./...
```

## Main Menu

```text
1. Library
2. Shapes
3. Company
4. Bank
0. Exit
```

## Exercise 1 – Library Management System

The Library system allows users to add, borrow, return, and list available books. Books are stored in a map using their unique IDs.

### Sample Session

```text
1. Add Book
2. Borrow Book
3. Return Book
4. List Available Books
0. Back

Add book:
ID: B1
Title: The Little Prince
Author: Antoine de Saint-Exupery

Borrow book:
ID: B1

Return book:
ID: B1

Available books:
B1 – The Little Prince
```

## Exercise 2 – Shapes

This exercise uses the Shape interface to calculate the area and perimeter of rectangles, circles, squares, and triangles. The triangle area is calculated using Heron's formula.

### Sample Output

```text
Rectangle: Area = 12.00, Perimeter = 14.00
Circle: Area = 3.14, Perimeter = 6.28
Square: Area = 4.00, Perimeter = 8.00
Triangle: Area = 6.00, Perimeter = 12.00
```

## Exercise 3 – Employee Management System

The Company system stores full-time and part-time employees using the Employee interface and a map. Duplicate employee IDs are not allowed.

### Sample Output

```text
Employee Management System

ID: 1, Name: Balnur, Salary: 4000.00
ID: 2, Name: Aiym, Salary: 2100.00
```

The order of employees may vary because they are stored in a map.

## Exercise 4 – Bank Account System

The Bank system allows users to deposit money, withdraw money, check the balance, and view transaction history. Invalid transactions are rejected.

### Sample Session

```text
1. Deposit
2. Withdraw
3. Balance
4. Transaction history
0. Back

Enter your choice: 1
Enter deposit amount: 100
Deposit successful!

Enter your choice: 2
Enter withdrawal amount: 40
Withdrawal successful!

Enter your choice: 3
Current balance: 60.00

Enter your choice: 4

Transaction History
1. Deposit: 100.00
2. Withdrawal: 40.00
```

## Technologies Used

- Go
- Git
- GoLand