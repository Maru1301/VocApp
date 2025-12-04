---
description: "Task list for implementing the Japanese Vocabulary Memorization App"
---

# Tasks: Japanese Vocabulary Memorization App

**Input**: Design documents from `specs/001-japanese-vocab-app/`
**Prerequisites**: plan.md, spec.md, data-model.md, contracts/

**Tests**: Per the constitution (Principle III: Test-First), tests are NON-NEGOTIABLE. Tasks for writing failing tests before implementation are included for each user story.

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

## Path Conventions

- **API Server**: `api/` at repository root
- **iOS Client**: `ios/` at repository root

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Project initialization and basic structure for both the API server and the iOS client.

- [x] T001 [P] Create root directory structure: `api/` and `ios/`
- [x] T002 [P] Initialize Go module in `api/` with `go mod init github.com/user/vocapp`
- [x] T003 [P] Create basic Xcode project structure for VocApp in `ios/`
- [x] T004 [P] Configure Go linter (e.g., `golangci-lint`) in `api/.golangci.yml`
- [x] T005 [P] Configure Swift linter (e.g., `SwiftLint`) in `ios/.swiftlint.yml`

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core infrastructure that MUST be complete before ANY user story can be implemented.

**⚠️ CRITICAL**: No user story work can begin until this phase is complete.

### API (Go)
- [x] T006 Setup basic HTTP server structure in `api/cmd/vocapp-server/main.go`
- [x] T007 Implement MongoDB connection and disconnection logic in `api/internal/data/db.go`
- [x] T008 Define the `DictionaryEntry` struct in `api/pkg/dictionary/model.go`
- [x] T009 Create a data access repository interface for dictionary entries in `api/pkg/dictionary/repository.go`
- [x] T010 Implement the MongoDB repository for the dictionary in `api/internal/data/dictionary_repo.go`
- [x] T011 [P] Configure structured logging (e.g., using `slog`) in `api/internal/platform/logger.go`
- [x] T012 [P] Setup basic CLI command structure for the server using `cobra` in `api/cmd/vocapp-server/cli.go`

### iOS (Swift)
- [x] T013 Setup basic app navigation (e.g., `TabView`) in `ios/VocApp/Application/ContentView.swift`
- [x] T014 [P] Define the `DictionaryEntry` struct (decodable) in `ios/VocApp/Services/DataModels.swift`
- [x] T015 [P] Implement a generic network service for making API calls in `ios/VocApp/Services/APIService.swift`
- [x] T016 [P] Integrate a placeholder for a crash reporting service in `ios/VocApp/Application/VocAppApp.swift`

**Checkpoint**: Foundation ready - user story implementation can now begin in parallel.

---

## Phase 3: User Story 1 - Add a new word (Priority: P1) 🎯 MVP

**Goal**: Allows users to add a new word to their dictionary.
**Independent Test**: User can launch the app, navigate to the "add word" screen, fill out and save a form, and the new word appears in their dictionary list.

### Tests for User Story 1 (NON-NEGOTIABLE) ⚠️
- [x] T017 [P] [US1] Write API integration test for `POST /words` endpoint in `api/internal/handlers/words_test.go`
- [x] T018 [P] [US1] Write UI test for the "Add Word" screen in `ios/VocAppUITests/AddWordTests.swift`

### Implementation for User Story 1
- [x] T019 [US1] API: Implement the `createWord` HTTP handler in `api/internal/handlers/words.go`
- [x] T020 [US1] API: Define and register the `POST /words` route in `api/cmd/vocapp-server/main.go`
- [x] T021 [P] [US1] iOS: Build the "Add Word" view with input fields in `ios/VocApp/Features/Dictionary/AddWordView.swift`
- [x] T022 [US1] iOS: Create a view model to handle the form logic in `ios/VocApp/Features/Dictionary/AddWordViewModel.swift`
- [x] T023 [US1] iOS: Implement the `APIService` function to call the `POST /words` endpoint.

**Checkpoint**: At this point, User Story 1 should be fully functional and testable independently.

---

## Phase 4: User Story 2 - Review the dictionary (Priority: P1)

**Goal**: Allows users to see their list of saved words.
**Independent Test**: User can open the app and see a list of their previously saved words, sorted with the newest first.

### Tests for User Story 2 (NON-NEGOTIABLE) ⚠️
- [x] T024 [P] [US2] Write API integration test for `GET /words` endpoint in `api/internal/handlers/words_test.go`
- [x] T025 [P] [US2] Write UI test for displaying the list of words in `ios/VocAppUITests/DictionaryListTests.swift`

