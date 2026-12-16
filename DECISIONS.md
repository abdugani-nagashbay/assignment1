# Decisions

## Question 1

In library/library.go, I use map[string]Book because every book has a unique ID. This makes finding books and checking duplicate IDs easier. In bank/bank.go, I use []Transaction because transactions need to be stored in order. Using a slice for books would require searching through the collection every time. Using a map for transactions would make keeping their original order more difficult.

## Question 2

The Deposit method in bank/bank.go needs a pointer receiver because it changes the balance and transaction history of the original account. A value receiver would only change a copy of the BankAccount struct. On December 14, I tested this by temporarily changing the receiver to a value receiver with AI assistance. TestBank failed because the deposit was not saved in the original account. After restoring the pointer receiver, all tests passed.

## Question 3

In company/company.go, the Employee interface contains the GetDetails() method. Both FullTimeEmployee and PartTimeEmployee implement this method. The Company struct stores both types in map[uint64]Employee. ListEmployees calls GetDetails() for every employee, and Go automatically uses the correct implementation. This allows different employee types to be handled through the same interface.

## Question 4

I would add an order []string field to the Library struct while keeping the existing Books map. AddBook would append each new book ID to this slice after checking for duplicates. ListAvailableBooks would loop through the slice and retrieve books from the map. BorrowBook and ReturnBook would continue updating the map without changing the order. This would preserve insertion order while keeping fast ID lookup.

## Question 5

I completed an AI-assisted self-check instead of a peer review. The review found unfinished menu actions, missing bank functionality and problems with input containing spaces. These issues were fixed, and the input handling was improved. On December 16, another review found problems with nil employees and invalid bank balances. After fixing these problems, the build, vet, tests and console checks passed. The improvements were saved in a new Git commit.

## Checkpoint – week 2 practice, 16.12.2026

Abdugani Nagashbay, SE-2506. On my own (no partner): I wrote my answers first and checked them against my own code.

### Summary

- Ping-pong: answered 3 card(s) (✓ 3, ~ 0, ✗ 0), asked or judged 3.
- Bug forecast (on my own): 3 of 3 symptoms forecast right.
- Change race: How many are out? – 3/3 tests in 7:05.
- Recall: 5 of 5 answers about my code exactly right.

### Official check (A1 handout)

| #   | Check                | Result | Note                                                                                                                                                     |
| --- | -------------------- | ------ | -------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1   | go run, menu, go vet | Passed | I ran go run . and opened all four sections of the main menu. Everything worked correctly. The go vet ./... command reported no errors.                  |
| 2   | Library errors       | Passed | I added a book with ID B1 twice. The program rejected the duplicate ID. I also tried to borrow X9 and received a book not found error.                   |
| 3   | Shapes 3-4-5         | Passed | I opened the Shapes section. The 3-4-5 triangle displayed an area of 6.00 and a perimeter of 12.00.                                                      |
| 4   | Bank edge cases      | Passed | The program rejected zero and negative deposits and withdrawals exceeding the balance. Only successful transactions appeared in the transaction history. |

- The clearest name, and why: CountBorrowed is a clear name because it describes exactly what the method does
- The least clear name, and why: The variable b in AddBook is not very descriptive. Using book instead would make the code easier to understand.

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

| Card                          | Req. | Topic             | Result | My prediction | Did what A1 asks |
| ----------------------------- | ---- | ----------------- | ------ | ------------- | ---------------- |
| x = append(x, …)              | B5   | Slices and append | ✓      | –             | –                |
| Remove one star               | B2   | Pointer receivers | ✓      | –             | –                |
| The star that does not matter | L3   | Pointer receivers | ✓      | –             | –                |

### Bug forecast – on my own

| Bug                    | My forecast                                                                                                                                                                                                       | What I saw                                                                                                                                                                                                                                              | Result |
| ---------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------ |
| Deposit loses its star | The deposit will appear successful, but the account balance will not increase because the method modifies a copy of the BankAccount. I will see this when I deposit money and check the balance in the Bank menu. | I deposited 500, and the program reported that the operation was completed. However, the balance remained 0.00. When I tried to withdraw 500, I received an insufficient balance error. The go vet command reported no errors. My forecast was correct. | ✓      |
| Wrong key              | The program will accept books with duplicate IDs because it checks the book title instead of the ID. I will see this when I try to add two books with the same ID in the Library menu.                            | I added two books with the same ID (101). Both books were accepted, but only Atomic Habits appeared in the list because the second book replaced the first one. The go vet command reported no errors. My forecast was correct.                         | ✓      |
| History lies           | A failed withdrawal will appear in the transaction history even if the account has insufficient funds. The balance will remain unchanged, but the history will contain an unsuccessful transaction.               | I tried to withdraw 500 from an account with a zero balance. The program returned an insufficient balance error, but the withdrawal still appeared in the transaction history. The balance remained 0.00, and go vet reported no errors.                | ✓      |

### Recall – my code from memory

| Question                                                                       | My answer                                                                                                       | Result |
| ------------------------------------------------------------------------------ | --------------------------------------------------------------------------------------------------------------- | ------ |
| The exact name and type of the field where BankAccount keeps its transactions. | Transactions []Transaction                                                                                      | ✓      |
| The exact error message when you borrow a book that does not exist.            | book %s not found (for example, book X9 not found).                                                             | ✓      |
| Which of your BankAccount methods have a pointer receiver?                     | Deposit() and Withdraw() use a pointer receiver (*BankAccount)                                                  | ✓      |
| How does your Shapes loop print the type name (Rectangle, Circle…)?            | It uses fmt.Sprintf("%T", figure) to get the type name and strings.TrimPrefix() to remove the "shapes." prefix. | ✓      |
| Key type and value type of the map in Company.                                 | Key type: uint64, value type: Employee (map[uint64]Employee).                                                   | ✓      |

### To revise before the Defence Quiz

- Nothing marked weak today.

### What I changed after the checkpoint

(Write it here after you fix things, then commit.)