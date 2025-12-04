package dictionary

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// DictionaryEntry represents a single vocabulary word in a user's personal dictionary.
type DictionaryEntry struct {
	ID             primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID         string             `bson:"userId" json:"userId"`
	JapaneseWord   string             `bson:"japaneseWord" json:"japaneseWord"`
	Meaning        string             `bson:"meaning" json:"meaning"`
	PartOfSpeech   string             `bson:"partOfSpeech,omitempty" json:"partOfSpeech,omitempty"`
	Memo           string             `bson:"memo,omitempty" json:"memo,omitempty"`
	CreationDate   time.Time          `bson:"creationDate" json:"creationDate"`
	LastModifiedDate time.Time          `bson:"lastModifiedDate" json:"lastModifiedDate"`
}
