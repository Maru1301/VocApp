import SwiftUI

struct SettingsView: View {
    @EnvironmentObject var authService: AuthService

    var body: some View {
        NavigationView {
            Form {
                Section("Authentication") {
                    if authService.isAuthenticated {
                        Text("Logged in as: \(authService.userID ?? "N/A")")
                        Button("Logout") {
                            authService.logout()
                        }
                    } else {
                        Button("Login (as defaultUser)") {
                            authService.login(username: "defaultUser")
                        }
                    }
                }
            }
            .navigationTitle("Settings")
        }
    }
}

struct SettingsView_Previews: PreviewProvider {
    static var previews: some View {
        SettingsView()
            .environmentObject(AuthService()) // Provide a mock AuthService for preview
    }
}
