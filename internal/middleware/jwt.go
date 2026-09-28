package middleware

import (
	"context"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type contextKey string

const userIDKey contextKey = "userID"
const accountIDKey contextKey = "accountID"
const companyIDKey contextKey = "companyID"
const roleKey contextKey = "role"

func secret() []byte {
	value := os.Getenv("JWT_SECRET")
	if value == "" {
		value = "change-me"
	}
	return []byte(value)
}

func GenerateJWT(userID, accountID, companyID int, role string) (string, error) {
	claims := jwt.MapClaims{"user_id": userID, "account_id": accountID, "company_id": companyID,
		"role": role, "exp": time.Now().Add(24 * time.Hour).Unix()}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(secret())
}

func Auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			http.Error(w, "authorization required", http.StatusUnauthorized)
			return
		}
		token, err := jwt.Parse(strings.TrimPrefix(header, "Bearer "), func(token *jwt.Token) (interface{}, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, jwt.ErrSignatureInvalid
			}
			return secret(), nil
		})
		if err != nil || !token.Valid {
			http.Error(w, "invalid token", http.StatusUnauthorized)
			return
		}
		claims, ok := token.Claims.(jwt.MapClaims)
		userID, okID := claims["user_id"].(float64)
		accountID, okAccount := claims["account_id"].(float64)
		companyID, okCompany := claims["company_id"].(float64)
		role, okRole := claims["role"].(string)
		if !ok || !okID || !okAccount || !okCompany || !okRole {
			http.Error(w, "invalid token claims", http.StatusUnauthorized)
			return
		}
		ctx := context.WithValue(r.Context(), userIDKey, int(userID))
		ctx = context.WithValue(ctx, accountIDKey, int(accountID))
		ctx = context.WithValue(ctx, companyIDKey, int(companyID))
		ctx = context.WithValue(ctx, roleKey, role)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// AuthWithDB validates the current account state on every request. This makes
// role changes and account deactivation effective immediately, even when the
// user still has an otherwise valid JWT.
func AuthWithDB(db *pgxpool.Pool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			if !strings.HasPrefix(header, "Bearer ") {
				http.Error(w, "authorization required", http.StatusUnauthorized)
				return
			}
			token, err := jwt.Parse(strings.TrimPrefix(header, "Bearer "), func(token *jwt.Token) (interface{}, error) {
				if token.Method != jwt.SigningMethodHS256 {
					return nil, jwt.ErrSignatureInvalid
				}
				return secret(), nil
			})
			if err != nil || !token.Valid {
				http.Error(w, "invalid token", http.StatusUnauthorized)
				return
			}
			claims, ok := token.Claims.(jwt.MapClaims)
			userIDClaim, okID := claims["user_id"].(float64)
			if !ok || !okID {
				http.Error(w, "invalid token claims", http.StatusUnauthorized)
				return
			}

			var accountID, companyID int
			var role string
			err = db.QueryRow(r.Context(), `
				SELECT c.owner_user_id, u.company_id, u.role
				FROM users u JOIN companies c ON c.id = u.company_id
				WHERE u.id = $1 AND u.is_active = TRUE`, int(userIDClaim)).Scan(&accountID, &companyID, &role)
			if err != nil {
				http.Error(w, "account disabled or unavailable", http.StatusUnauthorized)
				return
			}
			ctx := context.WithValue(r.Context(), userIDKey, int(userIDClaim))
			ctx = context.WithValue(ctx, accountIDKey, accountID)
			ctx = context.WithValue(ctx, companyIDKey, companyID)
			ctx = context.WithValue(ctx, roleKey, role)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func GetAccountID(ctx context.Context) int { id, _ := ctx.Value(accountIDKey).(int); return id }
func GetCompanyID(ctx context.Context) int { id, _ := ctx.Value(companyIDKey).(int); return id }
func GetRole(ctx context.Context) string   { role, _ := ctx.Value(roleKey).(string); return role }

func GetUserID(ctx context.Context) int {
	userID, _ := ctx.Value(userIDKey).(int)
	return userID
}
