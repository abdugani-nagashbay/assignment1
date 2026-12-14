package company

import (
	"strings"
	"testing"
)

func TestCompany(t *testing.T) {
	c := NewCompany()
	c.ListEmployees()
	full := FullTimeEmployee{1, "Alex Smith", 1000}
	part := PartTimeEmployee{2, "Sam Jones", 10, 20}
	if c.AddEmployee(1, full) != nil || c.AddEmployee(2, part) != nil || c.AddEmployee(1, part) == nil {
		t.Fatal("add employee")
	}
	if len(c.Employees) != 2 || !strings.Contains(c.Employees[1].GetDetails(), "1000.00") || !strings.Contains(c.Employees[2].GetDetails(), "200.00") {
		t.Fatal("polymorphic details")
	}
	if c.AddEmployee(3, nil) == nil {
		t.Fatal("nil employee")
	}
	c.ListEmployees()
}
