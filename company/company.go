package company

import (
	"fmt"
)

type Company struct {
	employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{
		employees: make(map[uint64]Employee),
	}
}

func (c *Company) AddEmployee(id uint64, employee Employee) error {
	_, exists := c.employees[id]
	if exists {
		return fmt.Errorf("employee ID %d already exists", id)
	}

	c.employees[id] = employee
	return nil
}

func (c *Company) ListEmployees() {
	for _, employee := range c.employees {
		fmt.Println(employee.GetDetails())
	}
}
