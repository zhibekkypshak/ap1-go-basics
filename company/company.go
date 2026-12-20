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

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}
type Company struct {
	employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{
		employees: make(map[uint64]Employee),
	}
}

func (c *Company) AddEmployee(id uint64, e Employee) error {
	if _, exists := c.employees[id]; exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}
	c.employees[id] = e
	return nil
}

func (e FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Full-time | ID: %d | Name: %s | Monthly salary: %.2f", e.ID, e.Name, e.MonthlySalary)
}

func (e PartTimeEmployee) GetDetails() string {
	pay := e.HourlyRate * e.HoursWorked
	return fmt.Sprintf("Part-time | ID: %d | Name: %s | Pay: %.2f",
		e.ID, e.Name, pay)
}

func (c *Company) ListEmployees() {
	for _, e := range c.employees {
		fmt.Println(e.GetDetails())
	}
}

func RunDemo() {
	c := NewCompany()

	c.AddEmployee(1, FullTimeEmployee{ID: 1, Name: "Aigerim", MonthlySalary: 450000})
	c.AddEmployee(2, PartTimeEmployee{ID: 2, Name: "Dana", HourlyRate: 3000, HoursWorked: 60})
	c.AddEmployee(3, PartTimeEmployee{ID: 3, Name: "Aruzhan", HourlyRate: 4000, HoursWorked: 60})
	c.AddEmployee(4, FullTimeEmployee{ID: 4, Name: "Khanzada", MonthlySalary: 420000})

	if err := c.AddEmployee(2, PartTimeEmployee{ID: 2, Name: "Test", HourlyRate: 1000, HoursWorked: 10}); err != nil {
		fmt.Println("Error:", err)
	}

	fmt.Println("=== Employees ===")
	c.ListEmployees()
}
