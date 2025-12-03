# VocApp Quickstart

**Purpose**: A guide to get the VocApp client and server running for local development.

## Prerequisites

- Go 1.21+
- MongoDB instance running
- Xcode 14+ and Swift 5.9+
- An iOS 16.0+ simulator or device

## Backend API Server (Go)

1.  **Navigate to the API directory**:
    ```bash
    cd api
    ```

2.  **Configure Environment**:
    - Create a `.env` file in the `api` directory.
    - Add the following variables, replacing the placeholder with your MongoDB connection string:
      ```
      MONGODB_URI="mongodb://localhost:27017"
      ```

3.  **Run the server**:
    ```bash
    go run ./cmd/vocapp-server
    ```
    The server will start on `http://localhost:8080`.

## iOS Client (SwiftUI)

1.  **Open the project**:
    - Navigate to the `ios/` directory.
    - Open the `VocApp.xcodeproj` file in Xcode.

2.  **Configure API Endpoint**:
    - In the project settings, locate the configuration file for the API service.
    - Ensure the `API_BASE_URL` is set to `http://localhost:8080/api/v1`.

3.  **Run the app**:
    - Select an iOS 16.0+ simulator from the target menu.
    - Press the "Run" button (or `Cmd+R`).
