# VocApp iOS Client

This is the iOS client application for the Japanese Vocabulary Memorization App (VocApp).

## Technology Stack

- Swift 5.9
- SwiftUI

## Features

- Add new vocabulary words
- View a list of saved words
- Search for words
- Edit existing words
- Delete words
- Basic offline caching of dictionary entries
- Placeholder for user login/logout

## Project Structure

```
ios/
├── VocApp/
│   ├── Application/    # App lifecycle, main entry point, root views
│   ├── Features/       # Feature-specific modules (e.g., Dictionary, Auth, Settings)
│   │   ├── Dictionary/ # Views and ViewModels for dictionary functionality
│   │   ├── Auth/       # Authentication service and related logic
│   │   └── Settings/   # Settings view
│   └── Services/       # API interaction, data models, and other cross-cutting services
└── VocAppTests/        # Unit tests
└── VocAppUITests/      # UI tests
```

## Getting Started

### Prerequisites

- Xcode 14+ and Swift 5.9+
- An iOS 16.0+ simulator or device

### Running the app

1.  **Open the project**:
    - Navigate to the `ios/` directory.
    - Open the `VocApp.xcodeproj` file in Xcode. (Note: This is a placeholder; a real Xcode project would be generated.)

2.  **Configure API Endpoint**:
    - The `APIService` is hardcoded to `http://localhost:8080/api/v1`. Ensure your backend server is running at this address.

3.  **Select a simulator/device**:
    - In Xcode, select an iOS 16.0+ simulator or connect a physical device.

4.  **Run the app**:
    - Press the "Run" button (or `Cmd+R`) in Xcode.

## Testing

To run iOS tests:

1.  **Open the project in Xcode**.
2.  Go to Product > Test (or `Cmd+U`).
```
