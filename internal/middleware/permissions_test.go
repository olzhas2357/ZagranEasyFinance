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
