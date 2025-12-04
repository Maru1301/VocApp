package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/user/vocapp/internal/platform" // Import the new package
	"github.com/user/vocapp/pkg/dictionary"
)

// SearchHandler handles HTTP requests for searching dictionary words.
type SearchHandler struct {
	repo dictionary.Repository
}

// NewSearchHandler creates a new SearchHandler.
func NewSearchHandler(repo dictionary.Repository) *SearchHandler {
	return &SearchHandler{repo: repo}
}

// SearchWords handles the GET /search/words request.
func (h *SearchHandler) SearchWords(w http.ResponseWriter, r *http.Request) {
	// For now, hardcode a user ID. In a real application, this would come from authentication.
	userID, ok := platform.GetUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	query := r.URL.Query().Get("q")
	if query == "" {
		http.Error(w, "Query parameter 'q' is required", http.StatusBadRequest)
		return
	}

	entries, err := h.repo.Search(r.Context(), userID, query) // Pass userID to repo.Search

	if err != nil {
		http.Error(w, "Failed to search words", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(entries)
}