<!--
**Sync Impact Report**

- **Version Change**: None -> 1.0.0
- **Rationale**: Initial creation of the project constitution from the base template.
- **Added Sections**:
  - Core Principles (I-VII)
  - Additional Constraints
  - Development Workflow
  - Governance
- **Removed Sections**: None
- **Templates Requiring Updates**:
  - ⚠ .specify/templates/plan-template.md
  - ⚠ .specify/templates/spec-template.md
  - ⚠ .specify/templates/tasks-template.md
- **Follow-up TODOs**:
  - `TODO(RATIFICATION_DATE)`: Set initial adoption date.
-->
# VocApp Constitution

## Core Principles

### I. Library-First (Adjusted for Modularization)
Every feature starts as a standalone library or module. Libraries/Modules must be self-contained, independently testable, and well-documented with a clear purpose. Organizational-only libraries without a distinct function are prohibited.
- **Server (Go):** Features must be implemented as distinct, self-contained libraries (e.g., `db-repo`, `auth-service`).
- **Client (Swift/iOS):** Business logic and data services (e.g., `VocabularyStore`, `APIService`) must be isolated into separate Swift Packages or Modules from the SwiftUI presentation layer.

### II. CLI Interface (Scope Limited)
This principle applies strictly to **Server-side (Go) libraries** and **Infrastructure/Tooling** code. Every applicable library MUST expose its core functionality via a command-line interface (CLI) for ease of debugging and automation. **Client-side (Swift/iOS) modules** are exempt from this requirement; their interface must instead be a clear, platform-idiomatic public API.

### III. Test-First (NON-NEGOTIABLE)
Test-Driven Development (TDD) is mandatory for all new features and bug fixes. The development cycle MUST follow the pattern: write failing tests that capture requirements, get user/team approval for the tests, and only then implement the code to make the tests pass. The Red-Green-Refactor cycle is strictly enforced.

### IV. Integration Testing
Integration tests are required for critical focus areas, including but not limited to: new library contract tests, changes to existing contracts, inter-service communication (Client-Server API contract), and modifications to shared data schemas.

### V. Observability (Client/Server Clarified)
All components must be designed for observability. This includes structured logging for all significant events.
- **Server (Go):** Components must adhere to a text-based I/O model that ensures debuggability.
- **Client (Swift/iOS):** Components must integrate with a dedicated **Crash Reporting and Analytics** service to monitor runtime behavior and exceptions.

### VI. Versioning & Breaking Changes
The project strictly follows Semantic Versioning (MAJOR.MINOR.PATCH). Any backward-incompatible change MUST result in a MAJOR version increment and be accompanied by a detailed migration guide.

### VII. Simplicity
Always start with the simplest solution that meets the requirements (You Ain't Gonna Need It - YAGNI). Complexity must be justified and introduced only when necessary.

## Additional Constraints

All code must be written in English and follow the established coding style guide for the respective language. All dependencies must be approved and documented.

1.  **Localization & I18n:** All user-facing strings (UI labels, error messages, content) **must** utilize the platform's standard Internationalization (I18n) mechanism. The application must support at least two languages: Traditional Chinese and Japanese (for user-facing labels/content).
2.  **API Secret Management:** Sensitive information (database credentials, API keys) **must not** be hardcoded. They must be managed via secure environment variables or a dedicated Secret Manager service.

## Development Workflow

Code reviews are mandatory for all changes. At least one other team member must approve a pull request before it can be merged. All quality gates, including linting, testing, and type-checking, must pass before a merge.

## Governance

This constitution supersedes all other practices and unwritten rules. Amendments to this constitution require a formal proposal, documentation of the change, an approval vote by the core team, and a migration plan if the change impacts existing code or workflows. All pull requests and code reviews must verify compliance with these principles.

**Version**: 1.0.0 | **Ratified**: TODO(RATIFICATION_DATE): Set initial adoption date. | **Last Amended**: 2025-12-03