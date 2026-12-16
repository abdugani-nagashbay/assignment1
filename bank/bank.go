package bank

import (
	"fmt"
	"github.com/abdugani-nagashbay/assignment1/internal/console"
	"math"
	"strconv"
)

type Transaction struct {
	Kind   string
	Amount float64
}

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []Transaction
}

func validAmount(amount float64) bool {
	return amount > 0 && !math.IsNaN(amount) && !math.IsInf(amount, 0)
}

func validBalance(balance float64) bool {
	return balance >= 0 && !math.IsNaN(balance) && !math.IsInf(balance, 0)
}

func (a *BankAccount) Deposit(amount float64) error {
	if !validBalance(a.Balance) {
		return fmt.Errorf("balance must be non-negative and finite")
	}
	if !validAmount(amount) || math.IsInf(a.Balance+amount, 0) {
		return fmt.Errorf("deposit must be positive and finite")
	}
	a.Balance += amount
	// Save the returned slice header after append.
	a.Transactions = append(a.Transactions, Transaction{"Deposit", amount})
	return nil
}

func (a *BankAccount) Withdraw(amount float64) error {
	if !validBalance(a.Balance) {
		return fmt.Errorf("balance must be non-negative and finite")
	}
	if !validAmount(amount) {
		return fmt.Errorf("withdrawal must be positive and finite")
	}
	if amount > a.Balance {
		return fmt.Errorf("insufficient balance")
	}
	a.Balance -= amount
	a.Transactions = append(a.Transactions, Transaction{"Withdraw", amount})
	return nil
}

func (a BankAccount) GetBalance() float64 { return a.Balance }

func Run() {
	account := BankAccount{AccountNumber: "001", HolderName: "Student"}
	for {
		fmt.Println("\n=== Bank ===\n1. Deposit\n2. Withdraw\n3. Balance\n4. Transaction history\n0. Back")
		choice, ok := console.Read("Choose: ")
		if !ok {
			return
		}
		switch choice {
		case "1", "2":
			input, ok := console.Read("Amount: ")
			if !ok {
				return
			}
			amount, err := strconv.ParseFloat(input, 64)
			if err != nil {
				fmt.Println("Error: invalid amount")
				continue
			}
			if choice == "1" {
				err = account.Deposit(amount)
			} else {
				err = account.Withdraw(amount)
			}
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Operation completed.")
			}
		case "3":
			fmt.Printf("Balance: %.2f\n", account.GetBalance())
		case "4":
			if len(account.Transactions) == 0 {
				fmt.Println("No transactions.")
			}
			for _, transaction := range account.Transactions {
				fmt.Printf("%s: %.2f\n", transaction.Kind, transaction.Amount)
			}
		case "0":
			return
		default:
			fmt.Println("Invalid choice")
		}
	}
}
