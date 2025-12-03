# Research & Decisions for VocApp Plan

**Purpose**: This document records the decisions made to resolve ambiguities in the initial technical context of the implementation plan.

## 1. Language Versions

- **Decision**:
  - Go: `1.21`
  - Swift: `5.9`
- **Rationale**: Use the latest stable versions of the chosen languages to leverage modern features, performance improvements, and security updates.

## 2. Target Platforms

- **Decision**:
  - API Server: `Linux`
  - iOS Client: `iOS 16.0+`
- **Rationale**: Linux is a standard deployment target for Go servers. iOS 16.0 provides a good balance between access to modern SwiftUI features and maintaining a broad user base, as adoption of recent iOS versions is typically high.

## 3. Performance & Scale

- **Decision**:
  - **Performance Goals**: p95 API latency < 500ms; App launch time < 2 seconds.
  - **Scale/Scope**: The system will be designed to support an initial target of 10,000 users.
- **Rationale**: These are standard, achievable performance targets for a responsive user experience in a new mobile application. The initial scale target is a reasonable starting point for infrastructure planning.

## 4. Constraints

- **Decision**: The iOS client must support basic offline viewing of dictionary entries that have been previously fetched and cached.
- **Rationale**: Providing offline access is a critical feature for a mobile vocabulary app, allowing users to study even without an active internet connection. Full offline editing will be considered for a future version.
