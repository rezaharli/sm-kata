package employee

type DeleteEmployeeCommand struct {
	ID int
}

type DeleteCommandStore interface {
	Delete(id int) (bool, error)
}

type DeleteHandler struct {
	store DeleteCommandStore
}

func NewDeleteHandler(store DeleteCommandStore) *DeleteHandler {
	return &DeleteHandler{store: store}
}

func (h *DeleteHandler) Handle(cmd DeleteEmployeeCommand) (bool, error) {
	return h.store.Delete(cmd.ID)
}