### Implementation for User Story 2
- [x] T026 [US2] API: Implement the `listWords` HTTP handler in `api/internal/handlers/words.go`
- [x] T027 [US2] API: Define and register the `GET /words` route in `api/cmd/vocapp-server/main.go`
- [x] T028 [P] [US2] iOS: Build the dictionary list view to display words in `ios/VocApp/Features/Dictionary/DictionaryListView.swift`
- [x] T029 [P] [US2] iOS: Build the word detail view in `ios/VocApp/Features/Dictionary/WordDetailView.swift`
- [x] T030 [US2] iOS: Create a view model to fetch and display the words in `ios/VocApp/Features/Dictionary/DictionaryListViewModel.swift`
- [x] T031 [US2] iOS: Implement the `APIService` function to call the `GET /words` endpoint.

**Checkpoint**: At this point, User Stories 1 AND 2 should both work.

---

## Phase 5: User Story 3 - Find a specific word (Priority: P2)

**Goal**: Allows users to search for a word.
**Independent Test**: User can type in a search bar and see the list of words filtered accordingly.

### Tests for User Story 3 (NON-NEGOTIABLE) ⚠️
- [x] T032 [P] [US3] Write API integration test for `GET /search/words` in `api/internal/handlers/search_test.go`
- [x] T033 [P] [US3] Write UI test for the search functionality in `ios/VocAppUITests/DictionaryListTests.swift`

### Implementation for User Story 3
- [x] T034 [US3] API: Implement the `searchWords` HTTP handler in `api/internal/handlers/search.go`
- [x] T035 [US3] API: Define and register the `GET /search/words` route in `api/cmd/vocapp-server/main.go`
- [x] T036 [US3] iOS: Add a search bar to `ios/VocApp/Features/Dictionary/DictionaryListView.swift`
- [x] T037 [US3] iOS: Update the `DictionaryListViewModel.swift` to handle search logic and call the search endpoint.

---

## Phase 6: User Story 4 - Correct a mistake (Priority: P2)

**Goal**: Allows users to edit an existing word.
**Independent Test**: User can navigate to a word, edit its details, save, and see the changes reflected.

### Tests for User Story 4 (NON-NEGOTIABLE) ⚠️
- [x] T038 [P] [US4] Write API integration test for `PUT /words/{id}` in `api/internal/handlers/words_test.go`
- [x] T039 [P] [US4] Write UI test for editing a word in `ios/VocAppUITests/EditWordTests.swift`

### Implementation for User Story 4
- [x] T040 [US4] API: Implement the `updateWord` HTTP handler in `api/internal/handlers/words.go`
- [x] T041 [US4] API: Define and register the `PUT /words/{id}` route.
- [x] T042 [US4] iOS: Add an "Edit" button to `ios/VocApp/Features/Dictionary/WordDetailView.swift`
- [x] T043 [US4] iOS: Implement the logic to present the edit view (can reuse `AddWordView`) and call the `PUT /words/{id}` endpoint.

---

## Phase 7: User Story 5 - Remove a word (Priority: P3)

**Goal**: Allows users to delete a word.
**Independent Test**: User can delete a word from the detail view, and it is removed from the main list.

### Tests for User Story 5 (NON-NEGOTIABLE) ⚠️
- [x] T044 [P] [US5] Write API integration test for `DELETE /words/{id}` in `api/internal/handlers/words_test.go`
- [x] T045 [P] [US5] Write UI test for deleting a word in `ios/VocAppUITests/DeleteWordTests.swift`

### Implementation for User Story 5
- [x] T046 [US5] API: Implement the `deleteWord` HTTP handler in `api/internal/handlers/words.go`
- [x] T047 [US5] API: Define and register the `DELETE /words/{id}` route.
- [x] T048 [US5] iOS: Add a "Delete" button with a confirmation dialog to `ios/VocApp/Features/Dictionary/WordDetailView.swift`
- [x] T049 [US5] iOS: Implement logic to call the `DELETE /words/{id}` endpoint.

---

## Phase N: Polish & Cross-Cutting Concerns

**Purpose**: Improvements that affect multiple user stories.

- [x] T050 [P] API: Implement user authentication and authorization to scope dictionary entries per user.
- [x] T051 [P] iOS: Implement user login/signup flow.
- [x] T052 [P] iOS: Implement local caching for offline viewing of dictionary entries.
- [x] T053 [P] Documentation: Update `README.md` files for both `api/` and `ios/` projects.
- [x] T054 Code cleanup and refactoring across the codebase.
- [ ] T055 Run `quickstart.md` validation to ensure setup is smooth.
