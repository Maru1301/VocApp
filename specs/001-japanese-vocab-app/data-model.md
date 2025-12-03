# VocApp Data Model

**Purpose**: Defines the core data entities for the VocApp application.

## Entity: DictionaryEntry

Represents a single vocabulary word in a user's personal dictionary.

**Attributes**:

| Field            | Type      | Description                                     | Constraints        |
|------------------|-----------|-------------------------------------------------|--------------------|
| `id`             | `string`  | Unique identifier for the entry (e.g., MongoDB ObjectID) | Primary Key, Required |
| `userId`         | `string`  | Identifier for the user who owns the entry.     | Required, Indexed  |
| `japaneseWord`   | `string`  | The vocabulary word in Japanese.                | Required, Non-empty |
| `meaning`        | `string`  | The translation or meaning of the word.         | Required, Non-empty |
| `partOfSpeech`   | `string`  | The grammatical part of speech (e.g., Noun).    | Optional           |
| `memo`           | `string`  | User's personal notes about the word.           | Optional           |
| `creationDate`   | `datetime`| ISO 8601 timestamp of when the entry was created. | Required           |
| `lastModifiedDate`| `datetime`| ISO 8601 timestamp of the last modification.    | Required           |

**Relationships**:

- A `User` has many `DictionaryEntry` records. (Implicit relationship via `userId`).
