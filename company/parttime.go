package company

import (
	"fmt"
)

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (e PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf("ID: %d | %s | Part-time | Hourly rate: %.2f | Hours: %.2f",
		e.ID, e.Name, e.HourlyRate, e.HoursWorked)
}
