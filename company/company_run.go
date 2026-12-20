package company

import (
	"fmt"
)

func RunCompany() {
	c := NewCompany()

	fullTime := FullTimeEmployee{ID: 10, Name: "John", MonthlySalary: 600000}
	partTime := PartTimeEmployee{ID: 2, Name: "Jane", HourlyRate: 2700, HoursWorked: 36}

	if err := c.AddEmployee(fullTime.ID, fullTime); err != nil {
		fmt.Println("Error:", err)
		return
	}
	if err := c.AddEmployee(partTime.ID, partTime); err != nil {
		fmt.Println("Error:", err)
		return
	}

	c.ListEmployees()
}
