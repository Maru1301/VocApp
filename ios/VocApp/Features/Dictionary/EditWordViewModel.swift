import Foundation
import Combine

class EditWordViewModel: ObservableObject {
    @Published var japaneseWord: String = ""
    @Published var meaning: String = ""
    @Published var partOfSpeech: String = ""
    @Published var memo: String = ""
    @Published var isLoading: Bool = false
    @Published var errorMessage: String? = nil
    @Published var wordUpdatedSuccessfully: Bool = false

    private var originalEntry: DictionaryEntry
    private var apiService: APIService
    private var cancellables = Set<AnyCancellable>()

    init(entry: DictionaryEntry, apiService: APIService = .shared) {
        self.originalEntry = entry
        self.apiService = apiService
        self.japaneseWord = entry.japaneseWord
        self.meaning = entry.meaning
        self.partOfSpeech = entry.partOfSpeech ?? ""
        self.memo = entry.memo ?? ""
    }

    func updateWord() {
        isLoading = true
        errorMessage = nil
        wordUpdatedSuccessfully = false

        guard let id = originalEntry.id else {
            errorMessage = "Original entry ID is missing."
            isLoading = false
            return
        }

        let updatedEntry = DictionaryEntry(
            id: id,
            userId: originalEntry.userId,
            japaneseWord: japaneseWord,
            meaning: meaning,
            partOfSpeech: partOfSpeech.isEmpty ? nil : partOfSpeech,
            memo: memo.isEmpty ? nil : memo,
            creationDate: originalEntry.creationDate,
            lastModifiedDate: Date() // Update last modified date
        )

        apiService.request(endpoint: "/words/\(id)", method: "PUT", body: updatedEntry) { [weak self] (result: Result<DictionaryEntry, APIError>) in
            DispatchQueue.main.async {
                self?.isLoading = false
                switch result {
                case .success(_):
                    self?.wordUpdatedSuccessfully = true
                case .failure(let error):
                    self?.errorMessage = error.localizedDescription
                }
            }
        }
    }
}
