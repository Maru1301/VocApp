package platform

import (
	"net/http"
)

// MockAuthMiddleware is a placeholder middleware for authentication.
// In a real application, this would verify tokens, session, etc.,
// and extract the actual user ID. For now, it sets a hardcoded user ID.
func MockAuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// In a real app, logic to authenticate user and get their ID would go here.
		// For demonstration, we'll just set a fixed user ID.
		userID := "authenticatedUserID" // Replace with actual user ID extraction

		ctx := SetUserIDInContext(r.Context(), userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}