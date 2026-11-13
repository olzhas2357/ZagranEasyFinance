package middleware

import "testing"

func TestRolePermissions(t *testing.T) {
	tests := []struct {
		role, resource, action string
		want                   bool
	}{
		{"owner", "users", "write", true},
		{"director", "salaries", "write", true},
		{"operations_director", "salaries", "read", true},
		{"operations_director", "salaries", "write", false},
		{"sales_head", "clients", "write", true},
		{"sales_head", "transactions", "read", false},
		{"manager", "managers", "read", true},
		{"manager", "managers", "write", false},
		{"accountant", "transactions", "write", true},
		{"viewer", "documents", "read", true},
		{"viewer", "documents", "write", false},
	}
	for _, tt := range tests {
		t.Run(tt.role+"_"+tt.resource+"_"+tt.action, func(t *testing.T) {
			if got := Can(tt.role, tt.resource, tt.action); got != tt.want {
				t.Fatalf("Can(%q, %q, %q) = %v; want %v", tt.role, tt.resource, tt.action, got, tt.want)
			}
		})
	}
}

func TestCanEditFixedSalary(t *testing.T) {
	for _, role := range []string{"owner", "admin", "director"} {
		if !CanEditFixedSalary(role) {
			t.Fatalf("expected %q to edit fixed salary", role)
		}
	}
	for _, role := range []string{"operations_director", "sales_head", "manager", "accountant", "viewer"} {
		if CanEditFixedSalary(role) {
			t.Fatalf("did not expect %q to edit fixed salary", role)
		}
	}
}

func TestCanEditManagerCommission(t *testing.T) {
	for _, role := range []string{"owner", "admin", "director"} {
		if !CanEditManagerCommission(role) {
			t.Fatalf("expected %q to edit manager commission", role)
		}
	}
	for _, role := range []string{"operations_director", "sales_head", "manager", "accountant", "viewer"} {
		if CanEditManagerCommission(role) {
			t.Fatalf("did not expect %q to edit manager commission", role)
		}
	}
}

func TestCanEditManagerKPIWeights(t *testing.T) {
	for _, role := range []string{"owner", "admin", "director"} {
		if !CanEditManagerKPIWeights(role) {
			t.Fatalf("expected %q to edit manager KPI weights", role)
		}

	}
	for _, role := range []string{"operations_director", "sales_head", "manager", "accountant", "viewer"} {
		if CanEditManagerKPIWeights(role) {
			t.Fatalf("did not expect %q to edit manager KPI weights", role)
		}
	}
}

func TestCanAssignManagerLeads(t *testing.T) {
	for _, role := range []string{"owner", "admin", "director", "operations_director", "sales_head"} {
		if !CanAssignManagerLeads(role) {
			t.Errorf("expected %q to assign manager leads", role)
		}
	}
	for _, role := range []string{"manager", "accountant", "viewer"} {
		if CanAssignManagerLeads(role) {
			t.Errorf("did not expect %q to assign manager leads", role)
		}
	}
}
