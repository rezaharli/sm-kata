package employee

import "testing"

type fakeCreateStore struct {
	called   bool
	last     CreateEmployeeCommand
	returnID int
}

func (f *fakeCreateStore) Create(employee CreateEmployeeCommand) (int, error) {
	f.called = true
	f.last = employee
	return f.returnID, nil
}

func TestCreateHandlerPersistsEmployee(t *testing.T) {
	store := &fakeCreateStore{returnID: 10}
	handler := NewCreateHandler(store)

	cmd := CreateEmployeeCommand{
		FullName: "Reza Harli",
		JobTitle: "Engineer",
		Country:  "Indonesia",
		Salary:   5000025,
	}

	id, err := handler.Handle(cmd)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if id != 10 {
		t.Fatalf("expected id 10, got %d", id)
	}
	if !store.called {
		t.Fatalf("expected store to be called")
	}
	if store.last.FullName != cmd.FullName {
		t.Fatalf("expected full_name %q, got %q", cmd.FullName, store.last.FullName)
	}
}
