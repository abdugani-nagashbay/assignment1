# Final submission check - 2026-12-16

Author: Abdugani Nagashbay. The owner supplied GitHub username abdugani-nagashbay. Module and all local imports now use github.com/abdugani-nagashbay/assignment1. No remote was added and nothing was published to GitHub.

Final checks after the module change: gofmt -w ., go build ./..., go vet ./..., go test ./... all succeeded. All four exercise test packages passed. No extra functionality was added. README.md, DECISIONS.md and AI_USAGE.md were reviewed and updated.

The existing 21-item functional matrix (L1-L7, S1-S3, C1-C5, B1-B6) was checked against the code and tests. All listed checks pass. The original assignment document is not present, so exact correspondence of this matrix to the original 21 requirements cannot be independently confirmed. No peer review was supplied. DECISIONS.md remains a draft for the student's review and personalization.

All eight original commits are preserved unchanged; one new commit records module and submission documentation changes. The ZIP is named Assignment1_AbduganiNagashbay.zip and contains a top-level assignment1/ directory, source/tests/docs, and the complete hidden .git directory. Working files exclude DEFENCE_PREPARATION.md, .exe files, temporary files and the ZIP itself. Git history still contains previously committed documents, as required by preservation of all original commits. The omitted tracked defence document will appear deleted in git status in an extracted submission, but is retained in the source checkout.

Archive checks after creation: compare every archived file against the source, check required/forbidden entries, extract and verify git fsck, exact original commit hashes and nine-commit history. Final results are reported with the full archive path. Earlier sections below are dated historical records; their pending naming/archive items are superseded by this section.

---

# Repeat self-check - 2026-12-16

Repeated AI-assisted self-check of all four exercises on the real system date, 2026-12-16 (+05:00). This is not peer review. The initial working tree was clean. The requested git log command showed seven existing commits, all dated 2026-12-14; HEAD was 46c8491.

## Findings and corrections

- Company: an Employee interface containing a nil *FullTimeEmployee or *PartTimeEmployee passed the old e == nil check and could panic in ListEmployees. Added a nil-value check before storing the employee. Regression tests reject both pointer types without changing the map and verify that a valid pointer works with a zero-value Company.
- Bank: Balance is exported, so callers can supply NaN, infinity or a negative value. Previously, deposits into NaN/negative balances and withdrawals from NaN/+Inf could succeed and append invalid transactions. Both operations now reject invalid starting balances before mutation. Tests check all four invalid balances for both operations and compare unchanged balance bits and transaction contents. A separate test checks deposit overflow without state changes.
- Shapes: the previous Abs(actual-expected) > tolerance assertion silently accepted NaN. Assertions now require the difference to be within tolerance, with actual/expected values in failure messages.
- Library: added separate whitespace-only ID/title/author cases, zero-value initialization, and a check that a duplicate cannot replace the original book. No production Library defect was found.

Before the production fixes, go test ./... failed in TestCompanyRejectsTypedNil and four TestInvalidBalanceDoesNotChangeAccount subtests (deposit/NaN, withdraw/NaN, withdraw/+Inf, deposit/-1). After the fixes, all tests pass.

## Actual verification results

| Exercise | Repeat self-check result |
|---|---|
| Library | PASS: add/list, spaces in title/author, duplicate/missing ID, repeated borrow/return, available-book filtering, blank fields and zero-value map |
| Shapes | PASS: Rectangle 12/14, Circle pi/2pi, Square 4/8, Triangle 6/12; existing zero/degenerate cases; console output for all four shapes |
| Company | PASS: both employee types and salary output, duplicate rejection, nil and typed-nil rejection, valid pointer and zero-value map |
| Bank | PASS: successful deposit/withdrawals, overdraft, zero/negative/non-finite amounts, invalid balance and overflow rejection, unchanged state on failure, ordered successful-only history |

Executed successfully: gofmt -w ., go build ./..., go vet ./..., go test ./.... Build and vet exited 0 without diagnostics; all four exercise test packages passed. The root package and internal/console have no unit test files. gofmt -l . returned no files; git diff --check found no whitespace errors. The sandbox initially denied access to Go's system build cache; approved elevated reruns succeeded.

Console checks used a temporary executable built with go build -o .selfcheck.exe .; it was removed after checking output. A scripted run asserted all four routes, invalid main choice, Library error handling, Company salaries, Shapes results, empty bank history, invalid text/NaN/zero/negative amounts, overdraft and final balance 0. Successful history was exactly Deposit 100, Withdraw 40, Withdraw 60. Separate runs confirmed clean EOF during book entry and bank amount entry. Back and Exit also passed.

## Git requirement

The seven meaningful commits from 2026-12-14 are preserved. Today's commit includes the code corrections, regression tests and review evidence above. With that commit, history contains eight commits across two real dates, 2026-12-14 and 2026-12-16, satisfying the minimum of five commits across two days. No dates were overridden and no empty commit was used. The final commit hash, date counts and clean working tree are checked after committing and reported in the task result.

## Remaining submission work

The Git history requirement is addressed by today's commit. A verified GitHub username/remote and the student's actual NameSurname are still required for repository naming and final archive preparation. The existing module remains assignment1; these unrelated submission tasks were not performed. Review the AI-assisted explanations before submission. The archive must have top-level assignment1/, include .git, and exclude DEFENCE_PREPARATION.md, temporary files, binaries and the archive itself.

---

The following is the historical 2026-12-14 review. Its one-day Git status describes that earlier date, before today's repeat check.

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
