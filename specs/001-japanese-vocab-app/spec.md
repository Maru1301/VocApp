# Feature Specification: Japanese Vocabulary Memorization App

**Feature Branch**: `001-japanese-vocab-app`
**Created**: 2025-12-03
**Status**: Draft
**Input**: User description: "Build an application that can help users memorize Japanese words. users can input Japanese words with their meaning, part of speech, and memo to build up their memory dictionary. Users can look up words in the dictionary and words need to be sorted by date. Search is supported to let users quickly find the word they want to check. Besides, users can also modify and delete words."

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Add a new word (Priority: P1)
A user wants to add a new Japanese word they've learned to their personal dictionary, so they can review it later.

**Why this priority**: This is the core function of the application. Without the ability to add words, no other feature is useful.

**Independent Test**: The user can add a single word and verify it has been saved to their dictionary. This delivers the basic value of capturing vocabulary.

**Acceptance Scenarios**:
1.  **Given** the user is on the "Add Word" screen, **When** they fill in the Japanese word, meaning, part of speech, and a memo, and press "Save", **Then** the word is added to their dictionary and they see a confirmation message.
2.  **Given** the user is adding a new word, **When** they leave the "Japanese word" or "Meaning" field blank, **Then** the system shows an error message and does not save the word.

---

### User Story 2 - Review the dictionary (Priority: P1)
A user wants to browse their dictionary to review the words they have saved.

**Why this priority**: Reviewing words is the primary method for memorization, making this a critical user journey.

**Independent Test**: The user can open the dictionary view and see a list of their saved words, even if it's just one word.

**Acceptance Scenarios**:
1.  **Given** the user has saved several words, **When** they open the dictionary view, **Then** they see a list of all their words, sorted with the most recently added words at the top.
2.  **Given** the dictionary is open, **When** the user selects a word, **Then** all its details (meaning, part of speech, memo) are displayed.

---

### User Story 3 - Find a specific word (Priority: P2)
A user wants to quickly find a specific word they've already saved to check its meaning or other details.

**Why this priority**: As the dictionary grows, browsing becomes inefficient. Search is essential for utility.

**Independent Test**: With at least two words in the dictionary, the user can search for one of them and see the correct result.

**Acceptance Scenarios**:
1.  **Given** the user is on the dictionary view, **When** they type a known Japanese word into the search bar, **Then** the list is filtered to show only the matching word(s).
2.  **Given** the user is on the dictionary view, **When** they type a known meaning into the search bar, **Then** the list is filtered to show the word(s) with that meaning.

---

### User Story 4 - Correct a mistake in a word (Priority: P2)
A user notices a mistake in a word's meaning or memo and wants to correct it.

**Why this priority**: Maintaining accurate data is important for a study tool.

**Independent Test**: The user can successfully edit one field of a single saved word and see the change reflected.

**Acceptance Scenarios**:
1.  **Given** the user is viewing the details of a word, **When** they choose to edit it, change the memo, and save, **Then** the word's memo is updated and the new text is displayed.

---

### User Story 5 - Remove a memorized word (Priority: P3)
A user has fully memorized a word and wants to remove it from their active dictionary to reduce clutter.

**Why this priority**: This is a "nice-to-have" for dictionary management but is not core to the initial learning loop.

**Independent Test**: The user can delete a single word from a dictionary of two or more words and see that it has been removed from the list.

**Acceptance Scenarios**:
1.  **Given** the user is viewing the details of a word, **When** they choose to delete the word and confirm the action, **Then** the word is removed from their dictionary.

---

### Edge Cases
- **Adding Duplicates**: What happens when a user tries to add a Japanese word that already exists in the dictionary? (Suggestion: Show a warning and ask for confirmation).
- **Empty Search**: What happens when a user performs a search with an empty query? (Suggestion: Display the full, unfiltered list).
- **Case-Insensitive Search**: Should the search for meanings be case-sensitive? (Suggestion: No, search should be case-insensitive).

## Requirements *(mandatory)*

### Functional Requirements
- **FR-001**: System MUST allow users to create a dictionary entry with a Japanese word, a meaning, a part of speech, and a free-text memo.
- **FR-002**: System MUST automatically record and associate a creation date with every new entry.
- **FR-003**: System MUST display the list of dictionary entries sorted by creation date in descending order (newest first).
- **FR-004**: System MUST provide a search function that filters the dictionary based on a text query matching the Japanese word or its meaning.
- **FR-005**: System MUST allow a user to select and modify any field of an existing dictionary entry.
- **FR-006**: System MUST allow a user to delete a dictionary entry.
- **FR-007**: System MUST require the Japanese word and its meaning to be non-empty before saving an entry.

### Non-Functional Requirements (Informed by Constitution)
- **NFR-001 (Observability)**: System MUST provide structured logs for all key operations (create, update, delete word).
- **NFR-002 (CLI)**: A CLI MUST be provided to allow users to add new words and search the dictionary.
- **NFR-003 (Versioning)**: This initial version will be v1.0.0 of the application.
- **NFR-004 (Library-First)**: The core dictionary logic (CRUD, search) MUST be designed as a self-contained and independently testable library.

### Key Entities *(include if feature involves data)*
- **Dictionary Entry**: Represents a single vocabulary item.
  - **Attributes**: JapaneseWord (text), Meaning (text), PartOfSpeech (text), Memo (text), CreationDate (datetime), LastModifiedDate (datetime).

## Success Criteria *(mandatory)*

### Measurable Outcomes
- **SC-001**: A new user can add their first 10 words in under 5 minutes.
- **SC-002**: Search results for a single-word query must be displayed in under 2 seconds for a dictionary of up to 10,000 entries.
- **SC-003**: 95% of users can successfully use the core features (add, view, search) without needing to consult a help guide.
- **SC-004**: The data for at least 10,000 dictionary entries per user can be stored without significant performance degradation.

## Assumptions
- **Sorting**: "Sorted by date" is interpreted as sorting by creation date, with the newest entries appearing first (descending order).
- **Search Scope**: Search will be performed across the "JapaneseWord" and "Meaning" fields.
- **Part of Speech**: The "Part of speech" field will be a free-text input. The application will not enforce a specific list of categories.