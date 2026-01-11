package employee

type CreateEmployeeCommand struct {
	FullName string
	JobTitle string
	Country  string
	Salary   int
}

type CreateCommandStore interface {
	Create(employee CreateEmployeeCommand) (int, error)
}

type CreateHandler struct {
	store CreateCommandStore
}

func NewCreateHandler(store CreateCommandStore) *CreateHandler {
	return &CreateHandler{store: store}
}

func (h *CreateHandler) Handle(cmd CreateEmployeeCommand) (int, error) {
	return h.store.Create(cmd)
}
