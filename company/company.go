package company

type Company struct {
	employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{
		employees: make(map[uint64]Employee),
	}
}
