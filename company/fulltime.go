package company

import (
	"fmt"
)

type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

func (e FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("ID: %d | %s | Full-time | Monthly salary: %.2f",
		e.ID, e.Name, e.MonthlySalary)
}
