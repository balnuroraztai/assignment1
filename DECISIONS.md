# DECISIONS – Assignment 1

**Student:** Balnur Oraztay  
**Group:** SE-2524

## 1. Why did I use a map in Library and a slice in Bank?

I used a map in the Library because each book has a unique ID. A map makes it easy to find a book and check for duplicate IDs. I used a slice in the Bank because transactions need to be stored in chronological order. Using a slice in the Library would require searching through all books, while a map in the Bank would not preserve the order of transactions.

## 2. Why did I use pointer receivers?

I used a pointer receiver in the Deposit method because it changes the balance and transaction history of the bank account. A value receiver would modify only a copy of the account. The original balance would not change. I checked this by depositing money and displaying the updated balance using GetBalance().

## 3. How does ListEmployees() work with different employee types?

The Company stores employees in a map with the Employee interface as its value type. Both FullTimeEmployee and PartTimeEmployee implement the GetDetails() method. When ListEmployees() calls GetDetails(), Go uses the method of the actual employee type. This allows different employee types to be stored and displayed together.

## 4. How would I list available books in insertion order?

I would add a field called BookOrder with the type []string to the Library struct. The AddBook() method would append each successfully added book ID to this slice. The ListAvailableBooks() method would iterate through BookOrder and find each book in the map. It would return only books that are not borrowed, while preserving their insertion order.

## 5. Checkpoint and feedback

I participated in the Week 2 checkpoint on December 18, 2026. I completed the official requirements check as a self-check. All required checks passed. The variable c in the Company menu was identified as unclear. After the checkpoint, I renamed it to company and simplified the GetDetails() methods and error handling to improve code readability.

---
## Checkpoint – week 2 practice, 18.12.2026

Balnur, SE-2524. Reviewer: Aiym.

### Summary

- Ping-pong: answered 2 card(s) (✓ 2, ~ 0, ✗ 0), asked or judged 4.
- Sabotage: found the bug in 0:40, 0 hint(s) – Deposit loses its star.
- Recall: 5 of 5 answers about my code exactly right.

### Official check (A1 handout)

| #   | Check                | Result | Note                                                                                                                             |
| --- | -------------------- | ------ | -------------------------------------------------------------------------------------------------------------------------------- |
| 1   | go run, menu, go vet | Passed | All menu options work, and go vet reports no issues                                                                              |
| 2   | Library errors       | Passed | Duplicate book IDs are rejected, and borrowing a nonexistent book returns an error                                               |
| 3   | Shapes 3-4-5         | Passed | The 3-4-5 triangle has an area of 6.00 and a perimeter of 12.00                                                                  |
| 4   | Bank edge cases      | Passed | A deposit of 0 and a withdrawal of 150 with a balance of 100 were rejected. The history shows only the successful deposit of 100 |

- The clearest name, and why: BorrowBook – the name clearly describes what the method does
- The least clear name, and why: The variable c in RunMenu is not very clear because it does not describe what it represents

#### Requirements sweep

| ID  | Requirement                                                                       | Result | Note |
| --- | --------------------------------------------------------------------------------- | ------ | ---- |
| P1  | Four lowercase packages; only main.go has package main                            | OK     | –    |
| P2  | go run . works and go vet ./... is clean                                          | OK     | –    |
| L1  | Book has ID (string), Title, Author, IsBorrowed (bool)                            | OK     | –    |
| L2  | Library keeps a map[string]Book; NewLibrary() *Library makes the map              | OK     | –    |
| L3  | AddBook refuses a duplicate ID                                                    | OK     | –    |
| L4  | BorrowBook refuses a missing or already borrowed book                             | OK     | –    |
| L5  | ReturnBook refuses a missing or not borrowed book                                 | OK     | –    |
| L6  | ListAvailableBooks shows only books that are not borrowed                         | OK     | –    |
| L7  | Menu: Add, Borrow, Return, List available, Back                                   | OK     | –    |
| S1  | Shape interface with Area() and Perimeter() (float64)                             | OK     | –    |
| S2  | Rectangle, Circle, Square, Triangle implement Shape; triangle uses Heron          | OK     | –    |
| S3  | One []Shape loop prints type, area, perimeter with 2 decimals                     | OK     | –    |
| C1  | Employee interface with GetDetails() string                                       | OK     | –    |
| C2  | FullTimeEmployee and PartTimeEmployee both implement Employee                     | OK     | –    |
| C3  | Company keeps map[uint64]Employee; NewCompany() *Company                          | OK     | –    |
| C4  | AddEmployee refuses a duplicate ID                                                | OK     | –    |
| C5  | ListEmployees prints the details of every employee                                | OK     | –    |
| B1  | BankAccount has AccountNumber, HolderName, Balance (float64), a transaction slice | OK     | –    |
| B2  | Deposit refuses 0 and negative amounts                                            | OK     | –    |
| B3  | Withdraw refuses 0, negative and more than the balance                            | OK     | –    |
| B4  | GetBalance() returns the balance                                                  | OK     | –    |
| B5  | Only successful operations go into the history                                    | OK     | –    |
| B6  | Menu: Deposit, Withdraw, Balance, Transaction history, Back                       | OK     | –    |

### Fix before Sunday 23:59

Nothing found in class.

### Ping-pong cards I answered

| Card                     | Req. | Topic                 | Result | My prediction     | Did what A1 asks |
| ------------------------ | ---- | --------------------- | ------ | ----------------- | ---------------- |
| Same employee twice      | C4   | Maps                  | ✓      | Done              | –                |
| A book that is not there | L4   | Errors and edge cases | ✓      | book X9 not found | –                |

### Recall – my code from memory

| Question                                                                       | My answer                                          | Result |
| ------------------------------------------------------------------------------ | -------------------------------------------------- | ------ |
| The exact name and type of the field where BankAccount keeps its transactions. | Transactions                                       | ✓      |
| The exact error message when you borrow a book that does not exist.            | book X9 not found                                  | ✓      |
| Which of your BankAccount methods have a pointer receiver?                     | Deposit() and Withdraw()                           | ✓      |
| How does your Shapes loop print the type name (Rectangle, Circle…)?            | Using the %T format specifier in fmt.Printf()      | ✓      |
| Key type and value type of the map in Company.                                 | Key: uint64, Value: Employee — map[uint64]Employee | ✓      |

### To revise before the Defence Quiz

- Nothing marked weak today.

### What I changed after the checkpoint

I renamed the variable `c` to `company` in `RunMenu()`. I also simplified the `GetDetails()` methods and error handling to make the code easier to read and understand.
