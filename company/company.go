package company

import "fmt"

type Employee interface {
	GetDetails() string
}

type FullTimeEmployee struct {
	ID     uint64
	Name   string
	Salary float64
}

func (e FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("ID: %d | Name: %s | Full-Time | Salary: %.2f",
		e.ID, e.Name, e.Salary)
}

type PartTimeEmployee struct {
	ID        uint64
	Name      string
	HourlyPay float64
	Hours     int
}

func (e PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf("ID: %d | Name: %s | Part-Time | Hourly Pay: %.2f | Hours: %d",
		e.ID, e.Name, e.HourlyPay, e.Hours)
}

type Company struct {
	employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{
		employees: make(map[uint64]Employee),
	}
}

func (c *Company) AddEmployee(id uint64, employee Employee) {
	c.employees[id] = employee
}

func (c *Company) ListEmployees() {
	fmt.Println("\n--- Employees ---")

	if len(c.employees) == 0 {
		fmt.Println("No employees found.")
		return
	}

	for _, employee := range c.employees {
		fmt.Println(employee.GetDetails())
	}
}

func RunMenu() {
	company := NewCompany()

	for {
		fmt.Println("\n 67 Company Menu 67")
		fmt.Println("1. Add FullTime Employee")
		fmt.Println("2. Add PartTime Employee")
		fmt.Println("3. List Employees")
		fmt.Println("0. Back to main menu")

		var choice string
		fmt.Print("Choose: ")
		fmt.Scanln(&choice)

		switch choice {
		case "1":
			var id uint64
			var name string
			var salary float64

			fmt.Print("Enter ID: ")
			fmt.Scanln(&id)
			fmt.Print("Enter name: ")
			fmt.Scanln(&name)
			fmt.Print("Enter salary: ")
			fmt.Scanln(&salary)

			employee := FullTimeEmployee{
				ID:     id,
				Name:   name,
				Salary: salary,
			}

			company.AddEmployee(id, employee)
			fmt.Println("Employee added")

		case "2":
			var id uint64
			var name string
			var hourlyPay float64
			var hours int

			fmt.Print("Enter ID: ")
			fmt.Scanln(&id)
			fmt.Print("Enter name: ")
			fmt.Scanln(&name)
			fmt.Print("Enter hourly pay: ")
			fmt.Scanln(&hourlyPay)
			fmt.Print("Enter hours: ")
			fmt.Scanln(&hours)

			employee := PartTimeEmployee{
				ID:        id,
				Name:      name,
				HourlyPay: hourlyPay,
				Hours:     hours,
			}

			company.AddEmployee(id, employee)
			fmt.Println("Employee added")

		case "3":
			company.ListEmployees()

		case "0":
			return

		default:
			fmt.Println("Invalid option")
		}
	}
}
