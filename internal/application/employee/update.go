package employee

type UpdateEmployeeCommand struct {
	ID       int
	FullName string
	JobTitle string
	Country  string
	Salary   int
}

type UpdateCommandStore interface {
	Update(id int, emp EmployeeView) (bool, error)
}

type UpdateHandler struct {
	store UpdateCommandStore
}

func NewUpdateHandler(store UpdateCommandStore) *UpdateHandler {
	return &UpdateHandler{store: store}
}

func (h *UpdateHandler) Handle(cmd UpdateEmployeeCommand) (bool, error) {
	return h.store.Update(cmd.ID, EmployeeView{
		ID:       cmd.ID,
		FullName: cmd.FullName,
		JobTitle: cmd.JobTitle,
		Country:  cmd.Country,
		Salary:   cmd.Salary,
	})
}
