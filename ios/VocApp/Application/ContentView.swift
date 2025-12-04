import SwiftUI

struct ContentView: View {
    @StateObject var authService = AuthService() // Inject AuthService

    var body: some View {
        TabView {
            DictionaryListView() // Actual Dictionary List View
                .tabItem {
                    Label("Dictionary", systemImage: "book.closed.fill")
                }
            AddWordView() // Actual Add Word View
                .tabItem {
                    Label("Add", systemImage: "plus.circle.fill")
                }
            SettingsView() // Actual Settings View
                .tabItem {
                    Label("Settings", systemImage: "gearshape.fill")
                }
        }
        .environmentObject(authService) // Provide authService to environment
    }
}

struct ContentView_Previews: PreviewProvider {
    static var previews: some View {
        ContentView()
    }
}