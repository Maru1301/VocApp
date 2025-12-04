import Foundation
import Combine

class AuthService: ObservableObject {
    @Published var isAuthenticated: Bool {
        didSet {
            UserDefaults.standard.set(isAuthenticated, forKey: "isAuthenticated")
        }
    }
    @Published var userID: String? {
        didSet {
            UserDefaults.standard.set(userID, forKey: "userID")
        }
    }

    init() {
        self.isAuthenticated = UserDefaults.standard.bool(forKey: "isAuthenticated")
        self.userID = UserDefaults.standard.string(forKey: "userID")

        // Simulate a default authenticated state for development
        if !isAuthenticated {
            login(username: "defaultUser")
        }
    }

    func login(username: String) {
        // In a real app, this would involve API calls, token storage, etc.
        isAuthenticated = true
        userID = username
        print("User \(username) logged in.")
    }

    func logout() {
        // In a real app, this would involve clearing tokens, session data, etc.
        isAuthenticated = false
        userID = nil
        print("User logged out.")
    }
}
