package bank

import (
	"math"
	"reflect"
	"strconv"
	"testing"
)

func TestBank(t *testing.T) {
	a := BankAccount{}
	for _, amount := range []float64{0, -1, math.NaN(), math.Inf(1)} {
		if a.Deposit(amount) == nil || a.Withdraw(amount) == nil {
			t.Fatal("invalid amount accepted")
		}
	}
	if a.Deposit(100) != nil || a.GetBalance() != 100 || len(a.Transactions) != 1 {
		t.Fatal("deposit state not saved")
	}
	if a.Withdraw(101) == nil || a.GetBalance() != 100 || len(a.Transactions) != 1 {
		t.Fatal("failed operation changed state")
	}
	if a.Withdraw(40) != nil || a.Withdraw(60) != nil || a.GetBalance() != 0 {
		t.Fatal("withdraw balance")
	}
	if len(a.Transactions) != 3 || a.Transactions[0].Kind != "Deposit" || a.Transactions[1].Amount != 40 || a.Transactions[2].Kind != "Withdraw" {
		t.Fatal("history")
	}
}

func TestInvalidBalanceDoesNotChangeAccount(t *testing.T) {
	for _, balance := range []float64{math.NaN(), math.Inf(1), math.Inf(-1), -1} {
		for _, operation := range []string{"deposit", "withdraw"} {
			t.Run(operation+"/"+strconv.FormatFloat(balance, 'g', -1, 64), func(t *testing.T) {
				a := BankAccount{Balance: balance, Transactions: []Transaction{{"Deposit", 10}}}
				before := append([]Transaction(nil), a.Transactions...)
				var err error
				if operation == "deposit" {
					err = a.Deposit(1)
				} else {
					err = a.Withdraw(1)
				}
				if err == nil {
					t.Fatal("accepted operation on invalid balance")
				}
				if math.Float64bits(a.Balance) != math.Float64bits(balance) || !reflect.DeepEqual(a.Transactions, before) {
					t.Fatal("failed operation changed balance or history")
				}
			})
		}
	}
}

func TestDepositOverflowDoesNotChangeAccount(t *testing.T) {
	a := BankAccount{Balance: math.MaxFloat64}
	if err := a.Deposit(math.MaxFloat64); err == nil {
		t.Fatal("accepted overflowing deposit")
	}
	if a.Balance != math.MaxFloat64 || len(a.Transactions) != 0 {
		t.Fatal("overflow changed balance or history")
	}
}
