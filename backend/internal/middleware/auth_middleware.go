package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/baihaqirachman9/helpdesk-backend/internal/usecase"
	"github.com/golang-jwt/jwt/v5"
)

type contextKey string

const (
	UserIDKey contextKey = "user_id"
	RoleKey   contextKey = "role"
)

// AuthMiddleware memeriksa keabsahan JWT Token pada header Authorization
func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			http.Error(w, "Akses ditolak: Token tidak ditemukan", http.StatusUnauthorized)
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
			return usecase.JWTSecretKey, nil
		})

		if err != nil || !token.Valid {
			http.Error(w, "Akses ditolak: Token tidak valid atau kedaluwarsa", http.StatusUnauthorized)
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			http.Error(w, "Gagal membaca data token", http.StatusUnauthorized)
			return
		}

		// Simpan user_id dan role ke dalam context agar bisa dibaca oleh handler
		userID := int64(claims["user_id"].(float64))
		role := claims["role"].(string)

		ctx := context.WithValue(r.Context(), UserIDKey, userID)
		ctx = context.WithValue(ctx, RoleKey, role)

		next.ServeHTTP(w, r.WithContext(ctx))
	}
}

// RequireRole membatasi akses hanya untuk role tertentu (RBAC)
func RequireRole(allowedRoles []string, next http.HandlerFunc) http.HandlerFunc {
	return AuthMiddleware(func(w http.ResponseWriter, r *http.Request) {
		userRole, ok := r.Context().Value(RoleKey).(string)
		if !ok {
			http.Error(w, "Role pengguna tidak ditemukan", http.StatusForbidden)
			return
		}

		for _, allowed := range allowedRoles {
			if userRole == allowed {
				next.ServeHTTP(w, r)
				return
			}
		}

		http.Error(w, "Akses dilarang: Anda tidak memiliki izin untuk fitur ini", http.StatusForbidden)
	})
}
