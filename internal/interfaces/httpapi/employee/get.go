package employee

type EmployeeResponse struct {
	ID       int
	FullName string
	JobTitle string
	Country  string
	Salary   int
}

type GetStore interface {
	GetByID(id int) (EmployeeResponse, bool, error)
}

type ErrEmployeeNotFound struct {
	ID int
}

func (e ErrEmployeeNotFound) Error() string {
	return "employee not found"
}

type GetHandler struct {
	store GetStore
}

func NewGetHandler(store GetStore) *GetHandler {
	return &GetHandler{store: store}
}
