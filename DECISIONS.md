# Decisions — student review draft

These answers were prepared with AI assistance. Check every statement and rewrite them in your own words before submission.

## Question 1

Library in library/library.go uses map[string]Book to look up a book by its unique ID. BankAccount in bank/bank.go uses []Transaction because operations form a growing sequence and can repeat. A slice of books would require a search for each ID and a separate duplicate check. A map of transactions would need artificial keys and extra ordering logic to reproduce history. TestLibrary checks duplicate IDs, while TestBank checks the three successful entries in order.

## Question 2

BankAccount.Deposit in bank/bank.go needs a pointer receiver to save Balance and the Transactions slice header on the original account. With a value receiver, these fields change only on a copied struct, even though a slice can share its underlying array. In a real temporary experiment on 2026-12-14, I replaced only the Deposit receiver with a value receiver and ran go test ./bank -run TestBank -count=1. TestBank failed with “deposit state not saved” after depositing 100 into an empty account. I restored the pointer receiver and go test ./... passed again. Library map contents can change even through a copied map header, so that is not the best example of why a pointer is required.

## Question 3

company/company.go defines Employee with GetDetails() string. FullTimeEmployee and PartTimeEmployee both supply this method, so both satisfy Employee implicitly. Company.Employees stores interface values in map[uint64]Employee. ListEmployees calls employee.GetDetails(), and Go chooses the method of the stored concrete value. TestCompany checks monthly pay 1000.00 and part-time pay 200.00 without type switches in ListEmployees.

## Question 4 — description only

I would keep Books for ID lookup and add an order []string field to Library. AddBook would append the ID only after validation and the duplicate check succeed. ListAvailableBooks would walk order, look up each book in Books, and include only books that are not borrowed. BorrowBook and ReturnBook would still update the map without changing order. This adds memory for IDs but keeps fast lookup and insertion order; this change has not been implemented.

## Question 5 — self-check, no peer review

No real peer review was supplied, so the checkpoint is explicitly a self-check. The initial code had an unused Company import, placeholder menu actions, an empty Bank package and token-based input that split book titles at spaces. I connected all exercises, completed Bank and replaced input with a shared line scanner that handles EOF. Tests and real menu runs checked duplicates, missing books, the 3-4-5 triangle, rejected bank operations and successful-only history. During review I also expanded Triangle's local name from p to semiperimeter and removed the package prefix from printed shape names. The repeat AI-assisted review on 2026-12-16 fixed typed-nil employee acceptance and bank operations on invalid balances, strengthened tests, and passed build, vet, tests and console checks. Its meaningful commit supplies the second real Git day. The owner supplied the username abdugani-nagashbay, and the final module is github.com/abdugani-nagashbay/assignment1. No GitHub publication was requested or performed.
