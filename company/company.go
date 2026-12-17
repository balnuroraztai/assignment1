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
	return fmt.Sprintf(
		"Full-time | ID: %d | Name: %s | Monthly salary: %.2f",
		e.ID, e.Name, e.MonthlySalary)
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (e PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf(
		"Part-time | ID: %d | Name: %s | Salary: %.2f",
		e.ID, e.Name, e.HourlyRate*e.HoursWorked)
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
func RunMenu() {
	c := NewCompany()

	fullTime := FullTimeEmployee{
		ID:            1,
		Name:          "Balnur",
		MonthlySalary: 4000,
	}

	partTime := PartTimeEmployee{
		ID:          2,
		Name:        "Aiym",
		HourlyRate:  30,
		HoursWorked: 70,
	}

	if err := c.AddEmployee(fullTime.ID, fullTime); err != nil {
		fmt.Println("Error:", err)
	}

	if err := c.AddEmployee(partTime.ID, partTime); err != nil {
		fmt.Println("Error:", err)
	}

	fmt.Println("\n Employee Management System ")
	c.ListEmployees()
}
