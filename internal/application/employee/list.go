package employee

type ListQueryStore interface {
	List() ([]EmployeeView, error)
}

type ListHandler struct {
	store ListQueryStore
}

func NewListHandler(store ListQueryStore) *ListHandler {
	return &ListHandler{store: store}
}

func (h *ListHandler) Handle() ([]EmployeeView, error) {
	return h.store.List()
}
