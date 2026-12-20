package company

import (
	"fmt"
	"slices"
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
	var ids []uint64

	for id := range c.employees {
		ids = append(ids, id)
	}

	slices.Sort(ids)

	for _, id := range ids {
		fmt.Println(c.employees[id].GetDetails())
	}
}
