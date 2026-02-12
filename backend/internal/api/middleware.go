package api

import (
	"errors"
	"net/http"
	"strings"

	"github.com/abdallhMoukdad/solopanel/internal/auth"
)

func (a *API) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, ok := bearerToken(r.Header.Get("Authorization"))
		if !ok {
			a.error(w, http.StatusUnauthorized, "missing bearer token")
			return
		}

		user, err := a.auth.AuthenticateToken(r.Context(), token)
		if err != nil {
			status := http.StatusInternalServerError
			message := "authentication failed"
			if errors.Is(err, auth.ErrUnauthorized) {
				status = http.StatusUnauthorized
				message = "invalid or expired token"
			}
			a.error(w, status, message)
			return
		}

		next.ServeHTTP(w, r.WithContext(withUser(r.Context(), user)))
	})
}

func bearerToken(header string) (string, bool) {
	parts := strings.SplitN(strings.TrimSpace(header), " ", 2)
	if len(parts) != 2 {
		return "", false
	}
	if !strings.EqualFold(parts[0], "bearer") {
		return "", false
	}
	token := strings.TrimSpace(parts[1])
	if token == "" {
		return "", false
	}
	return token, true
}
