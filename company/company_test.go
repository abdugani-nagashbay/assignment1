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

func TestCompanyRejectsTypedNil(t *testing.T) {
	var full *FullTimeEmployee
	var part *PartTimeEmployee
	for _, employee := range []Employee{full, part} {
		var c Company
		if err := c.AddEmployee(1, employee); err == nil {
			t.Fatalf("accepted typed nil employee %T", employee)
		}
		if len(c.Employees) != 0 {
			t.Fatal("rejected employee changed company")
		}
		c.ListEmployees()
	}
}

func TestZeroValueCompanyAcceptsPointerEmployee(t *testing.T) {
	var c Company
	employee := &FullTimeEmployee{ID: 1, Name: "Alex", MonthlySalary: 1000}
	if err := c.AddEmployee(1, employee); err != nil {
		t.Fatal(err)
	}
	if c.Employees[1] != employee {
		t.Fatal("valid pointer employee was not stored")
	}
}
