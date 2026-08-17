package middleware

import (
	"context"
	"net/http"

	"energia/models"
	"energia/store"
)

type contextKey string

const UserContextKey contextKey = "user"

// RequireAuth verifica que haya sesión válida; si no, redirige al login.
func RequireAuth(s *store.Store, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := getUserFromRequest(r, s)
		if user == nil {
			http.Redirect(w, r, "/?error=session", http.StatusSeeOther)
			return
		}
		// Inyectar el usuario en el contexto para los handlers
		ctx := context.WithValue(r.Context(), UserContextKey, user)
		next(w, r.WithContext(ctx))
	}
}

// RequireRole verifica sesión + rol específico.
func RequireRole(s *store.Store, roleID string, next http.HandlerFunc) http.HandlerFunc {
	return RequireAuth(s, func(w http.ResponseWriter, r *http.Request) {
		user := UserFromContext(r)
		if user.RoleID != roleID {
			http.Error(w, "403 - Acceso denegado", http.StatusForbidden)
			return
		}
		next(w, r)
	})
}

// UserFromContext extrae el usuario del contexto (usar en handlers).
func UserFromContext(r *http.Request) *models.User {
	u, _ := r.Context().Value(UserContextKey).(*models.User)
	return u
}

// getUserFromRequest lee la cookie de sesión y devuelve el User o nil.
func getUserFromRequest(r *http.Request, s *store.Store) *models.User {
	cookie, err := r.Cookie("session_id")
	if err != nil {
		return nil
	}
	sess, err := s.GetSession(cookie.Value)
	if err != nil {
		return nil
	}
	user, err := s.GetUserByID(sess.UserID)
	if err != nil {
		return nil
	}
	return user
}
