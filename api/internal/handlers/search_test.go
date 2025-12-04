package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/user/vocapp/internal/testutils" // Import testutils
	"github.com/user/vocapp/pkg/dictionary"
)

func TestSearchWords(t *testing.T) {
	mockRepo := &testutils.mockDictionaryRepository{} // Use from testutils
	handler := NewSearchHandler(mockRepo)

	ctx := context.Background()
	entry1 := &dictionary.DictionaryEntry{
		UserID:       "testUser",
		JapaneseWord: "りんご",
		Meaning:      "apple",
		CreationDate: time.Now().UTC(),
		LastModifiedDate: time.Now().UTC(),
	}
	entry2 := &dictionary.DictionaryEntry{
		UserID:       "otherUser",
		JapaneseWord: "みかん",
		Meaning:      "orange",
		CreationDate: time.Now().UTC(),
		LastModifiedDate: time.Now().UTC(),
	}
	entry3 := &dictionary.DictionaryEntry{
		UserID:       "testUser",
		JapaneseWord: "ペン",
		Meaning:      "pen",
		CreationDate: time.Now().UTC(),
		LastModifiedDate: time.Now().UTC(),
	}
	mockRepo.Create(ctx, entry1)
	mockRepo.Create(ctx, entry2)
	mockRepo.Create(ctx, entry3)

	// Test case 1: Search for "apple" for "testUser"
	req := testutils.NewRequestWithUserID(http.MethodGet, "/search/words?q="+url.QueryEscape("apple"), nil, "testUser") // Use from testutils
	rr := httptest.NewRecorder()
	handler.SearchWords(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	var results []dictionary.DictionaryEntry
	err := json.NewDecoder(rr.Body).Decode(&results)
	assert.NoError(t, err)
	assert.Len(t, results, 1)
	assert.Equal(t, "りんご", results[0].JapaneseWord)

	// Test case 2: Search for "pen" for "testUser"
	req = testutils.NewRequestWithUserID(http.MethodGet, "/search/words?q="+url.QueryEscape("Pen"), nil, "testUser") // Use from testutils
	rr = httptest.NewRecorder()
	handler.SearchWords(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	err = json.NewDecoder(rr.Body).Decode(&results)
	assert.NoError(t, err)
	assert.Len(t, results, 1)
	assert.Equal(t, "ペン", results[0].JapaneseWord)

	// Test case 3: Search for "orange" for "testUser" (should return no results)
	req = testutils.NewRequestWithUserID(http.MethodGet, "/search/words?q="+url.QueryEscape("orange"), nil, "testUser") // Use from testutils
	rr = httptest.NewRecorder()
	handler.SearchWords(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	err = json.NewDecoder(rr.Body).Decode(&results)
	assert.NoError(t, err)
	assert.Len(t, results, 0)

	// Test case 4: Search for "apple" for "otherUser" (should return no results)
	req = testutils.NewRequestWithUserID(http.MethodGet, "/search/words?q="+url.QueryEscape("apple"), nil, "otherUser") // Use from testutils
	rr = httptest.NewRecorder()
	handler.SearchWords(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	err = json.NewDecoder(rr.Body).Decode(&results)
	assert.NoError(t, err)
	assert.Len(t, results, 0)

	// Test case 5: Search for non-existent word for "testUser"
	req = testutils.NewRequestWithUserID(http.MethodGet, "/search/words?q="+url.QueryEscape("banana"), nil, "testUser") // Use from testutils
	rr = httptest.NewRecorder()
	handler.SearchWords(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	err = json.NewDecoder(rr.Body).Decode(&results)
	assert.NoError(t, err)
	assert.Len(t, results, 0)
}
