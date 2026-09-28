package middleware

import "net/http"

var rolePermissions = map[string]map[string]string{
	"owner":               {"*": "write"},
	"admin":               {"*": "write"},
	"director":            {"dashboard": "read", "transactions": "write", "clients": "write", "employees": "write", "managers": "write", "salaries": "write", "plans": "write", "documents": "write", "month_closures": "write"},
	"operations_director": {"dashboard": "read", "transactions": "write", "clients": "write", "employees": "write", "managers": "write", "salaries": "read", "plans": "write", "documents": "write", "month_closures": "write"},
	"sales_head":          {"dashboard": "read", "clients": "write", "managers": "write"},
	"manager":             {"dashboard": "read", "clients": "write", "managers": "read"},
	"accountant":          {"dashboard": "read", "transactions": "write", "salaries": "write", "plans": "write", "documents": "write", "month_closures": "write"},
	"viewer":              {"dashboard": "read", "transactions": "read", "clients": "read", "plans": "read", "documents": "read"},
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

func RequireResource(resource string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			action := "write"
			if r.Method == http.MethodGet || r.Method == http.MethodHead {
				action = "read"
			}
			if !Can(GetRole(r.Context()), resource, action) {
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
