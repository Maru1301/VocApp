import SwiftUI

struct AddWordView: View {
    @State private var japaneseWord: String = ""
    @State private var meaning: String = ""
    @State private var partOfSpeech: String = ""
    @State private var memo: String = ""

    var body: some View {
        NavigationView {
            Form {
                Section("Japanese Word") {
                    TextField("新しい", text: $japaneseWord)
                }
                Section("Meaning") {
                    TextField("new", text: $meaning)
                }
                Section("Part of Speech (Optional)") {
                    TextField("Noun, Verb, Adjective...", text: $partOfSpeech)
                }
                Section("Memo (Optional)") {
                    TextField("Personal notes...", text: $memo)
                }
                Button("Add Word") {
                    // Action to add the word will be implemented later
                    print("Add Word button tapped!")
                    print("Japanese Word: \(japaneseWord)")
                    print("Meaning: \(meaning)")
                }
            }
            .navigationTitle("Add New Word")
        }
    }
}

struct AddWordView_Previews: PreviewProvider {
    static var previews: some View {
        AddWordView()
    }
}
