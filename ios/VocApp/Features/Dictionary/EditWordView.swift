import SwiftUI

struct EditWordView: View {
    @Environment(\.presentationMode) var presentationMode
    @StateObject var viewModel: EditWordViewModel

    init(entry: DictionaryEntry) {
        _viewModel = StateObject(wrappedValue: EditWordViewModel(entry: entry))
    }

    var body: some View {
        NavigationView {
            Form {
                Section("Japanese Word") {
                    TextField("新しい", text: $viewModel.japaneseWord)
                }
                Section("Meaning") {
                    TextField("new", text: $viewModel.meaning)
                }
                Section("Part of Speech (Optional)") {
                    TextField("Noun, Verb, Adjective...", text: $viewModel.partOfSpeech)
                }
                Section("Memo (Optional)") {
                    TextField("Personal notes...", text: $viewModel.memo)
                }

                if viewModel.isLoading {
                    ProgressView()
                }

                if let errorMessage = viewModel.errorMessage {
                    Text("Error: \(errorMessage)")
                        .foregroundColor(.red)
                }

                Button("Save Changes") {
                    viewModel.updateWord()
                }
                .disabled(viewModel.isLoading)
            }
            .navigationTitle("Edit Word")
            .navigationBarItems(leading: Button("Cancel") {
                presentationMode.wrappedValue.dismiss()
            })
            .onChange(of: viewModel.wordUpdatedSuccessfully) { success in
                if success {
                    presentationMode.wrappedValue.dismiss()
                }
            }
        }
    }
}

struct EditWordView_Previews: PreviewProvider {
    static var previews: some View {
        EditWordView(entry: DictionaryEntry(
            id: "1",
            userId: "user1",
            japaneseWord: "古い単語",
            meaning: "old word",
            partOfSpeech: "Noun",
            memo: "Some old notes.",
            creationDate: Date(),
            lastModifiedDate: Date()
        ))
    }
}
