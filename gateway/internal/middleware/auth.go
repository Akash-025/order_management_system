package middleware

import "net/http"

func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("Authorization")

		if token == "" {
			http.Error(w, "Missing token", http.StatusUnauthorized)
			return
		}

		// TODO: validate JWT
		// extract user_id

		next.ServeHTTP(w, r)
	})
}
