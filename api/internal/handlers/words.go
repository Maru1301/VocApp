package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/user/vocapp/internal/platform"
	"github.com/user/vocapp/pkg/dictionary"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// WordsHandler handles HTTP requests for dictionary words.
type WordsHandler struct {
	repo dictionary.Repository
}

// NewWordsHandler creates a new WordsHandler.
func NewWordsHandler(repo dictionary.Repository) *WordsHandler {
	return &WordsHandler{repo: repo}
}

// CreateWord handles the POST /words request.
func (h *WordsHandler) CreateWord(w http.ResponseWriter, r *http.Request) {
	userID, ok := platform.GetUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var reqBody struct {
		JapaneseWord string `json:"japaneseWord"`
		Meaning      string `json:"meaning"`
	}

	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	entry := &dictionary.DictionaryEntry{
		UserID:       userID, // Use extracted UserID
		JapaneseWord: reqBody.JapaneseWord,
		Meaning:      reqBody.Meaning,
	}
	// Generate a new ObjectID for the entry. CreationDate and LastModifiedDate are set by the repository.
	entry.ID = primitive.NewObjectID()


	if err := h.repo.Create(r.Context(), entry); err != nil {
		http.Error(w, "Failed to create word", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(entry)
}

// ListWords handles the GET /words request.
func (h *WordsHandler) ListWords(w http.ResponseWriter, r *http.Request) {
	userID, ok := platform.GetUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	entries, err := h.repo.FindByUserID(r.Context(), userID) // Filter by UserID
	if err != nil {
		http.Error(w, "Failed to retrieve words", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(entries)
}

// UpdateWord handles the PUT /words/{id} request.
func (h *WordsHandler) UpdateWord(w http.ResponseWriter, r *http.Request) {
	userID, ok := platform.GetUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	idParam := r.PathValue("id")
	if idParam == "" {
		http.Error(w, "Word ID is required", http.StatusBadRequest)
		return
	}
	objID, err := primitive.ObjectIDFromHex(idParam)
	if err != nil {
		http.Error(w, "Invalid Word ID format", http.StatusBadRequest)
		return
	}

	var reqBody dictionary.DictionaryEntry // Reuse DictionaryEntry for simplicity
	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Ensure the ID from the path is used
	reqBody.ID = objID
	reqBody.UserID = userID // Use extracted UserID

	err = h.repo.Update(r.Context(), userID, &reqBody)
	if err != nil {
		if err == dictionary.ErrNotFound {
			http.Error(w, "Word not found", http.StatusNotFound)
		} else {
			http.Error(w, "Failed to update word", http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(reqBody)
}

// DeleteWord handles the DELETE /words/{id} request.
func (h *WordsHandler) DeleteWord(w http.ResponseWriter, r *http.Request) {
	userID, ok := platform.GetUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	idParam := r.PathValue("id")
	if idParam == "" {
		http.Error(w, "Word ID is required", http.StatusBadRequest)
		return
	}
	objID, err := primitive.ObjectIDFromHex(idParam)
	if err != nil {
		http.Error(w, "Invalid Word ID format", http.StatusBadRequest)
		return
	}

	err = h.repo.Delete(r.Context(), userID, objID)
	if err != nil {
		if err == dictionary.ErrNotFound {
			http.Error(w, "Word not found", http.StatusNotFound)
		} else {
			http.Error(w, "Failed to delete word", http.StatusInternalServerError)
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
