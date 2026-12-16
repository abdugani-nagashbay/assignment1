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