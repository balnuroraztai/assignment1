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
	return fmt.Sprintf("ID: %d, Name: %s, Salary: %.2f",
		e.ID, e.Name, e.MonthlySalary)
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (e PartTimeEmployee) GetDetails() string {
	salary := e.HourlyRate * e.HoursWorked

	return fmt.Sprintf("ID: %d, Name: %s, Salary: %.2f",
		e.ID, e.Name, salary)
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
	_, exists := c.Employees[id]

	if exists {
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
	company := NewCompany()

	employee1 := FullTimeEmployee{
		ID:            1,
		Name:          "Balnur",
		MonthlySalary: 4000,
	}

	employee2 := PartTimeEmployee{
		ID:          2,
		Name:        "Aiym",
		HourlyRate:  30,
		HoursWorked: 70,
	}

	err := company.AddEmployee(employee1.ID, employee1)
	if err != nil {
		fmt.Println("Error:", err)
	}

	err = company.AddEmployee(employee2.ID, employee2)
	if err != nil {
		fmt.Println("Error:", err)
	}

	fmt.Println("\n Employee Management System ")
	company.ListEmployees()
}
