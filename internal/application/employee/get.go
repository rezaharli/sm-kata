package employee

type GetEmployeeQuery struct {
	ID int
}

type GetQueryStore interface {
	GetByID(id int) (EmployeeView, bool, error)
}

type EmployeeView struct {
	ID       int
	FullName string
	JobTitle string
	Country  string
	Salary   int
}

type GetHandler struct {
	store GetQueryStore
}

func NewGetHandler(store GetQueryStore) *GetHandler {
	return &GetHandler{store: store}
}

func (h *GetHandler) Handle(query GetEmployeeQuery) (EmployeeView, bool, error) {
	return h.store.GetByID(query.ID)
}
