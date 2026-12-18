package company

import "fmt"

type Employee interface {
	GetDetails() string
}

type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

func (e FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("FullTime #%d %s (salary: %.2f)", e.ID, e.Name, e.MonthlySalary)
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (e PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf("PartTime #%d %s (pay: %.2f)", e.ID, e.Name, e.HourlyRate*e.HoursWorked)
}

type Company struct {
	employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{employees: make(map[uint64]Employee)}
}

func (c *Company) AddEmployee(id uint64, e Employee) error {
	if _, exists := c.employees[id]; exists {
		return fmt.Errorf("employee %d already exists", id)
	}
	c.employees[id] = e
	return nil
}

func (c *Company) ListEmployees() {
	for _, e := range c.employees {
		fmt.Println(e.GetDetails())
	}
}

func RunDemo() {
	comp := NewCompany()
	_ = comp.AddEmployee(1, FullTimeEmployee{ID: 1, Name: "Alex", MonthlySalary: 3000})
	_ = comp.AddEmployee(2, PartTimeEmployee{ID: 2, Name: "Dana", HourlyRate: 25, HoursWorked: 40})
	comp.ListEmployees()
}
