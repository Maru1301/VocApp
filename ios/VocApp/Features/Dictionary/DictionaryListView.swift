import SwiftUI

struct DictionaryListView: View {
    @StateObject var viewModel = DictionaryListViewModel()
    @State private var searchText = ""

    var body: some View {
        NavigationView {
            List {
                if viewModel.isLoading {
                    ProgressView()
                } else if let errorMessage = viewModel.errorMessage {
                    Text("Error: \(errorMessage)")
                        .foregroundColor(.red)
                } else if viewModel.dictionaryEntries.isEmpty {
                    Text("No words added yet. Add some new words!")
                        .foregroundColor(.gray)
                } else {
                    ForEach(viewModel.dictionaryEntries.filter { entry in
                        searchText.isEmpty ||
                        entry.japaneseWord.localizedCaseInsensitiveContains(searchText) ||
                        entry.meaning.localizedCaseInsensitiveContains(searchText)
                    }) { entry in
                        Text(entry.japaneseWord + " - " + entry.meaning)
                    }
                }
            }
            .navigationTitle("Dictionary List")
            .searchable(text: $searchText, placement: .navigationBarDrawer(displayMode: .always))
            .onAppear {
                viewModel.fetchWords()
            }
        }
    }
}

struct DictionaryListView_Previews: PreviewProvider {
    static var previews: some View {
        DictionaryListView()
    }
}