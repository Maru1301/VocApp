import SwiftUI

struct WordDetailView: View {
    @Environment(\.presentationMode) var presentationMode
    let entry: DictionaryEntry // Assuming DictionaryEntry is passed in
    @State private var showingDeleteConfirmation = false
    @StateObject private var viewModel = WordDetailViewModel() // Use the dedicated ViewModel

    var body: some View {
        Form {
            Section("Japanese Word") {
                Text(entry.japaneseWord)
            }
            Section("Meaning") {
                Text(entry.meaning)
            }
            if let partOfSpeech = entry.partOfSpeech, !partOfSpeech.isEmpty {
                Section("Part of Speech") {
                    Text(partOfSpeech)
                }
            }
            if let memo = entry.memo, !memo.isEmpty {
                Section("Memo") {
                    Text(memo)
                }
            }
            Section("Dates") {
                Text("Created: \(entry.creationDate, formatter: DateFormatter.shortDateTime)")
                Text("Last Modified: \(entry.lastModifiedDate, formatter: DateFormatter.shortDateTime)")
            }

            Button("Delete Word") {
                showingDeleteConfirmation = true
            }
            .foregroundColor(.red)
            .confirmationDialog("Delete Word", isPresented: $showingDeleteConfirmation, titleVisibility: .visible) {
                Button("Delete", role: .destructive) {
                    if let id = entry.id {
                        viewModel.deleteWord(id: id)
                    }
                }
                Button("Cancel", role: .cancel) { }
            } message: {
                Text("Are you sure you want to delete '\(entry.japaneseWord)'?")
            }
            .onChange(of: viewModel.wordDeletedSuccessfully) { success in
                if success {
                    presentationMode.wrappedValue.dismiss() // Dismiss view on successful deletion
                }
            }
            // Display error message if any
            if let errorMessage = viewModel.errorMessage {
                Text("Error: \(errorMessage)")
                    .foregroundColor(.red)
            }
        }
        .navigationTitle(entry.japaneseWord)
        .toolbar {
            ToolbarItem(placement: .navigationBarTrailing) {
                NavigationLink(destination: EditWordView(entry: entry)) {
                    Text("Edit")
                }
            }
        }
    }
}

// Extension to format dates
extension DateFormatter {
    static let shortDateTime: DateFormatter = {
        let formatter = DateFormatter()
        formatter.dateStyle = .short
        formatter.timeStyle = .short
        return formatter
    }()
}

struct WordDetailView_Previews: PreviewProvider {
    static var previews: some View {
        NavigationView {
            WordDetailView(entry: DictionaryEntry(
                id: "1",
                userId: "user1",
                japaneseWord: "お疲れ様",
                meaning: "Good work, thanks for your hard work",
                partOfSpeech: "Expression",
                memo: "Used widely in Japanese workplaces.",
                creationDate: Date(),
                lastModifiedDate: Date()
            ))
        }
    }
}