package testutils

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"time"

	"github.com/user/vocapp/internal/platform"
	"github.com/user/vocapp/pkg/dictionary"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// mockDictionaryRepository is a mock implementation of dictionary.Repository
type mockDictionaryRepository struct {
	// Map to store entries, keyed by userID and then by ObjectID
	entries map[string]map[primitive.ObjectID]*dictionary.DictionaryEntry
}

// Ensure mockDictionaryRepository implements dictionary.Repository
var _ dictionary.Repository = (*mockDictionaryRepository)(nil)

func (m *mockDictionaryRepository) Create(ctx context.Context, entry *dictionary.DictionaryEntry) error {
	if m.entries == nil {
		m.entries = make(map[string]map[primitive.ObjectID]*dictionary.DictionaryEntry)
	}
	if m.entries[entry.UserID] == nil {
		m.entries[entry.UserID] = make(map[primitive.ObjectID]*dictionary.DictionaryEntry)
	}
	entry.ID = primitive.NewObjectID()
	entry.CreationDate = time.Now().UTC()
	entry.LastModifiedDate = time.Now().UTC()
	m.entries[entry.UserID][entry.ID] = entry
	return nil
}

func (m *mockDictionaryRepository) FindByID(ctx context.Context, userID string, id primitive.ObjectID) (*dictionary.DictionaryEntry, error) {
	if m.entries[userID] == nil {
		return nil, dictionary.ErrNotFound
	}
	entry, ok := m.entries[userID][id]
	if !ok {
		return nil, dictionary.ErrNotFound
	}
	return entry, nil
}

func (m *mockDictionaryRepository) FindByUserID(ctx context.Context, userID string) ([]*dictionary.DictionaryEntry, error) {
	if m.entries[userID] == nil {
		return nil, nil // Return empty slice if no entries for user
	}
	var userEntries []*dictionary.DictionaryEntry
	for _, entry := range m.entries[userID] {
		userEntries = append(userEntries, entry)
	}
	// Sort by CreationDate descending (newest first)
	sort.Slice(userEntries, func(i, j int) bool {
		return userEntries[i].CreationDate.After(userEntries[j].CreationDate)
	})
	return userEntries, nil
}

func (m *mockDictionaryRepository) Search(ctx context.Context, userID string, query string) ([]*dictionary.DictionaryEntry, error) {
	if m.entries[userID] == nil {
		return nil, nil
	}
	var results []*dictionary.DictionaryEntry
	lowerQuery := strings.ToLower(query)
	for _, entry := range m.entries[userID] {
		if strings.Contains(strings.ToLower(entry.JapaneseWord), lowerQuery) || strings.Contains(strings.ToLower(entry.Meaning), lowerQuery) {
			results = append(results, entry)
		}
	}
	return results, nil
}

func (m *mockDictionaryRepository) Update(ctx context.Context, userID string, entry *dictionary.DictionaryEntry) error {
	if m.entries[userID] == nil {
		return dictionary.ErrNotFound
	}
	if _, ok := m.entries[userID][entry.ID]; !ok {
		return dictionary.ErrNotFound
	}
	entry.LastModifiedDate = time.Now().UTC()
	m.entries[userID][entry.ID] = entry
	return nil
}

func (m *mockDictionaryRepository) Delete(ctx context.Context, userID string, id primitive.ObjectID) error {
	if m.entries[userID] == nil {
		return dictionary.ErrNotFound
	}
	if _, ok := m.entries[userID][id]; !ok {
		return dictionary.ErrNotFound
	}
	delete(m.entries[userID], id)
	return nil
}


// NewRequestWithUserID creates a new HTTP request with a user ID in its context.
func NewRequestWithUserID(method, url string, body []byte, userID string) *http.Request {
	req := httptest.NewRequest(method, url, bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	if userID != "" {
		ctx := platform.SetUserIDInContext(req.Context(), userID)
		req = req.WithContext(ctx)
	}
	return req
}
