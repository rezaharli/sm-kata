package employee

import "testing"

func TestNewEmployeeValidation(t *testing.T) {
	cases := []struct {
		name     string
		fullName string
		jobTitle string
		country  string
		salary   int
		wantErr  bool
	}{
		{name: "valid", fullName: "Reza Harli", jobTitle: "Engineer", country: "Indonesia", salary: 5000025},
		{name: "empty full_name", fullName: "", jobTitle: "Engineer", country: "Indonesia", salary: 5000025, wantErr: true},
		{name: "empty job_title", fullName: "Reza", jobTitle: "", country: "Indonesia", salary: 5000025, wantErr: true},
		{name: "empty country", fullName: "Reza", jobTitle: "Engineer", country: "", salary: 5000025, wantErr: true},
		{name: "salary zero", fullName: "Reza", jobTitle: "Engineer", country: "Indonesia", salary: 0, wantErr: true},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewEmployee(tt.fullName, tt.jobTitle, tt.country, tt.salary)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}
