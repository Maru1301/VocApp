package data

import (
	"context"
	"fmt"
	"time"

	"github.com/user/vocapp/pkg/dictionary"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// DictionaryRepo implements dictionary.Repository for MongoDB.
type DictionaryRepo struct {
	collection *mongo.Collection
}

// NewDictionaryRepo creates a new DictionaryRepo.
func NewDictionaryRepo(db *mongo.Database) *DictionaryRepo {
	return &DictionaryRepo{
		collection: db.Collection("dictionary_entries"),
	}
}

// Create inserts a new DictionaryEntry into MongoDB.
func (r *DictionaryRepo) Create(ctx context.Context, entry *dictionary.DictionaryEntry) error {
	entry.ID = primitive.NewObjectID()
	entry.CreationDate = time.Now().UTC()
	entry.LastModifiedDate = time.Now().UTC()

	_, err := r.collection.InsertOne(ctx, entry)
	if err != nil {
		return fmt.Errorf("failed to create dictionary entry: %w", err)
	}
	return nil
}

// FindByID retrieves a DictionaryEntry by its ID and userID.
func (r *DictionaryRepo) FindByID(ctx context.Context, userID string, id primitive.ObjectID) (*dictionary.DictionaryEntry, error) {
	var entry dictionary.DictionaryEntry
	filter := bson.M{"_id": id, "userId": userID} // Filter by userID
	err := r.collection.FindOne(ctx, filter).Decode(&entry)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, dictionary.ErrNotFound
		}
		return nil, fmt.Errorf("failed to find dictionary entry by ID: %w", err)
	}
	return &entry, nil
}

// FindByUserID retrieves all DictionaryEntries for a given userID.
func (r *DictionaryRepo) FindByUserID(ctx context.Context, userID string) ([]*dictionary.DictionaryEntry, error) {
	var entries []*dictionary.DictionaryEntry
	cursor, err := r.collection.Find(ctx, bson.M{"userId": userID})
	if err != nil {
		return nil, fmt.Errorf("failed to find dictionary entries by user ID: %w", err)
	}
	defer cursor.Close(ctx)

	if err = cursor.All(ctx, &entries); err != nil {
		return nil, fmt.Errorf("failed to decode dictionary entries: %w", err)
	}
	return entries, nil
}

// Search searches for words matching a query in JapaneseWord or Meaning fields, scoped by userID.
func (r *DictionaryRepo) Search(ctx context.Context, userID string, query string) ([]*dictionary.DictionaryEntry, error) {
	var entries []*dictionary.DictionaryEntry
	filter := bson.M{
		"userId": userID, // Scope by userID
		"$or": []bson.M{
			{"japaneseWord": primitive.Regex{Pattern: query, Options: "i"}},
			{"meaning": primitive.Regex{Pattern: query, Options: "i"}},
		},
	}
	cursor, err := r.collection.Find(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to search dictionary entries: %w", err)
	}
	defer cursor.Close(ctx)

	if err = cursor.All(ctx, &entries); err != nil {
		return nil, fmt.Errorf("failed to decode search results: %w", err)
	}
	return entries, nil
}

// Update updates an existing DictionaryEntry in MongoDB, scoped by userID.
func (r *DictionaryRepo) Update(ctx context.Context, userID string, entry *dictionary.DictionaryEntry) error {
	entry.LastModifiedDate = time.Now().UTC()
	filter := bson.M{"_id": entry.ID, "userId": userID} // Filter by userID
	_, err := r.collection.ReplaceOne(ctx, filter, entry)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return dictionary.ErrNotFound
		}
		return fmt.Errorf("failed to update dictionary entry: %w", err)
	}
	return nil
}

// Delete removes a DictionaryEntry from MongoDB by its ID and userID.
func (r *DictionaryRepo) Delete(ctx context.Context, userID string, id primitive.ObjectID) error {
	filter := bson.M{"_id": id, "userId": userID} // Filter by userID
	_, err := r.collection.DeleteOne(ctx, filter)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return dictionary.ErrNotFound
		}
		return fmt.Errorf("failed to delete dictionary entry: %w", err)
	}
	return nil
}