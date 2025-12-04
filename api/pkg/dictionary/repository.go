package dictionary

import (
	"context"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Repository defines the interface for managing DictionaryEntry persistence.
type Repository interface {
	Create(ctx context.Context, entry *DictionaryEntry) error
	FindByID(ctx context.Context, userID string, id primitive.ObjectID) (*DictionaryEntry, error)
	FindByUserID(ctx context.Context, userID string) ([]*DictionaryEntry, error)
	Search(ctx context.Context, userID string, query string) ([]*DictionaryEntry, error)
	Update(ctx context.Context, userID string, entry *DictionaryEntry) error
	Delete(ctx context.Context, userID string, id primitive.ObjectID) error
}