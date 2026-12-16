package company

import (
	"fmt"
	"reflect"
)

type Employee interface {
	GetDetails() string
}

type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

func (e FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf(
		"ID: %d, Name: %s, Monthly salary: %.2f",
		e.ID, e.Name, e.MonthlySalary,
	)
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (e PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf(
		"ID: %d, Name: %s, Total salary: %.2f",
		e.ID, e.Name, e.HourlyRate*e.HoursWorked,
	)
}

type Company struct {
	Employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{
		Employees: make(map[uint64]Employee),
	}
}

func (c *Company) AddEmployee(id uint64, e Employee) error {
	if e == nil {
		return fmt.Errorf("employee is required")
	}
	// An interface containing a nil pointer is not itself nil.
	value := reflect.ValueOf(e)
	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Ptr, reflect.Slice:
		if value.IsNil() {
			return fmt.Errorf("employee is required")
		}
	}
	if c.Employees == nil {
		c.Employees = make(map[uint64]Employee)
	}
	if _, exists := c.Employees[id]; exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}

	c.Employees[id] = e
	return nil
}

func (c *Company) ListEmployees() {
	for _, employee := range c.Employees {
		fmt.Println(employee.GetDetails())
	}
}

func Run() {
	company := NewCompany()

	err := company.AddEmployee(1, FullTimeEmployee{
		ID:            1,
		Name:          "Abdugani",
		MonthlySalary: 300000,
	})

	if err != nil {
		fmt.Println("Error:", err)
	}

	err = company.AddEmployee(2, PartTimeEmployee{
		ID:          2,
		Name:        "Ali",
		HourlyRate:  2000,
		HoursWorked: 80,
	})

	if err != nil {
		fmt.Println("Error:", err)
	}

	fmt.Println("\n=== Company ===")
	company.ListEmployees()
	if err := company.AddEmployee(1, FullTimeEmployee{ID: 1}); err != nil {
		fmt.Println("Error:", err)
	}
}
