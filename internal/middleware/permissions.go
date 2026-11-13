package middleware

import (
	"net/http"
	"strings"
)

var rolePermissions = map[string]map[string]string{
	"owner":               {"*": "write"},
	"admin":               {"*": "write"},
	"director":            {"dashboard": "read", "transactions": "write", "clients": "write", "employees": "write", "managers": "write", "salaries": "write", "timesheets": "write", "plans": "write", "documents": "write", "month_closures": "write", "kpi": "write"},
	"operations_director": {"dashboard": "read", "transactions": "write", "clients": "write", "employees": "write", "managers": "write", "salaries": "read", "timesheets": "write", "plans": "write", "documents": "write", "month_closures": "write"},
	"sales_head":          {"dashboard": "read", "clients": "write", "managers": "write", "my_work": "write"},
	"manager":             {"transactions": "read", "clients": "write", "managers": "read", "documents": "write", "my_work": "write"},
	"accountant":          {"dashboard": "read", "transactions": "write", "salaries": "write", "timesheets": "read", "plans": "write", "documents": "write", "month_closures": "write", "kpi": "read"},
	"viewer":              {"dashboard": "read", "transactions": "read", "clients": "read", "plans": "read", "documents": "read"},
	"smm":                 {"my_work": "write"},
	"targetologist":       {"my_work": "write"},
	"marketer":            {"my_work": "write"},
	"it_specialist":       {"my_work": "write"},
	"project_manager":     {"my_work": "write"},
}

func Can(role, resource, action string) bool {
	permissions := rolePermissions[role]
	level := permissions[resource]
	if permissions["*"] == "write" {
		return true
	}
	return level == "write" || (level == "read" && action == "read")
}

func Permissions(role string) map[string]string {
	result := map[string]string{}
	for resource, level := range rolePermissions[role] {
		result[resource] = level
	}
	return result
}

// CanEditFixedSalary is intentionally stricter than general employee editing.
// Operational roles may maintain employee profiles but cannot change payroll terms.
func CanEditFixedSalary(role string) bool {
	return role == "owner" || role == "admin" || role == "director"
}

func CanEditManagerCommission(role string) bool {
	return role == "owner" || role == "admin" || role == "director"
}

func CanEditManagerKPIWeights(role string) bool {
	return role == "owner" || role == "admin" || role == "director"
}

func CanAssignManagerLeads(role string) bool {
	return role != "manager" && Can(role, "managers", "write")
}

func RequireResource(resource string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			role := GetRole(r.Context())
			if role == "manager" && resource == "managers" && r.Method == http.MethodPatch &&
				strings.HasPrefix(r.URL.Path, "/api/managers/notifications/") && strings.HasSuffix(r.URL.Path, "/read") {
				next.ServeHTTP(w, r)
				return
			}
			if role == "manager" && resource == "managers" && r.Method == http.MethodPut &&
				strings.HasPrefix(r.URL.Path, "/api/managers/activity/") {
				next.ServeHTTP(w, r)
				return
			}
			action := "write"
			if r.Method == http.MethodGet || r.Method == http.MethodHead {
				action = "read"
			}
			if !Can(role, resource, action) {
				http.Error(w, "access denied", http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func RequireTeamAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		role := GetRole(r.Context())
		if role != "owner" && role != "admin" {
			http.Error(w, "access denied", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}
