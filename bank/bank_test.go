package bank

import (
	"math"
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
