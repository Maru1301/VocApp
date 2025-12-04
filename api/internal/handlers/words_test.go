package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/user/vocapp/internal/testutils" // Import testutils
	"github.com/user/vocapp/pkg/dictionary"
)

func TestCreateWord(t *testing.T) {
	mockRepo := &testutils.mockDictionaryRepository{} // Use from testutils
	handler := NewWordsHandler(mockRepo)

	newWordPayload := struct {
		JapaneseWord string `json:"japaneseWord"`
		Meaning      string `json:"meaning"`
	}{
		JapaneseWord: "新しい",
		Meaning:      "new",
	}
	payload, _ := json.Marshal(newWordPayload)

	req := testutils.NewRequestWithUserID(http.MethodPost, "/words", payload, "testUser") // Use from testutils
	rr := httptest.NewRecorder()

	handler.CreateWord(rr, req)

	assert.Equal(t, http.StatusCreated, rr.Code)

	var createdEntry dictionary.DictionaryEntry
	err := json.NewDecoder(rr.Body).Decode(&createdEntry)
	assert.NoError(t, err)
	assert.NotNil(t, createdEntry.ID)
	assert.Equal(t, "testUser", createdEntry.UserID) // Assert UserID is set
	assert.Equal(t, newWordPayload.JapaneseWord, createdEntry.JapaneseWord)
	assert.Equal(t, newWordPayload.Meaning, createdEntry.Meaning)
	assert.NotNil(t, createdEntry.CreationDate)
	assert.NotNil(t, createdEntry.LastModifiedDate)
}

func TestListWords(t *testing.T) {
	mockRepo := &testutils.mockDictionaryRepository{} // Use from testutils
	handler := NewWordsHandler(mockRepo)

	ctx := context.Background()
	entry1 := &dictionary.DictionaryEntry{
		UserID:       "user1", // Different user
		JapaneseWord: "猫",
		Meaning:      "cat",
		CreationDate: time.Now().Add(-2 * time.Hour).UTC(),
		LastModifiedDate: time.Now().Add(-2 * time.Hour).UTC(),
	}
	entry2 := &dictionary.DictionaryEntry{
		UserID:       "testUser", // This user's entry
		JapaneseWord: "犬",
		Meaning:      "dog",
		CreationDate: time.Now().Add(-1 * time.Hour).UTC(),
		LastModifiedDate: time.Now().Add(-1 * time.Hour).UTC(),
	}
	entry3 := &dictionary.DictionaryEntry{
		UserID:       "testUser", // This user's entry
		JapaneseWord: "鳥",
		Meaning:      "bird",
		CreationDate: time.Now().UTC(),
		LastModifiedDate: time.Now().UTC(),
	}

	mockRepo.Create(ctx, entry1)
	mockRepo.Create(ctx, entry2)
	mockRepo.Create(ctx, entry3)

	req := testutils.NewRequestWithUserID(http.MethodGet, "/words", nil, "testUser") // Use from testutils
	rr := httptest.NewRecorder()

	handler.ListWords(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)

	var listedEntries []*dictionary.DictionaryEntry
	err := json.NewDecoder(rr.Body).Decode(&listedEntries)
	assert.NoError(t, err)
	assert.Len(t, listedEntries, 2)

	assert.Equal(t, entry3.JapaneseWord, listedEntries[0].JapaneseWord)
	assert.Equal(t, entry2.JapaneseWord, listedEntries[1].JapaneseWord)
}

func TestUpdateWord(t *testing.T) {
	mockRepo := &testutils.mockDictionaryRepository{} // Use from testutils
	handler := NewWordsHandler(mockRepo)

	ctx := context.Background()
	originalEntry := &dictionary.DictionaryEntry{
		UserID:       "testUser",
		JapaneseWord: "古い単語",
		Meaning:      "old word",
		CreationDate: time.Now().Add(-24 * time.Hour).UTC(),
		LastModifiedDate: time.Now().Add(-24 * time.Hour).UTC(),
	}
	mockRepo.Create(ctx, originalEntry)

	updatedWordPayload := struct {
		JapaneseWord string `json:"japaneseWord"`
		Meaning      string `json:"meaning"`
	}{
		JapaneseWord: "新しい単語",
		Meaning:      "new word",
	}
	payload, _ := json.Marshal(updatedWordPayload)

	req := testutils.NewRequestWithUserID(http.MethodPut, fmt.Sprintf("/words/%s", originalEntry.ID.Hex()), payload, "testUser") // Use from testutils
	rr := httptest.NewRecorder()

	handler.UpdateWord(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)

	var updatedEntry dictionary.DictionaryEntry
	err := json.NewDecoder(rr.Body).Decode(&updatedEntry)
	assert.NoError(t, err)
	assert.Equal(t, originalEntry.ID, updatedEntry.ID)
	assert.Equal(t, "testUser", updatedEntry.UserID)
	assert.Equal(t, updatedWordPayload.JapaneseWord, updatedEntry.JapaneseWord)
	assert.Equal(t, updatedWordPayload.Meaning, updatedEntry.Meaning)
	assert.True(t, updatedEntry.LastModifiedDate.After(originalEntry.LastModifiedDate))

	retrievedEntry, err := mockRepo.FindByID(ctx, "testUser", originalEntry.ID) // Pass userID to FindByID
	assert.NoError(t, err)
	assert.Equal(t, updatedWordPayload.JapaneseWord, retrievedEntry.JapaneseWord)
	assert.Equal(t, updatedWordPayload.Meaning, retrievedEntry.Meaning)
}

func TestDeleteWord(t *testing.T) {
	mockRepo := &testutils.mockDictionaryRepository{} // Use from testutils
	handler := NewWordsHandler(mockRepo)

	ctx := context.Background()
	entryToDelete := &dictionary.DictionaryEntry{
		UserID:       "testUser",
		JapaneseWord: "削除する単語",
		Meaning:      "word to delete",
		CreationDate: time.Now().UTC(),
		LastModifiedDate: time.Now().UTC(),
	}
	mockRepo.Create(ctx, entryToDelete)

	req := testutils.NewRequestWithUserID(http.MethodDelete, fmt.Sprintf("/words/%s", entryToDelete.ID.Hex()), nil, "testUser") // Use from testutils
	rr := httptest.NewRecorder()

	handler.DeleteWord(rr, req)

	assert.Equal(t, http.StatusNoContent, rr.Code)

	_, err := mockRepo.FindByID(ctx, "testUser", entryToDelete.ID) // Pass userID to FindByID
	assert.ErrorIs(t, err, dictionary.ErrNotFound)
}
