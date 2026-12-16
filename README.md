# Assignment 1 – Go Basics

A standard-library console project for Advanced Programming 1. Data lives in memory. Enter one answer per line. Library and Bank start a new session each time they are opened; Shapes and Company print a demonstration and return automatically.

## Structure

```text
assignment1/ (the current checkout is named GoPractice)
  .git/
  go.mod
  main.go
  library/library.go, library_test.go
  shapes/shapes.go, shapes_test.go
  company/company.go, company_test.go
  bank/bank.go, bank_test.go
  internal/console/console.go
  README.md
  DECISIONS.md
  AI_USAGE.md
  CHECKPOINT.md
```

DEFENCE_PREPARATION.md is personal study material and must be excluded from submission.

## Run and check

Install Go matching go.mod, open the project directory, then run:

```sh
gofmt -w .
go build ./...
go vet ./...
go test ./...
go run .
git status
git log --oneline
```

The main menu offers `1. Library`, `2. Shapes`, `3. Company`, `4. Bank`, `0. Exit`. Library and Bank use `0. Back`. Invalid choices are rejected. EOF exits without looping. Titles and names can contain spaces because input uses a shared line scanner.

## Exercises and actual example results

Library uses a map keyed by book ID. Add, borrow, return and list available books; duplicate IDs and invalid state changes return errors. Example input lines: `1`, `1`, `b1`, `Go Programming`, `Alan A Writer`, `4`, `0`, `0`. Relevant output:

```text
ID: Title: Author: Book added.
b1 | Go Programming | Alan A Writer
```

Shapes uses four implementations of Shape in a slice. Input `2`, `0` prints:

```text
Rectangle  area: 12.00 perimeter: 14.00
Circle     area: 3.14 perimeter: 6.28
Square     area: 4.00 perimeter: 8.00
Triangle   area: 6.00 perimeter: 12.00
```

Company stores both employee kinds behind Employee and calls GetDetails. Input `3`, `0` prints these lines (map order can vary):

```text
ID: 1, Name: Abdugani, Monthly salary: 300000.00
ID: 2, Name: Ali, Total salary: 160000.00
Error: employee with ID 1 already exists
```

Bank validates finite positive amounts, changes the balance and appends only successful transactions. Example input: `4`, `1`, `100`, `2`, `40`, `2`, `60`, `3`, `4`, `0`, `0`. Relevant output:

```text
Balance: 0.00
Deposit: 100.00
Withdraw: 40.00
Withdraw: 60.00
```

Concepts: packages, structs, maps, slices, append, methods, pointer and value receivers, interfaces, polymorphism, constructors, errors, loops and switch. Triangle uses math.Sqrt and a semiperimeter; Circle uses math.Pi.

## Submission limitations

Author: Abdugani Nagashbay. Module: `github.com/abdugani-nagashbay/assignment1`, using the GitHub username supplied by the owner. The project has not been published and no remote was added. The history includes the eight original commits across 2026-12-14 and 2026-12-16 plus the final module/submission commit.

Submission archive: Assignment1_AbduganiNagashbay.zip, with top-level assignment1/ and the complete .git directory. DEFENCE_PREPARATION.md, executables and temporary files are excluded from the working files in the archive. Because Git history is preserved, previously committed files remain recoverable from .git.

Build, vet and tests pass. The 21-item functional matrix in CHECKPOINT.md was reviewed, but the original assignment text is not available for independent comparison. DECISIONS.md remains an AI-assisted draft that the student must read, understand and personalize before submission.
