# Self-check — 2026-12-14

This is an AI-assisted self-check, not a classmate review. Initial inspection found four commits, no remote, uncommitted main/company edits, an empty bank implementation, placeholder menu routes and fmt.Scan input. Existing code was preserved and completed.

Executed: gofmt -w ., go build ./..., go vet ./..., go test ./..., go run ., git status --short and git log --oneline. Build and vet succeeded without diagnostics. Tests passed in library, shapes, company and bank. A temporary value receiver on Deposit made TestBank fail with `deposit state not saved`; after restoration all tests passed. The initial sandbox blocked Go cache writes and Git index writes; approved elevated reruns succeeded.

Console input covered all main-menu routes, invalid main choice, empty library, titles/authors with spaces, duplicate ID, missing borrow, repeated borrow/return, available list, empty history, zero/negative deposit, deposit 100, overdraft 101, negative withdrawal, withdrawals 40 and 60, balance 0, invalid amount abc, Back, Exit and EOF during book entry. Successful history was exactly Deposit 100, Withdraw 40, Withdraw 60. Unit tests additionally cover missing return, zero withdrawal, non-finite amounts, duplicate employee and zero/degenerate shapes.

Clearest name: ListAvailableBooks says both the action and filter. Least clear original name: p in Triangle.Area did not identify a semiperimeter; changed to semiperimeter. The parameter e in Company.AddEmployee is still short, but its scope and Employee type clarify its role.

## Functional matrix

| Requirement ID | Status | File | Function | Test result |
|---|---|---|---|---|
| L1 | PASS | library/library.go | Book | TestLibrary creates all book state |
| L2 | PASS | library/library.go | NewLibrary | empty map works |
| L3 | PASS | library/library.go | AddBook | duplicate rejected |
| L4 | PASS | library/library.go | BorrowBook | missing/repeated rejected |
| L5 | PASS | library/library.go | ReturnBook | missing/repeated rejected |
| L6 | PASS | library/library.go | ListAvailableBooks | borrowed excluded, empty checked |
| L7 | PASS | library/library.go | Run | real menu input and Back |
| S1 | PASS | shapes/shapes.go | Shape | four values satisfy interface |
| S2 | PASS | shapes/shapes.go | Area, Perimeter | four formulas checked |
| S3 | PASS | shapes/shapes.go | Run | four examples, two decimal places |
| C1 | PASS | company/company.go | Employee | interface calls tested |
| C2 | PASS | company/company.go | GetDetails | monthly and hourly pay checked |
| C3 | PASS | company/company.go | NewCompany | both kinds stored in map |
| C4 | PASS | company/company.go | AddEmployee | duplicate rejected |
| C5 | PASS | company/company.go | ListEmployees | output run, no type switch |
| B1 | PASS | bank/bank.go | BankAccount | state inspected by TestBank |
| B2 | PASS | bank/bank.go | Deposit | positive accepted, invalid rejected |
| B3 | PASS | bank/bank.go | Withdraw | overdraft rejected, full balance allowed |
| B4 | PASS | bank/bank.go | GetBalance | 100 then 0 checked |
| B5 | PASS | bank/bank.go | Deposit, Withdraw | ordered history, failures excluded |
| B6 | PASS | bank/bank.go | Run | all actions and Back exercised |

## Rubric readiness

Library 20, Shapes 20, Company 20 and Bank 20: all listed functional checks pass; only an instructor can award points. Explanation 10: five draft answers and real experiment supplied, student review required. Git process 10: at least five meaningful commits now exist, self-check recorded, but all work observed is on one real day, so this category is not fully satisfied.

## Remaining submission work

Supply a verified GitHub username/remote, then update go.mod and internal imports to github.com/USERNAME/assignment1 and rerun checks. On a later real calendar day, review this project yourself, make a useful correction or documentation clarification based on your findings, test it and commit with the actual date. Do not backdate or create an empty commit. Supply the student's actual NameSurname for the final archive. Archive must have top-level assignment1/, include .git, and exclude DEFENCE_PREPARATION.md, temporary files, binaries and the archive itself. The checkout folder name GoPractice need not change if the archive has the required root.
